//! Implementation of the install/start/stop/status/log/backup workflow.

use std::fs::{self, File};
use std::io;
use std::path::{Path, PathBuf};
use std::process::{Command, Stdio};

use crate::config::{self, Network, ProfileConfig};
use crate::pe;
use crate::util;

pub struct Failure {
    pub exit: i32,
    pub message: String,
}

impl Failure {
    pub fn new(exit: i32, message: impl Into<String>) -> Self {
        Self {
            exit,
            message: message.into(),
        }
    }

    pub fn usage(message: impl Into<String>) -> Self {
        Self::new(2, message)
    }

    pub fn validation(message: impl Into<String>) -> Self {
        Self::new(3, message)
    }

    pub fn runtime(message: impl Into<String>) -> Self {
        Self::new(1, message)
    }
}

pub type CmdResult = Result<(), Failure>;

pub struct Layout {
    pub root: PathBuf,
    pub network: Network,
}

impl Layout {
    pub fn new(root: PathBuf, network: Network) -> Self {
        Self { root, network }
    }

    pub fn profile_root(&self) -> PathBuf {
        self.root.join(self.network.as_str())
    }

    pub fn config_dir(&self) -> PathBuf {
        self.profile_root().join("config")
    }

    pub fn default_config(&self) -> PathBuf {
        self.config_dir().join("validator.toml")
    }

    pub fn data_dir(&self) -> PathBuf {
        self.profile_root().join("data")
    }

    pub fn logs_dir(&self) -> PathBuf {
        self.profile_root().join("logs")
    }

    pub fn run_dir(&self) -> PathBuf {
        self.profile_root().join("run")
    }

    pub fn backups_dir(&self) -> PathBuf {
        self.profile_root().join("backups")
    }

    pub fn pid_file(&self) -> PathBuf {
        self.run_dir().join("validator.pid")
    }

    pub fn install_manifest(&self) -> PathBuf {
        self.profile_root().join("install-manifest.txt")
    }

    pub fn ensure(&self) -> io::Result<()> {
        for dir in [
            self.config_dir(),
            self.data_dir(),
            self.logs_dir(),
            self.run_dir(),
            self.backups_dir(),
        ] {
            util::ensure_dir(&dir)?;
        }
        Ok(())
    }
}

pub fn template_for(network: Network) -> &'static str {
    match network {
        Network::Testnet => include_str!("../config/testnet.toml"),
        Network::Mainnet => include_str!("../config/mainnet.toml"),
        Network::Devnet => include_str!("../config/devnet.toml"),
    }
}

fn print_issues(issues: &[config::Issue]) {
    for issue in issues {
        let tag = match issue.level {
            config::Level::Error => "ERROR",
            config::Level::Warning => "WARN ",
        };
        eprintln!("  [{tag}] {:<24} {}", issue.code, issue.message);
    }
}

fn load_checked(
    config_path: &Path,
    network: Network,
    profile_root: &Path,
) -> Result<ProfileConfig, Failure> {
    let cfg = ProfileConfig::load(config_path).map_err(|issues| {
        eprintln!("Configuration rejected ({}):", config_path.display());
        print_issues(&issues);
        Failure::validation("configuration failed to load")
    })?;
    let issues = cfg.validate(network, profile_root);
    let has_error = issues.iter().any(|i| i.is_error());
    if !issues.is_empty() {
        eprintln!("Validation report for {} profile:", network.as_str());
        print_issues(&issues);
    }
    if has_error {
        return Err(Failure::validation(format!(
            "{} profile configuration is not valid",
            network.as_str()
        )));
    }
    Ok(cfg)
}

