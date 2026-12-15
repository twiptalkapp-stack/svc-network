//! Strict profile configuration parsing and validation.
//!
//! The format is a deliberately small TOML subset (tables, strings, integers,
//! booleans, arrays of strings). A strict subset keeps the supervisor
//! dependency-free and auditable, and lets it reject anything ambiguous.

use std::collections::BTreeMap;
use std::fmt;
use std::path::{Component, Path, PathBuf};

use crate::sha256;
use crate::pe;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Network {
    Testnet,
    Mainnet,
    Devnet,
}

impl Network {
    pub fn parse(s: &str) -> Option<Network> {
        match s.trim().to_ascii_lowercase().as_str() {
            "testnet" => Some(Network::Testnet),
            "mainnet" => Some(Network::Mainnet),
            "devnet" => Some(Network::Devnet),
            _ => None,
        }
    }

    pub fn as_str(self) -> &'static str {
        match self {
            Network::Testnet => "testnet",
            Network::Mainnet => "mainnet",
            Network::Devnet => "devnet",
        }
    }

    /// Locally assigned, non-overlapping listener ranges. These are an
    /// operational isolation policy of this supervisor, not chain parameters.
    pub fn port_range(self) -> (u16, u16) {
        match self {
            Network::Testnet => (26000, 26999),
            Network::Mainnet => (36000, 36999),
            Network::Devnet => (27000, 27999),
        }
    }

    /// Network names that must never appear in a chain or network ID of this
    /// profile. Devnet is local-only and must never be confused with a public
    /// network.
    pub fn forbidden_names(self) -> &'static [&'static str] {
        match self {
            Network::Testnet => &["mainnet", "devnet"],
            Network::Mainnet => &["testnet", "devnet"],
            Network::Devnet => &["mainnet", "testnet"],
        }
    }
}

#[derive(Debug, Clone, PartialEq)]
pub enum Value {
    Str(String),
    Int(i64),
    Bool(bool),
    Arr(Vec<String>),
}

#[derive(Debug)]
pub struct ParseError {
    pub line: usize,
    pub message: String,
}

impl fmt::Display for ParseError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(f, "line {}: {}", self.line, self.message)
    }
}

#[derive(Debug, Default, Clone)]
pub struct Doc {
    map: BTreeMap<String, Value>,
}

impl Doc {
    pub fn get(&self, key: &str) -> Option<&Value> {
        self.map.get(key)
    }

    fn insert(&mut self, key: String, value: Value, line: usize) -> Result<(), ParseError> {
        if self.map.contains_key(&key) {
            return Err(ParseError {
                line,
                message: format!("duplicate key `{key}`"),
            });
        }
        self.map.insert(key, value);
        Ok(())
    }
}

fn valid_key(key: &str) -> bool {
    !key.is_empty()
        && key
            .chars()
            .all(|c| c.is_ascii_alphanumeric() || c == '_' || c == '-' || c == '.')
}

pub fn parse(text: &str) -> Result<Doc, ParseError> {
    let mut doc = Doc::default();
    let mut section = String::new();

    for (idx, raw) in text.lines().enumerate() {
        let line_no = idx + 1;
        let line = raw.trim();
        if line.is_empty() || line.starts_with('#') {
            continue;
        }
        if line.starts_with('[') {
            if !line.ends_with(']') {
                return Err(ParseError {
                    line: line_no,
                    message: "unterminated table header".into(),
                });
            }
            let name = line[1..line.len() - 1].trim();
            if !valid_key(name) {
                return Err(ParseError {
                    line: line_no,
                    message: format!("invalid table name `{name}`"),
                });
            }
            section = name.to_string();
            continue;
        }

        let (key, raw_value) = line.split_once('=').ok_or_else(|| ParseError {
            line: line_no,
            message: "expected `key = value`".into(),
        })?;
        let key = key.trim();
        if !valid_key(key) {
            return Err(ParseError {
                line: line_no,
                message: format!("invalid key `{key}`"),
            });
        }
        let full_key = if section.is_empty() {
            key.to_string()
        } else {
            format!("{section}.{key}")
        };
        let value = parse_value(raw_value.trim(), line_no)?;
        doc.insert(full_key, value, line_no)?;
    }

    Ok(doc)
}

fn parse_value(raw: &str, line: usize) -> Result<Value, ParseError> {
    if raw.is_empty() {
        return Err(ParseError {
            line,
            message: "missing value".into(),
        });
    }
    if raw.starts_with('"') {
        if !raw.ends_with('"') || raw.len() < 2 {
            return Err(ParseError {
                line,
                message: "unterminated string".into(),
            });
        }
        return Ok(Value::Str(unescape(&raw[1..raw.len() - 1], line)?));
    }
    // TOML literal string: no escapes, convenient for Windows paths.
    if raw.starts_with('\'') {
        if !raw.ends_with('\'') || raw.len() < 2 {
            return Err(ParseError {
                line,
                message: "unterminated literal string".into(),
            });
        }
        return Ok(Value::Str(raw[1..raw.len() - 1].to_string()));
    }
    if raw == "true" {
        return Ok(Value::Bool(true));
    }
    if raw == "false" {
        return Ok(Value::Bool(false));
    }
    if raw.starts_with('[') {
        if !raw.ends_with(']') {
            return Err(ParseError {
                line,
                message: "unterminated array".into(),
            });
        }
        let inner = raw[1..raw.len() - 1].trim();
        if inner.is_empty() {
            return Ok(Value::Arr(Vec::new()));
        }
        let mut items = Vec::new();
        for part in split_array(inner, line)? {
            let part = part.trim();
            if !part.starts_with('"') || !part.ends_with('"') || part.len() < 2 {
                return Err(ParseError {
                    line,
                    message: "array items must be quoted strings".into(),
                });
            }
            items.push(unescape(&part[1..part.len() - 1], line)?);
        }
        return Ok(Value::Arr(items));
    }
    let cleaned = raw.replace('_', "");
    cleaned.parse::<i64>().map(Value::Int).map_err(|_| ParseError {
        line,
        message: format!("unrecognised value `{raw}`"),
    })
}

