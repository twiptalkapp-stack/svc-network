//! Strict extraction of the genesis `chain_id`.
//!
//! The supervisor preflight must not trust a genesis file name or hash alone: a
//! genesis document from another network has to fail before the node starts.
//! Only the top-level `chain_id` string is read. Anything ambiguous is rejected
//! instead of guessed, so a malformed document fails closed.

use std::path::Path;

const MAX_DEPTH: usize = 32;

pub fn chain_id(path: &Path) -> Result<String, String> {
    let raw = std::fs::read(path).map_err(|e| format!("cannot read genesis file: {e}"))?;
    let text = std::str::from_utf8(&raw).map_err(|_| "genesis file is not UTF-8".to_string())?;
    chain_id_str(text)
}

pub fn chain_id_str(text: &str) -> Result<String, String> {
    let mut p = Parser {
        bytes: text.as_bytes(),
        pos: 0,
    };
    p.skip_ws();
    p.expect(b'{')?;
    let mut found = None;
    p.skip_ws();
    if p.peek() == Some(b'}') {
        p.pos += 1;
    } else {
        loop {
            p.skip_ws();
            let key = p.string()?;
            p.skip_ws();
            p.expect(b':')?;
            p.skip_ws();
            if key == "chain_id" {
                // Last duplicate wins, matching encoding/json.
                found = Some(p.string()?);
            } else {
                p.skip_value(1)?;
            }
            p.skip_ws();
            match p.peek() {
                Some(b',') => p.pos += 1,
                Some(b'}') => {
                    p.pos += 1;
                    break;
                }
                _ => return Err("malformed genesis object: expected ',' or '}'".to_string()),
            }
        }
    }
    p.skip_ws();
    if p.pos != p.bytes.len() {
        return Err("trailing data after the genesis object".to_string());
    }
    found.ok_or_else(|| "genesis document has no top-level chain_id".to_string())
}

struct Parser<'a> {
    bytes: &'a [u8],
    pos: usize,
}

impl<'a> Parser<'a> {
    fn peek(&self) -> Option<u8> {
        self.bytes.get(self.pos).copied()
    }

    fn skip_ws(&mut self) {
        while matches!(self.peek(), Some(b' ' | b'\t' | b'\n' | b'\r')) {
            self.pos += 1;
        }
    }

    fn expect(&mut self, want: u8) -> Result<(), String> {
        if self.peek() == Some(want) {
            self.pos += 1;
            Ok(())
        } else {
            Err(format!("expected '{}'", want as char))
        }
    }

    fn string(&mut self) -> Result<String, String> {
        self.expect(b'"')?;
        let mut out: Vec<u8> = Vec::new();
        loop {
            let b = self
                .peek()
                .ok_or_else(|| "unterminated string".to_string())?;
            self.pos += 1;
            match b {
                b'"' => {
                    return String::from_utf8(out)
                        .map_err(|_| "genesis string is not valid UTF-8".to_string())
                }
                b'\\' => {
                    let e = self
                        .peek()
                        .ok_or_else(|| "unterminated escape".to_string())?;
                    self.pos += 1;
                    match e {
                        b'"' => out.push(b'"'),
                        b'\\' => out.push(b'\\'),
                        b'/' => out.push(b'/'),
                        b'b' => out.push(0x08),
                        b'f' => out.push(0x0c),
                        b'n' => out.push(b'\n'),
                        b'r' => out.push(b'\r'),
                        b't' => out.push(b'\t'),
                        b'u' => {
                            let cp = self.hex4()?;
                            let ch = char::from_u32(cp)
                                .ok_or_else(|| "invalid \\u escape".to_string())?;
                            let mut buf = [0u8; 4];
                            out.extend_from_slice(ch.encode_utf8(&mut buf).as_bytes());
                        }
                        other => {
                            return Err(format!("invalid escape '\\{}'", other as char));
                        }
                    }
                }
                b if b < 0x20 => return Err("unescaped control character in string".to_string()),
                b => out.push(b),
            }
        }
    }

