//! SVC Network validator node supervisor (Windows x64).
//!
//! This binary provides the operational control plane for an SVC validator:
//! profile installation, strict configuration validation, network isolation,
//! start/stop/status/logs and local backups. It supervises the official SVC
//! validator node executable; it contains no consensus logic and ships no
//! network parameters.

mod brand;
mod config;
mod ops;
mod pe;
mod sha256;
mod util;

use std::path::PathBuf;
use std::process::ExitCode;

use config::Network;
use ops::{CmdResult, Failure, Layout};

pub const VERSION: &str = env!("CARGO_PKG_VERSION");
pub const TARGET: &str = env!("SVC_TARGET");
pub const GIT_SHA: &str = env!("SVC_GIT_SHA");

const USAGE: &str = r#"SVC Network validator node supervisor

Usage:
  svc-validator <command> --profile <testnet|mainnet|devnet> [options]

Commands:
  install     Create the profile directory tree and write a config template.
  validate    Parse and strictly validate the profile configuration.
  show        Print the effective configuration (no secrets are stored).
  start       Validate, then launch the official node binary (use --dry-run first).
  stop        Stop the node recorded in the profile pid file.
  status      Show running/stopped state for the profile.
  logs        Print the most recent node log (--tail N, default 50).
  backup      Copy config/data into a timestamped backup with SHA-256 manifest.
  doctor      Diagnose environment, config, binary architecture and gates.
  version     Print version and build identity.
  help        Show this help.

Options:
  --profile <net>     Required: testnet, mainnet or devnet.
  --root <dir>        Installation root (default: %ProgramData%\SVC\svc-validator).
  --config <file>     Config file (default: <root>\<net>\config\validator.toml).
  --json              Machine-readable output for validate/status.
  --dry-run           Validate and print the launch command without starting.
  --foreground        Keep the supervisor attached to the node process.
  --tail <n>          Number of log lines to print.
  --out <dir>         Backup destination.
  --include-secrets   Include validator key files in a backup (off by default).
  --force             Overwrite an existing config or backup destination.

Network safety:
  * The config `network` must equal the selected profile.
  * Listener ports must fall in the profile's isolation range
    (testnet 26000-26999, mainnet 36000-36999, devnet 27000-27999).
  * DEVNET IS LOCAL-ONLY: chain/network IDs must start with `svc-local-`,
    RPC must bind loopback, and seeds must be loopback or private.
  * The node home must live inside the profile root.
  * The genesis file SHA-256 must match the pinned value.
  * MAINNET IS FAIL-CLOSED: it additionally requires
    security.allow_mainnet=true, security.mainnet_acknowledged=true and
    SVC_MAINNET_ACK=I_ACKNOWLEDGE_MAINNET_RISK. Do not enable until official
    mainnet parameters and security requirements are verified.

No network parameters, genesis files, seeds or keys are shipped. Supply verified
official values from the SVC project documentation.
"#;

struct Args {
    command: String,
    profile: Option<Network>,
    root: Option<PathBuf>,
    config: Option<PathBuf>,
    json: bool,
    dry_run: bool,
    foreground: bool,
    include_secrets: bool,
    force: bool,
    tail: usize,
    out: Option<PathBuf>,
}

fn default_root() -> PathBuf {
    #[cfg(windows)]
    {
        let base = std::env::var_os("ProgramData")
            .map(PathBuf::from)
            .unwrap_or_else(|| PathBuf::from(r"C:\ProgramData"));
        base.join("SVC").join("svc-validator")
    }
    #[cfg(not(windows))]
    {
        let base = std::env::var_os("HOME")
            .map(PathBuf::from)
            .unwrap_or_else(|| PathBuf::from("."));
        base.join(".svc").join("svc-validator")
    }
}