pub fn cmd_install(layout: &Layout, config_path: &Path, force: bool) -> CmdResult {
    layout
        .ensure()
        .map_err(|e| Failure::runtime(format!("cannot create profile directories: {e}")))?;

    let created_config = if config_path.exists() && !force {
        false
    } else {
        let home = layout.data_dir().to_string_lossy().replace('\\', "\\\\");
        let rendered = template_for(layout.network)
            .replace("REQUIRED_NODE_HOME_DIR_UNDER_PROFILE_ROOT", &home);
        fs::write(config_path, rendered)
            .map_err(|e| Failure::runtime(format!("cannot write config: {e}")))?;
        true
    };

    let manifest = format!(
        "product=svc-validator\nversion={}\ntarget={}\ngit_sha={}\nnetwork={}\ninstalled_utc={}\nroot={}\nconfig={}\n",
        crate::VERSION,
        crate::TARGET,
        crate::GIT_SHA,
        layout.network.as_str(),
        util::now_utc(),
        layout.profile_root().display(),
        config_path.display()
    );
    fs::write(layout.install_manifest(), manifest)
        .map_err(|e| Failure::runtime(format!("cannot write install manifest: {e}")))?;

    println!("Installed SVC validator profile `{}`.", layout.network.as_str());
    println!("  profile root : {}", layout.profile_root().display());
    println!("  config       : {}{}", config_path.display(), if created_config { " (template written)" } else { " (kept existing)" });
    println!("  data dir     : {}", layout.data_dir().display());
    println!("  logs dir     : {}", layout.logs_dir().display());
    println!();
    if layout.network == Network::Devnet {
        println!("Next: fill every REQUIRED field in the config, then run");
        println!("`svc-validator validate --profile devnet`. Devnet is local-only.");
    } else {
        println!("Next: fill every REQUIRED field in the config from verified official");
        println!("documentation, then run `svc-validator validate --profile {}`.", layout.network.as_str());
    }
    Ok(())
}

pub fn cmd_validate(
    layout: &Layout,
    config_path: &Path,
    json: bool,
) -> CmdResult {
    let cfg = ProfileConfig::load(config_path).map_err(|issues| {
        if json {
            println!("{}", issues_json(&issues));
        } else {
            eprintln!("Configuration rejected ({}):", config_path.display());
            print_issues(&issues);
        }
        Failure::validation("configuration failed to load")
    })?;
    let issues = cfg.validate(layout.network, &layout.profile_root());
    let has_error = issues.iter().any(|i| i.is_error());
    if json {
        println!("{}", issues_json(&issues));
    } else if issues.is_empty() {
        println!("OK: {} profile configuration is valid.", layout.network.as_str());
    } else {
        eprintln!("Validation report for {} profile:", layout.network.as_str());
        print_issues(&issues);
    }
    if has_error {
        Err(Failure::validation("configuration is not valid"))
    } else {
        Ok(())
    }
}

fn issues_json(issues: &[config::Issue]) -> String {
    let items: Vec<String> = issues
        .iter()
        .map(|i| {
            format!(
                "{{\"level\":\"{}\",\"code\":\"{}\",\"message\":\"{}\"}}",
                match i.level {
                    config::Level::Error => "error",
                    config::Level::Warning => "warning",
                },
                i.code,
                i.message.replace('\\', "\\\\").replace('"', "\\\"")
            )
        })
        .collect();
    format!("{{\"issues\":[{}]}}", items.join(","))
}

pub fn cmd_show(layout: &Layout, config_path: &Path) -> CmdResult {
    let cfg = ProfileConfig::load(config_path).map_err(|issues| {
        eprintln!("Configuration rejected ({}):", config_path.display());
        print_issues(&issues);
        Failure::validation("configuration failed to load")
    })?;
    println!("schema_version = {}", cfg.schema_version);
    println!("network        = {}", cfg.network);
    println!("chain_id       = {}", cfg.chain.chain_id);
    println!("network_id     = {}", cfg.chain.network_id);
    println!("genesis_file   = {}", cfg.chain.genesis_file);
    println!("genesis_sha256 = {}", cfg.chain.genesis_sha256);
    println!("node.binary    = {}", cfg.node.binary);
    println!("node.sha256    = {}", pin_label(&cfg.node.binary_sha256));
    println!("node.home_dir  = {}", cfg.node.home_dir);
    println!("node.moniker   = {}", cfg.node.moniker);
    println!("node.timeout   = {}s", cfg.node.startup_timeout_secs);
    println!("rpc.listen     = {}", cfg.rpc_listen);
    println!("p2p.listen     = {}", cfg.p2p_listen);
    println!("p2p.seeds      = {}", cfg.seeds);
    println!("allow_mainnet  = {}", cfg.allow_mainnet);
    println!("mainnet_ack    = {}", cfg.mainnet_acknowledged);
    println!("command        = {:?}", cfg.resolved_command());
    println!("profile_root   = {}", layout.profile_root().display());
    Ok(())
}