    fn hex4(&mut self) -> Result<u32, String> {
        let mut value = 0u32;
        for _ in 0..4 {
            let b = self
                .peek()
                .ok_or_else(|| "truncated \\u escape".to_string())?;
            self.pos += 1;
            let digit = (b as char)
                .to_digit(16)
                .ok_or_else(|| "invalid \\u escape".to_string())?;
            value = value * 16 + digit;
        }
        Ok(value)
    }

    fn skip_value(&mut self, depth: usize) -> Result<(), String> {
        if depth > MAX_DEPTH {
            return Err("genesis nesting is too deep".to_string());
        }
        match self.peek() {
            Some(b'"') => {
                self.string()?;
                Ok(())
            }
            Some(b'{') => {
                self.pos += 1;
                self.skip_ws();
                if self.peek() == Some(b'}') {
                    self.pos += 1;
                    return Ok(());
                }
                loop {
                    self.skip_ws();
                    self.string()?;
                    self.skip_ws();
                    self.expect(b':')?;
                    self.skip_ws();
                    self.skip_value(depth + 1)?;
                    self.skip_ws();
                    match self.peek() {
                        Some(b',') => self.pos += 1,
                        Some(b'}') => {
                            self.pos += 1;
                            return Ok(());
                        }
                        _ => return Err("malformed object".to_string()),
                    }
                }
            }
            Some(b'[') => {
                self.pos += 1;
                self.skip_ws();
                if self.peek() == Some(b']') {
                    self.pos += 1;
                    return Ok(());
                }
                loop {
                    self.skip_ws();
                    self.skip_value(depth + 1)?;
                    self.skip_ws();
                    match self.peek() {
                        Some(b',') => self.pos += 1,
                        Some(b']') => {
                            self.pos += 1;
                            return Ok(());
                        }
                        _ => return Err("malformed array".to_string()),
                    }
                }
            }
            Some(b'-' | b'0'..=b'9') => self.number(),
            Some(b't') => self.literal(b"true"),
            Some(b'f') => self.literal(b"false"),
            Some(b'n') => self.literal(b"null"),
            _ => Err("unexpected token in genesis document".to_string()),
        }
    }

    fn number(&mut self) -> Result<(), String> {
        if self.peek() == Some(b'-') {
            self.pos += 1;
        }
        match self.peek() {
            Some(b'0') => self.pos += 1,
            Some(b'1'..=b'9') => {
                while matches!(self.peek(), Some(b'0'..=b'9')) {
                    self.pos += 1;
                }
            }
            _ => return Err("malformed number".to_string()),
        }
        if self.peek() == Some(b'.') {
            self.pos += 1;
            let start = self.pos;
            while matches!(self.peek(), Some(b'0'..=b'9')) {
                self.pos += 1;
            }
            if self.pos == start {
                return Err("malformed number".to_string());
            }
        }
        if matches!(self.peek(), Some(b'e' | b'E')) {
            self.pos += 1;
            if matches!(self.peek(), Some(b'+' | b'-')) {
                self.pos += 1;
            }
            let start = self.pos;
            while matches!(self.peek(), Some(b'0'..=b'9')) {
                self.pos += 1;
            }
            if self.pos == start {
                return Err("malformed number".to_string());
            }
        }
        Ok(())
    }