fn parse_args() -> Result<Args, Failure> {
    let mut raw = std::env::args().skip(1);
    let command = raw.next().unwrap_or_else(|| "help".to_string());
    let mut args = Args {
        command,
        profile: None,
        root: None,
        config: None,
        json: false,
        dry_run: false,
        foreground: false,
        include_secrets: false,
        force: false,
        tail: 50,
        out: None,
    };

    while let Some(arg) = raw.next() {
        match arg.as_str() {
            "--profile" => {
                let value = raw.next().ok_or_else(|| Failure::usage("--profile needs a value"))?;
                args.profile = Some(Network::parse(&value).ok_or_else(|| {
                    Failure::usage(format!(
                        "unknown network `{value}` (use testnet, mainnet or devnet)"
                    ))
                })?);
            }
            "--root" => {
                args.root = Some(PathBuf::from(
                    raw.next().ok_or_else(|| Failure::usage("--root needs a value"))?,
                ));
            }
            "--config" => {
                args.config = Some(PathBuf::from(
                    raw.next().ok_or_else(|| Failure::usage("--config needs a value"))?,
                ));
            }
            "--json" => args.json = true,
            "--dry-run" => args.dry_run = true,
            "--foreground" => args.foreground = true,
            "--include-secrets" => args.include_secrets = true,
            "--force" => args.force = true,
            "--tail" => {
                let value = raw.next().ok_or_else(|| Failure::usage("--tail needs a value"))?;
                args.tail = value
                    .parse()
                    .map_err(|_| Failure::usage("--tail must be a positive integer"))?;
            }
            "--out" => {
                args.out = Some(PathBuf::from(
                    raw.next().ok_or_else(|| Failure::usage("--out needs a value"))?,
                ));
            }
            "-h" | "--help" => {
                args.command = "help".into();
            }
            "-V" | "--version" => {
                args.command = "version".into();
            }
            other => {
                return Err(Failure::usage(format!("unexpected argument `{other}`")));
            }
        }
    }
    Ok(args)
}

fn print_version() {
    let toolchain = if TARGET.contains("msvc") {
        "msvc"
    } else {
        TARGET
    };
    println!("svc-validator {VERSION}");
    println!("product  : SVC Network validator node supervisor");
    println!("target   : {TARGET}");
    println!("toolchain: {toolchain}");
    println!("git      : {GIT_SHA}");
}

fn require_profile(args: &Args) -> Result<Network, Failure> {
    args.profile.ok_or_else(|| {
        Failure::usage("--profile <testnet|mainnet> is required for this command")
    })
}

fn run() -> CmdResult {
    let args = parse_args()?;
    match args.command.as_str() {
        "help" => {
            println!("{}", brand::banner());
            print!("{USAGE}");
            Ok(())
        }
        "version" => {
            print_version();
            Ok(())
        }
        command => {
            let network = require_profile(&args)?;
            let root = args.root.clone().unwrap_or_else(default_root);
            let layout = Layout::new(root, network);
            let config_path = args
                .config
                .clone()
                .unwrap_or_else(|| layout.default_config());

            match command {
                "install" => ops::cmd_install(&layout, &config_path, args.force),
                "validate" => ops::cmd_validate(&layout, &config_path, args.json),
                "show" => ops::cmd_show(&layout, &config_path),
                "start" => ops::cmd_start(&layout, &config_path, args.dry_run, args.foreground),
                "stop" => ops::cmd_stop(&layout),
                "status" => ops::cmd_status(&layout, args.json),
                "logs" => ops::cmd_logs(&layout, args.tail),
                "backup" => ops::cmd_backup(
                    &layout,
                    args.out.clone(),
                    args.include_secrets,
                    args.force,
                ),
                "doctor" => ops::cmd_doctor(&layout, &config_path),
                other => Err(Failure::usage(format!(
                    "unknown command `{other}`; run `svc-validator help`"
                ))),
            }
        }
    }
}

fn main() -> ExitCode {
    match run() {
        Ok(()) => ExitCode::from(0),
        Err(failure) => {
            eprintln!("error: {}", failure.message);
            ExitCode::from(failure.exit as u8)
        }
    }
}
