//! End-to-end tests that exercise the built binary's CLI contract.

use std::path::PathBuf;
use std::process::{Command, Output};

fn bin() -> &'static str {
    env!("CARGO_BIN_EXE_svc-validator")
}

fn run(args: &[&str]) -> Output {
    Command::new(bin())
        .args(args)
        .output()
        .expect("failed to run svc-validator")
}

fn stdout(o: &Output) -> String {
    String::from_utf8_lossy(&o.stdout).to_string()
}

fn stderr(o: &Output) -> String {
    String::from_utf8_lossy(&o.stderr).to_string()
}

fn temp_root(name: &str) -> PathBuf {
    let dir = std::env::temp_dir().join(format!(
        "svc-validator-cli-{name}-{}-{}",
        std::process::id(),
        std::time::SystemTime::now()
            .duration_since(std::time::UNIX_EPOCH)
            .unwrap()
            .as_nanos()
    ));
    std::fs::create_dir_all(&dir).unwrap();
    dir
}

#[test]
fn install_devnet_writes_local_only_template() {
    let root = temp_root("install-devnet");
    let out = run(&["install", "--profile", "devnet", "--root", root.to_str().unwrap()]);
    assert!(out.status.success(), "stderr: {}", stderr(&out));
    let cfg = std::fs::read_to_string(root.join("devnet/config/validator.toml")).unwrap();
    assert!(cfg.contains("network = \"devnet\""));
    assert!(cfg.contains("svc-local-devnet-1"));
    assert!(cfg.contains("REQUIRED_PATH_TO_DEVNET_GENESIS_JSON"));
    let validate = run(&["validate", "--profile", "devnet", "--root", root.to_str().unwrap()]);
    assert_eq!(validate.status.code(), Some(3));
}

#[test]
fn devnet_unknown_network_message_lists_devnet() {
    let out = run(&["status", "--profile", "nope"]);
    assert_eq!(out.status.code(), Some(2));
    assert!(stderr(&out).contains("devnet"));
}

#[test]
fn version_reports_product_and_target() {
    let out = run(&["version"]);
    assert!(out.status.success());
    let text = stdout(&out);
    assert!(text.contains("svc-validator 0.1.0"));
    assert!(text.contains("target   :"));
    assert!(text.contains("toolchain:"));
}

#[test]
fn help_lists_workflow_commands() {
    let out = run(&["help"]);
    assert!(out.status.success());
    let text = stdout(&out);
    for cmd in ["install", "validate", "start", "stop", "status", "logs", "backup"] {
        assert!(text.contains(cmd), "help missing {cmd}");
    }
    assert!(text.contains("MAINNET IS FAIL-CLOSED"));
}

#[test]
fn help_shows_brand_tagline() {
    let out = run(&["help"]);
    assert!(out.status.success());
    assert!(stdout(&out).contains("INDEPENDENT. PERMISSIONLESS. VERIFIABLE."));
}

#[test]
fn missing_profile_is_usage_error() {
    let out = run(&["status"]);
    assert_eq!(out.status.code(), Some(2));
    assert!(stderr(&out).contains("--profile"));
}

#[test]
fn unknown_command_is_usage_error() {
    let out = run(&["frobnicate", "--profile", "testnet"]);
    assert_eq!(out.status.code(), Some(2));
    assert!(stderr(&out).contains("unknown command"));
}

#[test]
fn install_creates_layout_and_template() {
    let root = temp_root("install");
    let out = run(&["install", "--profile", "testnet", "--root", root.to_str().unwrap()]);
    assert!(out.status.success(), "stderr: {}", stderr(&out));
    let profile = root.join("testnet");
    assert!(profile.join("config/validator.toml").is_file());
    assert!(profile.join("data").is_dir());
    assert!(profile.join("logs").is_dir());
    assert!(profile.join("backups").is_dir());
    assert!(profile.join("install-manifest.txt").is_file());
    let cfg = std::fs::read_to_string(profile.join("config/validator.toml")).unwrap();
    assert!(cfg.contains("network = \"testnet\""));
    assert!(cfg.contains("REQUIRED_TESTNET_CHAIN_ID"));
    // install substitutes the concrete home dir, TOML-escaped.
    assert!(!cfg.contains("REQUIRED_NODE_HOME_DIR_UNDER_PROFILE_ROOT"));
    let expected_home = profile.join("data").to_string_lossy().replace('\\', "\\\\");
    assert!(cfg.contains(&expected_home), "config missing escaped home {expected_home}");
}