#[derive(Debug, Clone)]
struct PidInfo {
    pid: u32,
    network: String,
    chain_id: String,
    started: String,
    log: String,
}

impl PidInfo {
    fn render(&self) -> String {
        format!(
            "pid={}\nnetwork={}\nchain_id={}\nstarted={}\nlog={}\n",
            self.pid, self.network, self.chain_id, self.started, self.log
        )
    }

    fn parse(text: &str) -> Option<PidInfo> {
        let mut pid = None;
        let mut network = String::new();
        let mut chain_id = String::new();
        let mut started = String::new();
        let mut log = String::new();
        for line in text.lines() {
            let (k, v) = line.split_once('=')?;
            match k {
                "pid" => pid = v.trim().parse::<u32>().ok(),
                "network" => network = v.to_string(),
                "chain_id" => chain_id = v.to_string(),
                "started" => started = v.to_string(),
                "log" => log = v.to_string(),
                _ => {}
            }
        }
        pid.map(|pid| PidInfo { pid, network, chain_id, started, log })
    }
}

fn pin_label(pin: &str) -> &str {
    let pin = pin.trim();
    if pin.is_empty() {
        "unpinned"
    } else {
        pin
    }
}

fn read_pid(path: &Path) -> Option<PidInfo> {
    fs::read_to_string(path).ok().and_then(|t| PidInfo::parse(&t))
}

pub fn is_alive(pid: u32) -> bool {
    #[cfg(windows)]
    {
        let output = Command::new("tasklist")
            .args(["/FI", &format!("PID eq {pid}"), "/NH", "/FO", "CSV"])
            .output();
        match output {
            Ok(o) => {
                let text = String::from_utf8_lossy(&o.stdout);
                text.contains(&format!("\"{pid}\""))
            }
            Err(_) => false,
        }
    }
    #[cfg(not(windows))]
    {
        Command::new("kill")
            .arg("-0")
            .arg(pid.to_string())
            .status()
            .map(|s| s.success())
            .unwrap_or(false)
    }
}