fn split_array(inner: &str, line: usize) -> Result<Vec<String>, ParseError> {
    let mut parts = Vec::new();
    let mut current = String::new();
    let mut in_string = false;
    let mut escaped = false;
    for ch in inner.chars() {
        if escaped {
            current.push(ch);
            escaped = false;
            continue;
        }
        match ch {
            '\\' if in_string => {
                current.push(ch);
                escaped = true;
            }
            '"' => {
                in_string = !in_string;
                current.push(ch);
            }
            ',' if !in_string => {
                parts.push(std::mem::take(&mut current));
            }
            _ => current.push(ch),
        }
    }
    if in_string {
        return Err(ParseError {
            line,
            message: "unterminated string in array".into(),
        });
    }
    parts.push(current);
    Ok(parts)
}

fn unescape(s: &str, line: usize) -> Result<String, ParseError> {
    let mut out = String::with_capacity(s.len());
    let mut chars = s.chars();
    while let Some(c) = chars.next() {
        if c == '\\' {
            match chars.next() {
                Some('"') => out.push('"'),
                Some('\\') => out.push('\\'),
                Some('n') => out.push('\n'),
                Some('t') => out.push('\t'),
                Some(other) => {
                    return Err(ParseError {
                        line,
                        message: format!("unsupported escape `\\{other}`"),
                    })
                }
                None => {
                    return Err(ParseError {
                        line,
                        message: "trailing backslash".into(),
                    })
                }
            }
        } else {
            out.push(c);
        }
    }
    Ok(out)
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum Level {
    Error,
    Warning,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Issue {
    pub level: Level,
    pub code: &'static str,
    pub message: String,
}

impl Issue {
    pub fn error(code: &'static str, message: impl Into<String>) -> Self {
        Self {
            level: Level::Error,
            code,
            message: message.into(),
        }
    }

    pub fn warning(code: &'static str, message: impl Into<String>) -> Self {
        Self {
            level: Level::Warning,
            code,
            message: message.into(),
        }
    }

    pub fn is_error(&self) -> bool {
        self.level == Level::Error
    }
}

#[derive(Debug, Clone, Default)]
pub struct ChainCfg {
    pub chain_id: String,
    pub network_id: String,
    pub genesis_file: String,
    pub genesis_sha256: String,
}

#[derive(Debug, Clone)]
pub struct NodeCfg {
    pub binary: String,
    pub binary_sha256: String,
    pub home_dir: String,
    pub command: Vec<String>,
    pub moniker: String,
    pub startup_timeout_secs: u64,
}

impl Default for NodeCfg {
    fn default() -> Self {
        Self {
            binary: String::new(),
            binary_sha256: String::new(),
            home_dir: String::new(),
            command: Vec::new(),
            moniker: "svc-validator".into(),
            startup_timeout_secs: 30,
        }
    }
}

#[derive(Debug, Clone)]
pub struct ProfileConfig {
    pub schema_version: i64,
    pub network: String,
    pub chain: ChainCfg,
    pub node: NodeCfg,
    pub rpc_listen: String,
    pub p2p_listen: String,
    pub seeds: String,
    pub allow_mainnet: bool,
    pub mainnet_acknowledged: bool,
    pub source: Option<PathBuf>,
}

impl Default for ProfileConfig {
    fn default() -> Self {
        Self {
            schema_version: 1,
            network: String::new(),
            chain: ChainCfg::default(),
            node: NodeCfg::default(),
            rpc_listen: String::new(),
            p2p_listen: String::new(),
            seeds: String::new(),
            allow_mainnet: false,
            mainnet_acknowledged: false,
            source: None,
        }
    }
}

fn get_str(doc: &Doc, key: &str, default: &str, issues: &mut Vec<Issue>) -> String {
    match doc.get(key) {
        Some(Value::Str(s)) => s.clone(),
        Some(_) => {
            issues.push(Issue::error("type", format!("`{key}` must be a string")));
            default.to_string()
        }
        None => default.to_string(),
    }
}

fn get_int(doc: &Doc, key: &str, default: i64, issues: &mut Vec<Issue>) -> i64 {
    match doc.get(key) {
        Some(Value::Int(i)) => *i,
        Some(_) => {
            issues.push(Issue::error("type", format!("`{key}` must be an integer")));
            default
        }
        None => default,
    }
}

fn get_bool(doc: &Doc, key: &str, default: bool, issues: &mut Vec<Issue>) -> bool {
    match doc.get(key) {
        Some(Value::Bool(b)) => *b,
        Some(_) => {
            issues.push(Issue::error("type", format!("`{key}` must be a boolean")));
            default
        }
        None => default,
    }
}

fn get_arr(doc: &Doc, key: &str, issues: &mut Vec<Issue>) -> Vec<String> {
    match doc.get(key) {
        Some(Value::Arr(a)) => a.clone(),
        Some(_) => {
            issues.push(Issue::error(
                "type",
                format!("`{key}` must be an array of strings"),
            ));
            Vec::new()
        }
        None => Vec::new(),
    }
}

impl ProfileConfig {
    pub fn from_doc(doc: &Doc) -> Result<Self, Vec<Issue>> {
        let mut issues = Vec::new();
        let mut cfg = ProfileConfig {
            schema_version: get_int(doc, "schema_version", 1, &mut issues),
            network: get_str(doc, "network", "", &mut issues),
            chain: ChainCfg {
                chain_id: get_str(doc, "chain.chain_id", "", &mut issues),
                network_id: get_str(doc, "chain.network_id", "", &mut issues),
                genesis_file: get_str(doc, "chain.genesis_file", "", &mut issues),
                genesis_sha256: get_str(doc, "chain.genesis_sha256", "", &mut issues),
            },
            node: NodeCfg {
                binary: get_str(doc, "node.binary", "", &mut issues),
                binary_sha256: get_str(doc, "node.binary_sha256", "", &mut issues),
                home_dir: get_str(doc, "node.home_dir", "", &mut issues),
                command: get_arr(doc, "node.command", &mut issues),
                moniker: get_str(doc, "node.moniker", "svc-validator", &mut issues),
                startup_timeout_secs: get_int(doc, "node.startup_timeout_secs", 30, &mut issues)
                    .max(1) as u64,
            },
            rpc_listen: get_str(doc, "rpc.listen", "", &mut issues),
            p2p_listen: get_str(doc, "p2p.listen", "", &mut issues),
            seeds: get_str(doc, "p2p.seeds", "", &mut issues),
            allow_mainnet: get_bool(doc, "security.allow_mainnet", false, &mut issues),
            mainnet_acknowledged: get_bool(doc, "security.mainnet_acknowledged", false, &mut issues),
            source: None,
        };
        cfg.node.moniker = cfg.node.moniker.trim().to_string();
        if issues.is_empty() {
            Ok(cfg)
        } else {
            Err(issues)
        }
    }

    pub fn load(path: &Path) -> Result<ProfileConfig, Vec<Issue>> {
        let text = std::fs::read_to_string(path).map_err(|e| {
            vec![Issue::error(
                "config.read",
                format!("cannot read config `{}`: {e}", path.display()),
            )]
        })?;
        let doc = parse(&text).map_err(|e| {
            vec![Issue::error(
                "config.parse",
                format!("cannot parse config `{}`: {e}", path.display()),
            )]
        })?;
        let mut cfg = ProfileConfig::from_doc(&doc)?;
        cfg.source = Some(path.to_path_buf());
        Ok(cfg)
    }
}

pub fn is_placeholder(value: &str) -> bool {
    let t = value.trim();
    if t.is_empty() {
        return true;
    }
    let upper = t.to_ascii_uppercase();
    t.contains('<')
        || t.contains('>')
        || upper.starts_with("REQUIRED")
        || upper.starts_with("REPLACE")
        || upper.starts_with("CHANGEME")
        || upper.starts_with("TODO")
        || upper.starts_with("EXAMPLE")
        || upper.contains("YOUR_")
        || upper.contains("PLACEHOLDER")
}

pub fn is_sha256_hex(value: &str) -> bool {
    value.len() == 64 && value.chars().all(|c| c.is_ascii_hexdigit())
}

pub fn parse_port(listen: &str) -> Option<u16> {
    let s = listen.trim();
    let s = s.strip_prefix("tcp://").unwrap_or(s);
    let (_, port) = s.rsplit_once(':')?;
    port.trim().parse::<u16>().ok()
}

pub fn listen_host(listen: &str) -> Option<&str> {
    let s = listen.trim();
    let s = s.strip_prefix("tcp://").unwrap_or(s);
    let (host, _) = s.rsplit_once(':')?;
    Some(host.trim_start_matches('[').trim_end_matches(']'))
}

fn normalize_lexical(path: &Path) -> PathBuf {
    let mut out = PathBuf::new();
    for comp in path.components() {
        match comp {
            Component::CurDir => {}
            Component::ParentDir => {
                out.pop();
            }
            other => out.push(other.as_os_str()),
        }
    }
    out
}

fn resolve_for_compare(path: &Path, base: &Path) -> PathBuf {
    let absolute = if path.is_absolute() {
        path.to_path_buf()
    } else {
        base.join(path)
    };
    if let Ok(c) = absolute.canonicalize() {
        return c;
    }
    if let (Some(parent), Some(name)) = (absolute.parent(), absolute.file_name()) {
        if let Ok(pc) = parent.canonicalize() {
            return pc.join(name);
        }
    }
    normalize_lexical(&absolute)
}

fn path_key(path: &Path) -> String {
    let s = path.to_string_lossy().replace('\\', "/");
    if cfg!(windows) {
        s.to_ascii_lowercase()
    } else {
        s
    }
}

/// Loopback or RFC1918/ULA host. Devnet profiles may only contact local hosts.
pub fn is_local_host(host: &str) -> bool {
    let host = host.trim_start_matches('[').trim_end_matches(']');
    if host == "localhost" || host == "::1" {
        return true;
    }
    if let Ok(ip) = host.parse::<std::net::IpAddr>() {
        return match ip {
            std::net::IpAddr::V4(v4) => {
                v4.is_loopback() || v4.is_private() || v4.is_link_local()
            }
            std::net::IpAddr::V6(v6) => v6.is_loopback(),
        };
    }
    false
}

pub fn is_within(base: &Path, child: &Path) -> bool {
    let base = resolve_for_compare(base, base);
    let child = resolve_for_compare(child, base.as_path());
    let b = path_key(&base);
    let c = path_key(&child);
    c == b || c.starts_with(&format!("{b}/"))
}

const ALLOWED_PLACEHOLDERS: [&str; 5] = ["{binary}", "{home}", "{chain_id}", "{network}", "{config}"];

pub fn substitute_command(template: &[String], values: &[(&str, &str)]) -> Vec<String> {
    template
        .iter()
        .map(|arg| {
            let mut out = arg.clone();
            for (token, value) in values {
                out = out.replace(token, value);
            }
            out
        })
        .collect()
}

impl ProfileConfig {
    /// Full validation. `profile_root` is the per-network root directory; the
    /// node home directory must live inside it to prevent cross-network reuse.
    pub fn validate(&self, expected: Network, profile_root: &Path) -> Vec<Issue> {
        let mut issues = Vec::new();

        if self.schema_version != 1 {
            issues.push(Issue::error(
                "schema",
                format!("unsupported schema_version {} (expected 1)", self.schema_version),
            ));
        }

        match Network::parse(&self.network) {
            Some(n) if n == expected => {}
            Some(n) => issues.push(Issue::error(
                "network.mismatch",
                format!(
                    "config declares network `{}` but profile `{}` was selected; refusing cross-network use",
                    n.as_str(),
                    expected.as_str()
                ),
            )),
            None => issues.push(Issue::error(
                "network.invalid",
                format!(
                    "network must be `testnet`, `mainnet` or `devnet`, found `{}`",
                    self.network
                ),
            )),
        }

        // Chain identity.
        if is_placeholder(&self.chain.chain_id) {
            issues.push(Issue::error(
                "chain.chain_id",
                "chain.chain_id is required and must be the verified official value",
            ));
        } else if self.chain.chain_id.len() > 64
            || !self
                .chain
                .chain_id
                .chars()
                .all(|c| c.is_ascii_alphanumeric() || "-._".contains(c))
        {
            issues.push(Issue::error(
                "chain.chain_id.format",
                "chain.chain_id may only contain ASCII letters, digits, '-', '.', '_'",
            ));
        }

        if is_placeholder(&self.chain.network_id) {
            issues.push(Issue::error(
                "chain.network_id",
                "chain.network_id is required and must be the verified official value",
            ));
        }

        // Cross-network token guard: refuse a chain/network id that names any
        // other network profile.
        for (label, value) in [
            ("chain.chain_id", &self.chain.chain_id),
            ("chain.network_id", &self.chain.network_id),
        ] {
            if is_placeholder(value) {
                continue;
            }
            let lower = value.to_ascii_lowercase();
            for name in expected.forbidden_names() {
                if lower.contains(name) {
                    issues.push(Issue::error(
                        "network.cross_token",
                        format!(
                            "{label} contains `{name}` but the `{}` profile was selected; refusing cross-network use",
                            expected.as_str()
                        ),
                    ));
                }
            }
        }

        // Genesis pinning.
        if is_placeholder(&self.chain.genesis_file) {
            issues.push(Issue::error(
                "genesis.file",
                "chain.genesis_file is required and must point to the verified official genesis file",
            ));
        } else {
            let genesis_path = Path::new(&self.chain.genesis_file);
            if !genesis_path.is_file() {
                issues.push(Issue::error(
                    "genesis.missing",
                    format!("genesis file `{}` does not exist", genesis_path.display()),
                ));
            }
        }

        if !is_sha256_hex(&self.chain.genesis_sha256) {
            issues.push(Issue::error(
                "genesis.sha256",
                "chain.genesis_sha256 must be a 64-character hexadecimal SHA-256",
            ));
        } else if !is_placeholder(&self.chain.genesis_file) {
            match sha256::hash_file(Path::new(&self.chain.genesis_file)) {
                Ok(actual) => {
                    if actual != self.chain.genesis_sha256.to_ascii_lowercase() {
                        issues.push(Issue::error(
                            "genesis.hash_mismatch",
                            format!(
                                "genesis SHA-256 mismatch: config pins {}, file is {}",
                                self.chain.genesis_sha256.to_ascii_lowercase(),
                                actual
                            ),
                        ));
                    }
                }
                Err(e) => issues.push(Issue::error(
                    "genesis.hash_read",
                    format!("cannot hash genesis file: {e}"),
                )),
            }
        }

        // Genesis identity binding: the document itself must belong to this
        // chain, so a genesis from another network fails here and not only at
        // node start.
        if !is_placeholder(&self.chain.genesis_file) && Path::new(&self.chain.genesis_file).is_file()
        {
            match crate::genesis::chain_id(Path::new(&self.chain.genesis_file)) {
                Ok(id) if id == self.chain.chain_id => {}
                Ok(id) => issues.push(Issue::error(
                    "genesis.chain_id_mismatch",
                    format!(
                        "genesis chain_id `{id}` does not match chain.chain_id `{}`; refusing cross-network use",
                        self.chain.chain_id
                    ),
                )),
                Err(e) => issues.push(Issue::error(
                    "genesis.chain_id_unreadable",
                    format!("cannot read the genesis chain_id: {e}"),
                )),
            }
        }

        // Node binary.
        if is_placeholder(&self.node.binary) {
            issues.push(Issue::error(
                "node.binary",
                "node.binary is required and must point to the official SVC validator node executable",
            ));
        } else {
            let binary = Path::new(&self.node.binary);
            if !binary.is_file() {
                issues.push(Issue::error(
                    "node.binary.missing",
                    format!("node binary `{}` does not exist", binary.display()),
                ));
            } else {
                match pe::inspect(binary) {
                    Ok(info) if !info.is_pe => issues.push(Issue::error(
                        "node.binary.not_pe",
                        format!(
                            "node binary `{}` is not a Windows PE executable",
                            binary.display()
                        ),
                    )),
                    Ok(info) if !info.is_x64() => issues.push(Issue::error(
                        "node.binary.arch",
                        format!(
                            "node binary `{}` is {} but x86-64 is required",
                            binary.display(),
                            info.machine_name()
                        ),
                    )),
                    Ok(_) => {}
                    Err(e) => issues.push(Issue::error(
                        "node.binary.read",
                        format!("cannot inspect node binary: {e}"),
                    )),
                }
            }
        }

        // Optional pin. A configured pin must match before any command treats
        // the config as usable, so a swapped binary fails like a swapped genesis.
        let pin = self.node.binary_sha256.trim().to_ascii_lowercase();
        if !pin.is_empty() {
            if is_placeholder(&pin) || !is_sha256_hex(&pin) {
                issues.push(Issue::error(
                    "node.binary.sha256",
                    "node.binary_sha256 must be a 64-character hexadecimal SHA-256",
                ));
            } else if Path::new(&self.node.binary).is_file() {
                match sha256::hash_file(Path::new(&self.node.binary)) {
                    Ok(actual) if actual != pin => issues.push(Issue::error(
                        "node.binary.hash_mismatch",
                        format!("node binary SHA-256 mismatch: config pins {pin}, file is {actual}"),
                    )),
                    Ok(_) => {}
                    Err(e) => issues.push(Issue::error(
                        "node.binary.hash_read",
                        format!("cannot hash node binary: {e}"),
                    )),
                }
            }
        } else if Path::new(&self.node.binary).is_file() {
            issues.push(Issue::warning(
                "node.binary.unpinned",
                "node.binary_sha256 is not set; the supervisor will start whatever file sits at node.binary",
            ));
        }

        // Node home must stay inside the per-network root.
        if is_placeholder(&self.node.home_dir) {
            issues.push(Issue::error(
                "node.home_dir",
                "node.home_dir is required",
            ));
        } else if !is_within(profile_root, Path::new(&self.node.home_dir)) {
            issues.push(Issue::error(
                "node.home_dir.escape",
                format!(
                    "node.home_dir `{}` must be inside the {} profile root `{}`",
                    self.node.home_dir,
                    expected.as_str(),
                    profile_root.display()
                ),
            ));
        }

        // Launch command.
        if self.node.command.is_empty() {
            issues.push(Issue::error(
                "node.command",
                "node.command is required, e.g. [\"{binary}\", \"start\", \"--home\", \"{home}\"]",
            ));
        } else {
            if self.node.command[0] != "{binary}" {
                issues.push(Issue::error(
                    "node.command.binary",
                    "node.command[0] must be exactly `{binary}` so only the configured node executable is launched",
                ));
            }
            for arg in &self.node.command {
                let mut rest = arg.as_str();
                while let Some(open) = rest.find('{') {
                    let after = &rest[open..];
                    let close = match after.find('}') {
                        Some(c) => c,
                        None => {
                            issues.push(Issue::error(
                                "node.command.placeholder",
                                format!("unterminated placeholder in `{arg}`"),
                            ));
                            break;
                        }
                    };
                    let token = &after[..=close];
                    if !ALLOWED_PLACEHOLDERS.contains(&token) {
                        issues.push(Issue::error(
                            "node.command.placeholder",
                            format!(
                                "unknown placeholder `{token}` in `{arg}` (allowed: {})",
                                ALLOWED_PLACEHOLDERS.join(", ")
                            ),
                        ));
                    }
                    rest = &after[close + 1..];
                }
            }
        }

        if self.node.moniker.is_empty() {
            issues.push(Issue::warning(
                "node.moniker",
                "node.moniker is empty; a default will be used",
            ));
        }

        // Listener port isolation.
        let (lo, hi) = expected.port_range();
        for (label, listen) in [("rpc.listen", &self.rpc_listen), ("p2p.listen", &self.p2p_listen)] {
            if listen.trim().is_empty() {
                issues.push(Issue::error(label, format!("{label} is required")));
                continue;
            }
            match parse_port(listen) {
                Some(port) if port >= lo && port <= hi => {}
                Some(port) => issues.push(Issue::error(
                    "port.range",
                    format!(
                        "{label} port {port} is outside the {} isolation range {lo}-{hi}",
                        expected.as_str()
                    ),
                )),
                None => issues.push(Issue::error(
                    "port.format",
                    format!("{label} `{listen}` is not a tcp://host:port endpoint"),
                )),
            }
        }

        if let Some(host) = listen_host(&self.rpc_listen) {
            if host == "0.0.0.0" || host == "::" || host == "[::]" {
                issues.push(Issue::warning(
                    "rpc.exposed",
                    "rpc.listen binds to all interfaces; expose RPC only behind a firewall or tunnel",
                ));
            }
        }

        // Seeds format.
        if !self.seeds.trim().is_empty() {
            for seed in self.seeds.split(',') {
                let seed = seed.trim();
                if seed.is_empty() {
                    continue;
                }
                let ok = seed
                    .split_once('@')
                    .map(|(id, addr)| !id.is_empty() && addr.rsplit_once(':').is_some())
                    .unwrap_or(false);
                if !ok {
                    issues.push(Issue::error(
                        "p2p.seeds.format",
                        format!("seed `{seed}` must be `nodeid@host:port`"),
                    ));
                }
            }
        } else {
            issues.push(Issue::warning(
                "p2p.seeds.empty",
                "p2p.seeds is empty; supply verified official seeds before syncing",
            ));
        }

        // Mainnet fail-closed gate.
        match expected {
            Network::Mainnet => {
                if !self.allow_mainnet {
                    issues.push(Issue::error(
                        "mainnet.fail_closed",
                        "mainnet is fail-closed: set security.allow_mainnet = true only after official mainnet parameters and security requirements are verified",
                    ));
                }
                if !self.mainnet_acknowledged {
                    issues.push(Issue::error(
                        "mainnet.ack",
                        "mainnet is fail-closed: set security.mainnet_acknowledged = true only after explicit approval",
                    ));
                }
            }
            Network::Testnet => {
                if self.allow_mainnet {
                    issues.push(Issue::error(
                        "testnet.mainnet_flag",
                        "security.allow_mainnet must be false in a testnet profile",
                    ));
                }
                if self.mainnet_acknowledged {
                    issues.push(Issue::error(
                        "testnet.mainnet_ack",
                        "security.mainnet_acknowledged must be false in a testnet profile",
                    ));
                }
            }
            Network::Devnet => {
                if self.allow_mainnet {
                    issues.push(Issue::error(
                        "devnet.mainnet_flag",
                        "security.allow_mainnet must be false in a local devnet profile",
                    ));
                }
                if self.mainnet_acknowledged {
                    issues.push(Issue::error(
                        "devnet.mainnet_ack",
                        "security.mainnet_acknowledged must be false in a local devnet profile",
                    ));
                }
                if !is_placeholder(&self.chain.chain_id)
                    && !self.chain.chain_id.starts_with("svc-local-")
                {
                    issues.push(Issue::error(
                        "devnet.chain_id_local",
                        "a devnet chain_id must start with `svc-local-`; public testnet and mainnet chain IDs require founder approval",
                    ));
                }
                if !is_placeholder(&self.chain.network_id)
                    && !self.chain.network_id.starts_with("svc-local-")
                {
                    issues.push(Issue::error(
                        "devnet.network_id_local",
                        "a devnet network_id must start with `svc-local-`",
                    ));
                }
                if let Some(host) = listen_host(&self.rpc_listen) {
                    if !is_local_host(host) {
                        issues.push(Issue::error(
                            "devnet.rpc_local",
                            format!(
                                "devnet rpc.listen host `{host}` is not loopback; a local devnet must not expose RPC"
                            ),
                        ));
                    }
                }
                for seed in self.seeds.split(',') {
                    let seed = seed.trim();
                    if seed.is_empty() {
                        continue;
                    }
                    if let Some((_, addr)) = seed.split_once('@') {
                        if let Some((host, _)) = addr.rsplit_once(':') {
                            if !is_local_host(host) {
                                issues.push(Issue::error(
                                    "devnet.seed_local",
                                    format!(
                                        "devnet seed host `{host}` is not loopback or private; a local devnet must not contact public networks"
                                    ),
                                ));
                            }
                        }
                    }
                }
            }
        }

        issues
    }

    pub fn resolved_command(&self) -> Vec<String> {
        substitute_command(
            &self.node.command,
            &[
                ("{binary}", &self.node.binary),
                ("{home}", &self.node.home_dir),
                ("{chain_id}", &self.chain.chain_id),
                ("{network}", &self.network),
                (
                    "{config}",
                    self.source
                        .as_ref()
                        .map(|p| p.to_string_lossy().to_string())
                        .as_deref()
                        .unwrap_or(""),
                ),
            ],
        )
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn valid_testnet_doc() -> String {
        format!(
            r#"
schema_version = 1
network = "testnet"

[chain]
chain_id = "svc-testnet-1"
network_id = "svc-testnet"
genesis_file = "{genesis}"
genesis_sha256 = "{hash}"

[node]
binary = "{binary}"
home_dir = "{home}"
command = ["{{binary}}", "start", "--home", "{{home}}", "--chain-id", "{{chain_id}}"]
moniker = "svc-testnet-validator"

[rpc]
listen = "tcp://127.0.0.1:26657"

[p2p]
listen = "tcp://0.0.0.0:26656"
seeds = "abc123@seed.example.net:26656"

[security]
allow_mainnet = false
mainnet_acknowledged = false
"#,
            genesis = toml_escape(&fixture_genesis()),
            hash = fixture_hash(),
            binary = toml_escape(&fixture_binary()),
            home = toml_escape(&fixture_home().display().to_string()),
        )
    }

    fn tmpdir(name: &str) -> PathBuf {
        let dir = std::env::temp_dir().join(format!(
            "svc-validator-test-{name}-{}-{}",
            std::process::id(),
            std::time::SystemTime::now()
                .duration_since(std::time::UNIX_EPOCH)
                .unwrap()
                .as_nanos()
        ));
        std::fs::create_dir_all(&dir).unwrap();
        dir
    }

    fn fixture_genesis() -> String {
        static PATH: std::sync::OnceLock<PathBuf> = std::sync::OnceLock::new();
        PATH.get_or_init(|| {
            let dir = std::env::temp_dir().join("svc-validator-fixtures");
            std::fs::create_dir_all(&dir).unwrap();
            let p = dir.join("genesis.json");
            std::fs::write(&p, br#"{"chain_id":"svc-testnet-1"}"#).unwrap();
            p
        })
        .display()
        .to_string()
    }

    fn fixture_hash() -> String {
        sha256::hash_file(Path::new(&fixture_genesis())).unwrap()
    }

    fn fixture_devnet_genesis() -> String {
        static PATH: std::sync::OnceLock<PathBuf> = std::sync::OnceLock::new();
        PATH.get_or_init(|| {
            let dir = std::env::temp_dir().join("svc-validator-fixtures");
            std::fs::create_dir_all(&dir).unwrap();
            let p = dir.join("genesis-devnet.json");
            std::fs::write(&p, br#"{"chain_id":"svc-local-devnet-1"}"#).unwrap();
            p
        })
        .display()
        .to_string()
    }

    fn write_genesis(name: &str, body: &[u8]) -> String {
        let path = tmpdir(name).join("genesis.json");
        std::fs::write(&path, body).unwrap();
        path.display().to_string()
    }

    fn hash_of(path: &str) -> String {
        sha256::hash_file(Path::new(path)).unwrap()
    }

    fn fixture_binary() -> String {
        static PATH: std::sync::OnceLock<PathBuf> = std::sync::OnceLock::new();
        PATH.get_or_init(|| {
            let dir = std::env::temp_dir().join("svc-validator-fixtures");
            std::fs::create_dir_all(&dir).unwrap();
            let p = dir.join("node.exe");
            let mut b = vec![0u8; 0x200];
            b[0] = b'M';
            b[1] = b'Z';
            let e: u32 = 0x80;
            b[0x3c..0x40].copy_from_slice(&e.to_le_bytes());
            b[0x80..0x84].copy_from_slice(b"PE\0\0");
            b[0x84..0x86].copy_from_slice(&pe::MACHINE_AMD64.to_le_bytes());
            std::fs::write(&p, b).unwrap();
            p
        })
        .display()
        .to_string()
    }

    fn fixture_home() -> PathBuf {
        std::env::temp_dir().join("svc-validator-fixtures").join("data")
    }

    fn toml_escape(value: &str) -> String {
        value.replace('\\', "\\\\").replace('"', "\\\"")
    }

    #[test]
    fn parses_valid_testnet() {
        let doc = parse(&valid_testnet_doc()).unwrap();
        let cfg = ProfileConfig::from_doc(&doc).unwrap();
        let issues = cfg.validate(Network::Testnet, &std::env::temp_dir().join("svc-validator-fixtures"));
        assert!(issues.iter().all(|i| !i.is_error()), "unexpected errors: {issues:?}");
    }

    /// The templates the binary ships are the ones an operator copies. They
    /// must parse and must fail validation, so a placeholder that is dropped
    /// from `config/mainnet.toml` or `config/testnet.toml` is caught here
    /// instead of by a real operator on a real host.
    fn shipped(name: &str) -> ProfileConfig {
        let text = match name {
            "mainnet" => include_str!("../config/mainnet.toml"),
            "testnet" => include_str!("../config/testnet.toml"),
            "devnet" => include_str!("../config/devnet.toml"),
            other => panic!("unknown shipped profile {other}"),
        };
        let dir = tmpdir(&format!("shipped-{name}"));
        let path = dir.join(format!("{name}.toml"));
        std::fs::write(&path, text).unwrap();
        ProfileConfig::load(&path)
            .unwrap_or_else(|issues| panic!("shipped {name} template must parse: {issues:?}"))
    }

    #[test]
    fn every_shipped_template_is_refused_until_an_operator_fills_it() {
        for (name, network) in [
            ("mainnet", Network::Mainnet),
            ("testnet", Network::Testnet),
            ("devnet", Network::Devnet),
        ] {
            let cfg = shipped(name);
            let issues = cfg.validate(network, &std::env::temp_dir().join("svc-validator-fixtures"));
            assert!(
                issues.iter().any(|i| i.is_error()),
                "the shipped {name} template validated as usable: {issues:?}"
            );
        }
    }

    #[test]
    fn shipped_mainnet_template_still_names_its_placeholders() {
        let cfg = shipped("mainnet");
        let issues = cfg.validate(Network::Mainnet, &std::env::temp_dir().join("svc-validator-fixtures"));
        assert!(
            issues.iter().any(|i| i.message.to_ascii_uppercase().contains("REQUIRED")),
            "the shipped mainnet template should still carry REQUIRED placeholders: {issues:?}"
        );
    }

    #[test]
    fn rejects_placeholder_chain_id() {
        let text = valid_testnet_doc().replace("svc-testnet-1", "REQUIRED_TESTNET_CHAIN_ID");
        let cfg = ProfileConfig::from_doc(&parse(&text).unwrap()).unwrap();
        let issues = cfg.validate(Network::Testnet, &std::env::temp_dir().join("svc-validator-fixtures"));
        assert!(issues.iter().any(|i| i.code == "chain.chain_id"));
    }

    #[test]
    fn rejects_network_mismatch() {
        let cfg = ProfileConfig::from_doc(&parse(&valid_testnet_doc()).unwrap()).unwrap();
        let issues = cfg.validate(Network::Mainnet, &std::env::temp_dir().join("svc-validator-fixtures"));
        assert!(issues.iter().any(|i| i.code == "network.mismatch"));
        assert!(issues.iter().any(|i| i.code == "mainnet.fail_closed"));
    }

    #[test]
    fn mainnet_fail_closed() {
        let text = valid_testnet_doc()
            .replace("network = \"testnet\"", "network = \"mainnet\"")
            .replace("svc-testnet-1", "svc-mainnet-1")
            .replace("svc-testnet", "svc-mainnet")
            .replace("26657", "36657")
            .replace("26656", "36656")
            .replace("seed.example.net:26656", "seed.example.net:36656");
        let cfg = ProfileConfig::from_doc(&parse(&text).unwrap()).unwrap();
        let issues = cfg.validate(Network::Mainnet, &std::env::temp_dir().join("svc-validator-fixtures"));
        assert!(issues.iter().any(|i| i.code == "mainnet.fail_closed"));
        assert!(issues.iter().any(|i| i.code == "mainnet.ack"));
    }

    #[test]
    fn rejects_port_outside_range() {
        let text = valid_testnet_doc().replace("tcp://127.0.0.1:26657", "tcp://127.0.0.1:46657");
        let cfg = ProfileConfig::from_doc(&parse(&text).unwrap()).unwrap();
        let issues = cfg.validate(Network::Testnet, &std::env::temp_dir().join("svc-validator-fixtures"));
        assert!(issues.iter().any(|i| i.code == "port.range"));
    }

    #[test]
    fn rejects_home_outside_root() {
        let outside = tmpdir("outside");
        let text = valid_testnet_doc().replace(
            &toml_escape(&fixture_home().display().to_string()),
            &toml_escape(&outside.display().to_string()),
        );
        let cfg = ProfileConfig::from_doc(&parse(&text).unwrap()).unwrap();
        let issues = cfg.validate(
            Network::Testnet,
            &std::env::temp_dir().join("svc-validator-fixtures").join("profile-root"),
        );
        assert!(issues.iter().any(|i| i.code == "node.home_dir.escape"));
    }

    #[test]
    fn rejects_cross_network_chain_id() {
        let text = valid_testnet_doc().replace("svc-testnet-1", "svc-mainnet-1");
        let cfg = ProfileConfig::from_doc(&parse(&text).unwrap()).unwrap();
        let issues = cfg.validate(Network::Testnet, &std::env::temp_dir().join("svc-validator-fixtures"));
        assert!(issues.iter().any(|i| i.code == "network.cross_token"));
    }

    #[test]
    fn rejects_unknown_placeholder() {
        let text = valid_testnet_doc().replace("\"{chain_id}\"", "\"{chainid}\"");
        let cfg = ProfileConfig::from_doc(&parse(&text).unwrap()).unwrap();
        let issues = cfg.validate(Network::Testnet, &std::env::temp_dir().join("svc-validator-fixtures"));
        assert!(issues.iter().any(|i| i.code == "node.command.placeholder"));
    }


    #[test]
    fn rejects_genesis_from_another_network() {
        let genesis = write_genesis("genesis-mainnet", br#"{"chain_id":"svc-mainnet-1"}"#);
        let text = valid_testnet_doc()
            .replace(&toml_escape(&fixture_genesis()), &toml_escape(&genesis))
            .replace(&fixture_hash(), &hash_of(&genesis));
        let cfg = ProfileConfig::from_doc(&parse(&text).unwrap()).unwrap();
        let issues = cfg.validate(
            Network::Testnet,
            &std::env::temp_dir().join("svc-validator-fixtures"),
        );
        assert!(
            issues.iter().any(|i| i.code == "genesis.chain_id_mismatch"),
            "{issues:?}"
        );
    }

    #[test]
    fn rejects_unreadable_genesis_identity() {
        let genesis = write_genesis("genesis-unreadable", b"{}");
        let text = valid_testnet_doc()
            .replace(&toml_escape(&fixture_genesis()), &toml_escape(&genesis))
            .replace(&fixture_hash(), &hash_of(&genesis));
        let cfg = ProfileConfig::from_doc(&parse(&text).unwrap()).unwrap();
        let issues = cfg.validate(
            Network::Testnet,
            &std::env::temp_dir().join("svc-validator-fixtures"),
        );
        assert!(
            issues.iter().any(|i| i.code == "genesis.chain_id_unreadable"),
            "{issues:?}"
        );
    }

    fn with_binary_pin(text: &str, pin: &str) -> String {
        let line = format!("binary = \"{}\"\n", toml_escape(&fixture_binary()));
        text.replace(&line, &format!("{line}binary_sha256 = \"{pin}\"\n"))
    }

    fn testnet_issues(text: &str) -> Vec<Issue> {
        let cfg = ProfileConfig::from_doc(&parse(text).unwrap()).unwrap();
        cfg.validate(
            Network::Testnet,
            &std::env::temp_dir().join("svc-validator-fixtures"),
        )
    }

    #[test]
    fn accepts_matching_binary_pin() {
        let pin = hash_of(&fixture_binary());
        let issues = testnet_issues(&with_binary_pin(&valid_testnet_doc(), &pin));
        assert!(
            issues.iter().all(|i| !i.is_error()),
            "unexpected errors: {issues:?}"
        );
        assert!(
            !issues.iter().any(|i| i.code == "node.binary.unpinned"),
            "{issues:?}"
        );
    }

    #[test]
    fn rejects_binary_pin_mismatch() {
        let pin = "a".repeat(64);
        let issues = testnet_issues(&with_binary_pin(&valid_testnet_doc(), &pin));
        let issue = issues
            .iter()
            .find(|i| i.code == "node.binary.hash_mismatch")
            .unwrap_or_else(|| panic!("no mismatch issue: {issues:?}"));
        assert!(issue.is_error());
        assert!(
            issue.message.contains(&pin) && issue.message.contains(&hash_of(&fixture_binary())),
            "the failure must print both hashes: {}",
            issue.message
        );
    }

    #[test]
    fn rejects_malformed_binary_pin() {
        for pin in ["abc", &"z".repeat(64), "REQUIRED_BINARY_SHA256"] {
            let issues = testnet_issues(&with_binary_pin(&valid_testnet_doc(), pin));
            assert!(
                issues.iter().any(|i| i.code == "node.binary.sha256"),
                "pin {pin}: {issues:?}"
            );
        }
    }

    #[test]
    fn warns_when_the_binary_is_unpinned() {
        let issues = testnet_issues(&valid_testnet_doc());
        assert!(
            issues.iter().all(|i| !i.is_error()),
            "unexpected errors: {issues:?}"
        );
        assert!(
            issues
                .iter()
                .any(|i| i.code == "node.binary.unpinned" && !i.is_error()),
            "{issues:?}"
        );
    }

    fn valid_devnet_doc() -> String {
        let genesis = fixture_devnet_genesis();
        format!(
            r#"
schema_version = 1
network = "devnet"

[chain]
chain_id = "svc-local-devnet-1"
network_id = "svc-local-devnet-1"
genesis_file = "{genesis}"
genesis_sha256 = "{hash}"

[node]
binary = "{binary}"
home_dir = "{home}"
command = ["{{binary}}", "start", "--home", "{{home}}"]
moniker = "svc-devnet-validator"

[rpc]
listen = "tcp://127.0.0.1:27657"

[p2p]
listen = "tcp://127.0.0.1:27656"
seeds = "abc123@127.0.0.1:27656"

[security]
allow_mainnet = false
mainnet_acknowledged = false
"#,
            genesis = toml_escape(&genesis),
            hash = hash_of(&genesis),
            binary = toml_escape(&fixture_binary()),
            home = toml_escape(&fixture_home().display().to_string()),
        )
    }

    #[test]
    fn parses_valid_devnet() {
        let cfg = ProfileConfig::from_doc(&parse(&valid_devnet_doc()).unwrap()).unwrap();
        let issues = cfg.validate(
            Network::Devnet,
            &std::env::temp_dir().join("svc-validator-fixtures"),
        );
        assert!(issues.iter().all(|i| !i.is_error()), "unexpected errors: {issues:?}");
    }

    #[test]
    fn devnet_rejects_public_rpc() {
        let text = valid_devnet_doc().replace("tcp://127.0.0.1:27657", "tcp://0.0.0.0:27657");
        let cfg = ProfileConfig::from_doc(&parse(&text).unwrap()).unwrap();
        let issues = cfg.validate(
            Network::Devnet,
            &std::env::temp_dir().join("svc-validator-fixtures"),
        );
        assert!(issues.iter().any(|i| i.code == "devnet.rpc_local"), "{issues:?}");
    }

    #[test]
    fn devnet_rejects_public_seed() {
        let text = valid_devnet_doc().replace("abc123@127.0.0.1:27656", "abc123@seed.example.net:27656");
        let cfg = ProfileConfig::from_doc(&parse(&text).unwrap()).unwrap();
        let issues = cfg.validate(
            Network::Devnet,
            &std::env::temp_dir().join("svc-validator-fixtures"),
        );
        assert!(issues.iter().any(|i| i.code == "devnet.seed_local"), "{issues:?}");
    }

    #[test]
    fn devnet_rejects_public_network_identity() {
        let text = valid_devnet_doc().replace("svc-local-devnet-1", "svc-testnet-1");
        let cfg = ProfileConfig::from_doc(&parse(&text).unwrap()).unwrap();
        let issues = cfg.validate(
            Network::Devnet,
            &std::env::temp_dir().join("svc-validator-fixtures"),
        );
        assert!(issues.iter().any(|i| i.code == "network.cross_token"), "{issues:?}");
        assert!(issues.iter().any(|i| i.code == "devnet.chain_id_local"), "{issues:?}");
    }

    #[test]
    fn devnet_rejects_ports_outside_range() {
        let text = valid_devnet_doc().replace("tcp://127.0.0.1:27657", "tcp://127.0.0.1:26657");
        let cfg = ProfileConfig::from_doc(&parse(&text).unwrap()).unwrap();
        let issues = cfg.validate(
            Network::Devnet,
            &std::env::temp_dir().join("svc-validator-fixtures"),
        );
        assert!(issues.iter().any(|i| i.code == "port.range"), "{issues:?}");
    }

    #[test]
    fn accepts_literal_and_escaped_windows_paths() {
        let text = "a = 'C:\\ProgramData\\SVC'\nb = \"C:\\\\ProgramData\\\\SVC\"\n";
        let doc = parse(text).unwrap();
        assert_eq!(doc.get("a"), Some(&Value::Str(r"C:\ProgramData\SVC".into())));
        assert_eq!(doc.get("b"), Some(&Value::Str(r"C:\ProgramData\SVC".into())));
    }

    #[test]
    fn parser_rejects_duplicates_and_garbage() {
        assert!(parse("a = 1\na = 2\n").is_err());
        assert!(parse("a = \n").is_err());
        assert!(parse("a = \"unterminated\n").is_err());
    }

    #[test]
    fn port_helpers() {
        assert_eq!(parse_port("tcp://127.0.0.1:26657"), Some(26657));
        assert_eq!(parse_port("0.0.0.0:26656"), Some(26656));
        assert_eq!(listen_host("tcp://127.0.0.1:26657"), Some("127.0.0.1"));
        assert_eq!(parse_port("nonsense"), None);
    }
}