#[test]
fn validate_rejects_unfilled_template() {
    let root = temp_root("validate");
    run(&["install", "--profile", "testnet", "--root", root.to_str().unwrap()]);
    let out = run(&["validate", "--profile", "testnet", "--root", root.to_str().unwrap()]);
    assert_eq!(out.status.code(), Some(3));
    let err = stderr(&out);
    assert!(err.contains("chain.chain_id"), "stderr: {err}");
}

#[test]
fn validate_json_shape() {
    let root = temp_root("validate-json");
    run(&["install", "--profile", "testnet", "--root", root.to_str().unwrap()]);
    let out = run(&[
        "validate", "--profile", "testnet", "--root", root.to_str().unwrap(), "--json",
    ]);
    let text = stdout(&out);
    assert!(text.trim_start().starts_with("{\"issues\":["), "stdout: {text}");
    assert!(text.contains("\"level\":\"error\""));
}

#[test]
fn status_reports_stopped_on_fresh_install() {
    let root = temp_root("status");
    run(&["install", "--profile", "testnet", "--root", root.to_str().unwrap()]);
    let out = run(&["status", "--profile", "testnet", "--root", root.to_str().unwrap()]);
    assert!(out.status.success());
    assert!(stdout(&out).contains("state    : stopped"));
}

#[test]
fn mainnet_is_fail_closed() {
    let root = temp_root("mainnet");
    run(&["install", "--profile", "mainnet", "--root", root.to_str().unwrap()]);
    let out = run(&["validate", "--profile", "mainnet", "--root", root.to_str().unwrap()]);
    assert_eq!(out.status.code(), Some(3));
    let err = stderr(&out);
    assert!(err.contains("mainnet.fail_closed"), "stderr: {err}");
    assert!(err.contains("mainnet.ack"), "stderr: {err}");
}

#[test]
fn backup_writes_manifest_and_excludes_secrets() {
    let root = temp_root("backup");
    run(&["install", "--profile", "testnet", "--root", root.to_str().unwrap()]);
    let profile = root.join("testnet");
    std::fs::write(profile.join("data/priv_validator_key.json"), b"secret").unwrap();
    std::fs::write(profile.join("data/state.json"), b"ok").unwrap();

    let dest = root.join("backup-out");
    let out = run(&[
        "backup", "--profile", "testnet", "--root", root.to_str().unwrap(),
        "--out", dest.to_str().unwrap(),
    ]);
    assert!(out.status.success(), "stderr: {}", stderr(&out));
    assert!(dest.join("MANIFEST.sha256").is_file());
    assert!(dest.join("backup-meta.txt").is_file());
    assert!(dest.join("config/validator.toml").is_file());
    assert!(dest.join("data/state.json").is_file());
    assert!(!dest.join("data/priv_validator_key.json").exists());
    let manifest = std::fs::read_to_string(dest.join("MANIFEST.sha256")).unwrap();
    assert!(manifest.contains("data/state.json"));
}

#[test]
fn doctor_fails_on_unfilled_config() {
    let root = temp_root("doctor");
    run(&["install", "--profile", "testnet", "--root", root.to_str().unwrap()]);
    let out = run(&["doctor", "--profile", "testnet", "--root", root.to_str().unwrap()]);
    assert_eq!(out.status.code(), Some(3));
}

#[test]
fn config_show_prints_effective_values() {
    let root = temp_root("show");
    run(&["install", "--profile", "testnet", "--root", root.to_str().unwrap()]);
    let out = run(&["show", "--profile", "testnet", "--root", root.to_str().unwrap()]);
    assert!(out.status.success());
    let text = stdout(&out);
    assert!(text.contains("network        = testnet"));
    assert!(text.contains("profile_root"));
}