pub fn cmd_start(
    layout: &Layout,
    config_path: &Path,
    dry_run: bool,
    foreground: bool,
) -> CmdResult {
    let cfg = load_checked(config_path, layout.network, &layout.profile_root())?;

    if layout.network == Network::Mainnet {
        let ack = std::env::var("SVC_MAINNET_ACK").unwrap_or_default();
        if ack != "I_ACKNOWLEDGE_MAINNET_RISK" {
            return Err(Failure::validation(
                "mainnet start is locked: set SVC_MAINNET_ACK=I_ACKNOWLEDGE_MAINNET_RISK only after official mainnet parameters and security requirements are verified",
            ));
        }
    }

    layout
        .ensure()
        .map_err(|e| Failure::runtime(format!("cannot create profile directories: {e}")))?;

    if let Some(info) = read_pid(&layout.pid_file()) {
        if is_alive(info.pid) {
            return Err(Failure::runtime(format!(
                "already running (pid {}) for network `{}`",
                info.pid, info.network
            )));
        }
        let _ = fs::remove_file(layout.pid_file());
    }

    let argv = cfg.resolved_command();
    if argv.is_empty() {
        return Err(Failure::validation("resolved launch command is empty"));
    }

    let log_path = layout
        .logs_dir()
        .join(format!("node-{}.log", util::stamp()));

    if dry_run {
        println!("dry-run: would launch {} profile", layout.network.as_str());
        println!("  executable : {}", argv[0]);
        println!("  binary pin : {}", pin_label(&cfg.node.binary_sha256));
        println!("  argv       : {:?}", argv);
        println!("  home       : {}", cfg.node.home_dir);
        println!("  chain_id   : {}", cfg.chain.chain_id);
        println!("  genesis    : {}", cfg.chain.genesis_sha256);
        println!("  timeout    : {}s", cfg.node.startup_timeout_secs);
        println!("  log        : {}", log_path.display());
        println!(
            "  env        : SVC_NETWORK={} SVC_CHAIN_ID={} SVC_GENESIS_SHA256={} SVC_HOME={}",
            layout.network.as_str(),
            cfg.chain.chain_id,
            cfg.chain.genesis_sha256,
            cfg.node.home_dir
        );
        return Ok(());
    }

    let stdout = File::create(&log_path)
        .map_err(|e| Failure::runtime(format!("cannot create log file: {e}")))?;
    let stderr = stdout
        .try_clone()
        .map_err(|e| Failure::runtime(format!("cannot clone log handle: {e}")))?;

    let mut command = Command::new(&argv[0]);
    command
        .args(&argv[1..])
        .stdin(Stdio::null())
        .stdout(Stdio::from(stdout))
        .stderr(Stdio::from(stderr))
        .env("SVC_NETWORK", layout.network.as_str())
        .env("SVC_CHAIN_ID", &cfg.chain.chain_id)
        .env("SVC_GENESIS_SHA256", &cfg.chain.genesis_sha256)
        .env("SVC_HOME", &cfg.node.home_dir);

    #[cfg(windows)]
    {
        use std::os::windows::process::CommandExt;
        const DETACHED_PROCESS: u32 = 0x0000_0008;
        const CREATE_NEW_PROCESS_GROUP: u32 = 0x0000_0200;
        command.creation_flags(DETACHED_PROCESS | CREATE_NEW_PROCESS_GROUP);
    }

    let mut child = command
        .spawn()
        .map_err(|e| Failure::runtime(format!("failed to launch node binary: {e}")))?;
    let pid = child.id();

    let info = PidInfo {
        pid,
        network: layout.network.as_str().to_string(),
        chain_id: cfg.chain.chain_id.clone(),
        started: util::now_utc(),
        log: log_path.to_string_lossy().to_string(),
    };
    fs::write(layout.pid_file(), info.render())
        .map_err(|e| Failure::runtime(format!("cannot write pid file: {e}")))?;

    println!(
        "Started {} validator node (pid {pid}).",
        layout.network.as_str()
    );
    println!("  log: {}", log_path.display());

    if foreground {
        let status = child.wait();
        let _ = fs::remove_file(layout.pid_file());
        match status {
            Ok(s) => println!("node exited with {s}"),
            Err(e) => return Err(Failure::runtime(format!("wait failed: {e}"))),
        }
    }
    Ok(())
}

pub fn cmd_stop(layout: &Layout) -> CmdResult {
    let info = match read_pid(&layout.pid_file()) {
        Some(i) => i,
        None => {
            println!("{} validator is not running (no pid file).", layout.network.as_str());
            return Ok(());
        }
    };
    if !is_alive(info.pid) {
        let _ = fs::remove_file(layout.pid_file());
        println!(
            "{} validator is not running (stale pid {} removed).",
            layout.network.as_str(),
            info.pid
        );
        return Ok(());
    }
    if info.network != layout.network.as_str() {
        return Err(Failure::runtime(format!(
            "pid file belongs to network `{}`, refusing to stop it from the `{}` profile",
            info.network,
            layout.network.as_str()
        )));
    }

    #[cfg(windows)]
    {
        let status = Command::new("taskkill")
            .args(["/PID", &info.pid.to_string(), "/T", "/F"])
            .status()
            .map_err(|e| Failure::runtime(format!("taskkill failed: {e}")))?;
        if !status.success() {
            return Err(Failure::runtime(format!(
                "taskkill exited with {status} for pid {}",
                info.pid
            )));
        }
    }
    #[cfg(not(windows))]
    {
        let _ = Command::new("kill")
            .args(["-TERM", &info.pid.to_string()])
            .status();
        for _ in 0..20 {
            if !is_alive(info.pid) {
                break;
            }
            std::thread::sleep(std::time::Duration::from_millis(200));
        }
        if is_alive(info.pid) {
            let _ = Command::new("kill")
                .args(["-KILL", &info.pid.to_string()])
                .status();
        }
    }

    let _ = fs::remove_file(layout.pid_file());
    println!("Stopped {} validator (pid {}).", layout.network.as_str(), info.pid);
    Ok(())
}