    fn literal(&mut self, word: &[u8]) -> Result<(), String> {
        if self.bytes[self.pos..].starts_with(word) {
            self.pos += word.len();
            Ok(())
        } else {
            Err("unexpected literal in genesis document".to_string())
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn reads_top_level_chain_id() {
        assert_eq!(
            chain_id_str(r#"{"chain_id":"svc-testnet-1"}"#).unwrap(),
            "svc-testnet-1"
        );
        assert_eq!(
            chain_id_str("{\n  \"genesis_time\": \"2026-01-01T00:00:00Z\",\n  \"chain_id\": \"svc-mainnet-1\",\n  \"app_state\": {\"chain_id\": \"svc-other-9\"}\n}\n").unwrap(),
            "svc-mainnet-1"
        );
    }

    #[test]
    fn reads_a_cometbft_shaped_document() {
        let doc = r#"{
  "genesis_time": "2026-12-14T00:00:00Z",
  "chain_id": "svc-testnet-1",
  "initial_height": "1",
  "consensus_params": {
    "block": {"max_bytes": "22020096", "max_gas": "-1", "time_iota_ms": "1000"},
    "evidence": {"max_age_num_blocks": "100000", "max_age_duration": "172800000000000", "max_bytes": "1048576"},
    "validator": {"pub_key_types": ["ed25519"]},
    "version": {"app": "0", "consensus": "0"}
  },
  "validators": [
    {"address": "AABB", "pub_key": {"type": "tendermint/PubKeyEd25519", "value": "AAAA"}, "power": "10", "name": "v0"}
  ],
  "app_hash": "",
  "app_state": {
    "network_id": "svc-testnet",
    "profile": "testnet",
    "allocations": [{"address": "svc1abc", "amount": "1000", "kind": "treasury"}],
    "flags": {"enabled": true, "optional": null}
  }
}"#;
        assert_eq!(chain_id_str(doc).unwrap(), "svc-testnet-1");
    }

    #[test]
    fn ignores_nested_chain_id() {
        assert_eq!(
            chain_id_str(r#"{"app_state":{"chain_id":"svc-mainnet-1"},"chain_id":"svc-testnet-1"}"#)
                .unwrap(),
            "svc-testnet-1"
        );
    }

    #[test]
    fn last_duplicate_wins() {
        assert_eq!(
            chain_id_str(r#"{"chain_id":"a","chain_id":"b"}"#).unwrap(),
            "b"
        );
    }

    #[test]
    fn decodes_escapes() {
        assert_eq!(
            chain_id_str(r#"{"chain_id":"svc-\u0074estnet-1"}"#).unwrap(),
            "svc-testnet-1"
        );
        assert_eq!(
            chain_id_str(r#"{"chain_id":"svc-\"q\"-1"}"#).unwrap(),
            "svc-\"q\"-1"
        );
    }

    #[test]
    fn rejects_malformed_documents() {
        for text in [
            r#"{"chain_id":123}"#,
            r#"{"chain_id":"a"#,
            r#"{"chain_id":"a"} trailing"#,
            r#"{"chain_id":"a",}"#,
            r#"{"chain_id":}"#,
            r#"{"no_chain_id":1}"#,
            r#"[]"#,
            r#""svc-testnet-1""#,
            r#"{"chain_id":"a" "chain_id":"b"}"#,
            r#"{"chain_id":"a\u00zz"}"#,
            r#"{"chain_id":"a", "n": 01}"#,
            r#"{"chain_id":"a", "n": tru}"#,
        ] {
            assert!(chain_id_str(text).is_err(), "accepted {text}");
        }
    }

    #[test]
    fn rejects_excessive_nesting() {
        let mut text = String::from(r#"{"chain_id":"a","x":"#);
        for _ in 0..(MAX_DEPTH + 2) {
            text.push('[');
        }
        for _ in 0..(MAX_DEPTH + 2) {
            text.push(']');
        }
        text.push('}');
        assert!(chain_id_str(&text).is_err());
    }

    #[test]
    fn reads_from_file() {
        let dir = std::env::temp_dir().join(format!(
            "svc-genesis-module-{}-{}",
            std::process::id(),
            std::time::SystemTime::now()
                .duration_since(std::time::UNIX_EPOCH)
                .unwrap()
                .as_nanos()
        ));
        std::fs::create_dir_all(&dir).unwrap();
        let path = dir.join("genesis.json");
        std::fs::write(&path, br#"{"chain_id":"svc-testnet-1"}"#).unwrap();
        assert_eq!(chain_id(&path).unwrap(), "svc-testnet-1");
        assert!(chain_id(&dir.join("missing.json")).is_err());
    }
}
