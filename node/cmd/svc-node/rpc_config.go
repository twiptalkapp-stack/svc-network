package main

import (
	"net"
	"strings"
)

// tomlLookup returns the raw value of section.key in a TOML document. It is
// deliberately small: the doctor reads a generated CometBFT config and needs
// the value of a handful of keys, not a general TOML implementation.
//
// The previous checks searched the whole file for a literal string such as
// "unsafe = true". A config written as "unsafe=true", or a CORS list of
// `["*", "https://example"]`, slipped past them. Parsing by section and key
// removes that failure mode: formatting differences cannot hide a setting.
func tomlLookup(doc, section, key string) (string, bool) {
	lines := strings.Split(doc, "\n")
	current := ""
	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(stripTomlComment(lines[i]))
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			current = strings.TrimSpace(line[1 : len(line)-1])
			continue
		}
		if current != section {
			continue
		}
		eq := strings.Index(line, "=")
		if eq < 0 {
			continue
		}
		if strings.TrimSpace(line[:eq]) != key {
			continue
		}
		value := strings.TrimSpace(line[eq+1:])
		for strings.Count(value, "[") > strings.Count(value, "]") && i+1 < len(lines) {
			i++
			value += " " + strings.TrimSpace(stripTomlComment(lines[i]))
		}
		return value, true
	}
	return "", false
}

// stripTomlComment removes a trailing comment without cutting a # inside a
// quoted string, which would corrupt a value such as a URL with a fragment.
func stripTomlComment(line string) string {
	inDouble, inSingle := false, false
	for i, r := range line {
		switch r {
		case '"':
			if !inSingle {
				inDouble = !inDouble
			}
		case '\'':
			if !inDouble {
				inSingle = !inSingle
			}
		case '#':
			if !inDouble && !inSingle {
				return line[:i]
			}
		}
	}
	return line
}

// tomlBool reports whether section.key is present and true, accepting quoted
// and unquoted forms and ignoring case.
func tomlBool(doc, section, key string, def bool) bool {
	v, ok := tomlLookup(doc, section, key)
	if !ok {
		return def
	}
	v = strings.Trim(strings.TrimSpace(v), `"'`)
	return strings.EqualFold(v, "true")
}

// corsAllowsAnyOrigin reports whether a CometBFT cors_allowed_origins value
// permits every origin. Both "*" and "" mean "allow any" in CometBFT; "[]"
// means none.
func corsAllowsAnyOrigin(value string) bool {
	inner := strings.Trim(strings.TrimSpace(value), "[]")
	for _, item := range strings.Split(inner, ",") {
		switch strings.TrimSpace(item) {
		case `"*"`, `'*'`, `*`, `""`, `''`:
			return true
		}
	}
	return false
}

// rpcLaddrIsLoopback reports whether an RPC listen address stays on the local
// machine. A unix socket is local by construction. An unparsable address is
// treated as not loopback so the operator is warned rather than reassured.
func rpcLaddrIsLoopback(laddr string) bool {
	laddr = strings.Trim(strings.TrimSpace(laddr), `"'`)
	scheme, rest, found := strings.Cut(laddr, "://")
	if !found {
		return false
	}
	if scheme == "unix" {
		return true
	}
	if scheme != "tcp" && scheme != "tcp4" && scheme != "tcp6" {
		return false
	}
	host := rest
	if strings.HasPrefix(rest, "[") {
		end := strings.Index(rest, "]")
		if end < 0 {
			return false
		}
		host = rest[1:end]
	} else if idx := strings.LastIndex(rest, ":"); idx >= 0 {
		host = rest[:idx]
	}
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// rpcConfigChecks assesses the [rpc] section of a node config. It is separate
// from cmdDoctor so the decisions can be tested directly against config text.
func rpcConfigChecks(cfg string) []doctorCheck {
	checks := make([]doctorCheck, 0, 4)
	add := func(name, status, detail string) {
		checks = append(checks, doctorCheck{Name: name, Status: status, Detail: detail})
	}

	if tomlBool(cfg, "rpc", "unsafe", false) {
		add("rpc_unsafe", "error", "RPC unsafe mode is enabled")
	} else {
		add("rpc_unsafe", "ok", "RPC unsafe mode is off")
	}

	if origins, ok := tomlLookup(cfg, "rpc", "cors_allowed_origins"); ok && corsAllowsAnyOrigin(origins) {
		add("rpc_cors", "error", "RPC CORS allows any origin")
	} else {
		add("rpc_cors", "ok", "RPC CORS is empty")
	}

	if laddr, ok := tomlLookup(cfg, "rpc", "laddr"); ok && !rpcLaddrIsLoopback(laddr) {
		add("rpc_bind", "warn", "RPC listens beyond loopback; CometBFT RPC has no authentication or rate limiting, so restrict it with a firewall or bind 127.0.0.1")
	} else {
		add("rpc_bind", "ok", "RPC is bound to loopback")
	}

	if !tomlBool(cfg, "p2p", "addr_book_strict", true) && tomlBool(cfg, "p2p", "allow_duplicate_ip", false) {
		add("devnet_p2p", "warn", "addr_book_strict=false and allow_duplicate_ip=true are devnet-only; do not use on a public network")
	}
	return checks
}