pub fn cmd_status(layout: &Layout, json: bool) -> CmdResult {
    let info = read_pid(&layout.pid_file());
    let (state, pid, chain_id, started, log) = match &info {
        Some(i) if is_alive(i.pid) => (
            "running",
            Some(i.pid),
            i.chain_id.clone(),
            i.started.clone(),
            i.log.clone(),
        ),
        Some(i) => {
            let _ = fs::remove_file(layout.pid_file());
            ("stopped", None, i.chain_id.clone(), String::new(), String::new())
        }
        None => ("stopped", None, String::new(), String::new(), String::new()),
    };
    if json {
        println!(
            "{{\"network\":\"{}\",\"state\":\"{}\",\"pid\":{},\"chain_id\":\"{}\",\"started\":\"{}\",\"log\":\"{}\"}}",
            layout.network.as_str(),
            state,
            pid.map(|p| p.to_string()).unwrap_or_else(|| "null".into()),
            chain_id,
            started,
            log.replace('\\', "\\\\")
        );
    } else {
        println!("network  : {}", layout.network.as_str());
        println!("state    : {state}");
        if let Some(p) = pid {
            println!("pid      : {p}");
            println!("chain_id : {chain_id}");
            println!("started  : {started}");
            println!("log      : {log}");
        }
        println!("root     : {}", layout.profile_root().display());
    }
    Ok(())
}

pub fn cmd_logs(layout: &Layout, tail: usize) -> CmdResult {
    let dir = layout.logs_dir();
    let mut logs: Vec<PathBuf> = match fs::read_dir(&dir) {
        Ok(rd) => rd
            .filter_map(|e| e.ok())
            .map(|e| e.path())
            .filter(|p| p.extension().map(|x| x == "log").unwrap_or(false))
            .collect(),
        Err(_) => Vec::new(),
    };
    logs.sort_by_key(|p| fs::metadata(p).and_then(|m| m.modified()).ok());
    let latest = match logs.pop() {
        Some(p) => p,
        None => {
            println!("no logs found in {}", dir.display());
            return Ok(());
        }
    };
    let text = fs::read_to_string(&latest)
        .map_err(|e| Failure::runtime(format!("cannot read {}: {e}", latest.display())))?;
    let lines: Vec<&str> = text.lines().collect();
    let start = lines.len().saturating_sub(tail);
    println!("== {} (last {} lines) ==", latest.display(), lines.len() - start);
    for line in &lines[start..] {
        println!("{line}");
    }
    Ok(())
}

pub fn cmd_backup(
    layout: &Layout,
    out: Option<PathBuf>,
    include_secrets: bool,
    force: bool,
) -> CmdResult {
    let profile_root = layout.profile_root();
    if !profile_root.exists() {
        return Err(Failure::runtime(format!(
            "profile root {} does not exist; run install first",
            profile_root.display()
        )));
    }
    let dest = out.unwrap_or_else(|| {
        layout
            .backups_dir()
            .join(format!("{}-{}", layout.network.as_str(), util::stamp()))
    });
    if dest.exists() && !force {
        return Err(Failure::runtime(format!(
            "backup destination {} already exists (use --force)",
            dest.display()
        )));
    }
    util::ensure_dir(&dest)
        .map_err(|e| Failure::runtime(format!("cannot create backup dir: {e}")))?;

    if include_secrets {
        eprintln!("WARNING: including validator keys in backup; store the backup offline and encrypted.");
    }
    let skip = |p: &Path| !include_secrets && util::is_secret_filename(p);
    let files = util::copy_tree(
        &profile_root,
        &dest,
        &["backups", "run", "logs"],
        &skip,
    )
    .map_err(|e| Failure::runtime(format!("backup copy failed: {e}")))?;

    util::write_manifest(&dest, &files, &dest.join("MANIFEST.sha256"))
        .map_err(|e| Failure::runtime(format!("cannot write backup manifest: {e}")))?;

    let meta = format!(
        "network={}\ncreated_utc={}\nsource={}\nfiles={}\nsecrets_included={}\n",
        layout.network.as_str(),
        util::now_utc(),
        profile_root.display(),
        files.len(),
        include_secrets
    );
    fs::write(dest.join("backup-meta.txt"), meta)
        .map_err(|e| Failure::runtime(format!("cannot write backup metadata: {e}")))?;

    println!("Backup created: {}", dest.display());
    println!("  files    : {}", files.len());
    println!("  manifest : {}", dest.join("MANIFEST.sha256").display());
    if !include_secrets {
        println!("  secrets  : excluded (use --include-secrets to include validator keys)");
    }
    Ok(())
}

pub fn cmd_doctor(layout: &Layout, config_path: &Path) -> CmdResult {
    println!("SVC validator doctor");
    println!("  os            : {}", std::env::consts::OS);
    println!("  arch          : {}", std::env::consts::ARCH);
    println!("  version       : {}", crate::VERSION);
    println!("  target        : {}", crate::TARGET);
    println!("  network       : {}", layout.network.as_str());
    println!("  profile root  : {}", layout.profile_root().display());
    println!("  config        : {}", config_path.display());

    let mut errors = 0usize;

    match fs::metadata(&layout.profile_root()) {
        Ok(m) if m.is_dir() => println!("  root exists   : yes"),
        _ => {
            println!("  root exists   : no (run install)");
            errors += 1;
        }
    }

    if config_path.is_file() {
        match ProfileConfig::load(config_path) {
            Ok(cfg) => {
                let issues = cfg.validate(layout.network, &layout.profile_root());
                let errs: Vec<_> = issues.iter().filter(|i| i.is_error()).collect();
                errors += errs.len();
                println!("  config issues : {} error(s), {} warning(s)", errs.len(), issues.len() - errs.len());
                print_issues(&issues);
                if !cfg.node.binary.trim().is_empty() {
                    match pe::inspect(Path::new(&cfg.node.binary)) {
                        Ok(info) if info.is_x64() => println!(
                            "  node binary   : x86-64 {}",
                            info.subsystem_name()
                        ),
                        Ok(info) => println!(
                            "  node binary   : NOT x86-64 ({}, is_pe={})",
                            info.machine_name(),
                            info.is_pe
                        ),
                        Err(e) => println!("  node binary   : unreadable ({e})"),
                    }
                    println!("  binary pin    : {}", pin_label(&cfg.node.binary_sha256));
                }
            }
            Err(issues) => {
                errors += 1;
                print_issues(&issues);
            }
        }
    } else {
        println!("  config        : missing (run install)");
        errors += 1;
    }

    if layout.network == Network::Mainnet {
        let ack = std::env::var("SVC_MAINNET_ACK").unwrap_or_default();
        println!(
            "  mainnet gate  : {}",
            if ack == "I_ACKNOWLEDGE_MAINNET_RISK" { "unlocked by env" } else { "LOCKED (fail-closed)" }
        );
    }

    if errors > 0 {
        Err(Failure::validation(format!("doctor found {errors} error(s)")))
    } else {
        println!("doctor: OK");
        Ok(())
    }
}
