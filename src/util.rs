//! Small dependency-free helpers: UTC timestamps, recursive copy, hashing
//! manifests and output formatting.

use std::fs;
use std::io;
use std::path::{Path, PathBuf};
use std::time::{SystemTime, UNIX_EPOCH};

use crate::sha256;

pub fn now_secs() -> u64 {
    SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .map(|d| d.as_secs())
        .unwrap_or(0)
}

/// Convert Unix seconds to `YYYY-MM-DDTHH:MM:SSZ`.
pub fn format_utc(secs: u64) -> String {
    let days = (secs / 86_400) as i64;
    let rem = secs % 86_400;
    let (hour, min, sec) = (rem / 3600, (rem % 3600) / 60, rem % 60);

    // Howard Hinnant's civil-from-days algorithm.
    let z = days + 719_468;
    let era = if z >= 0 { z } else { z - 146_096 } / 146_097;
    let doe = z - era * 146_097;
    let yoe = (doe - doe / 1460 + doe / 36_524 - doe / 146_096) / 365;
    let mut year = yoe + era * 400;
    let doy = doe - (365 * yoe + yoe / 4 - yoe / 100);
    let mp = (5 * doy + 2) / 153;
    let day = doy - (153 * mp + 2) / 5 + 1;
    let month = if mp < 10 { mp + 3 } else { mp - 9 };
    if month <= 2 {
        year += 1;
    }

    format!("{year:04}-{month:02}-{day:02}T{hour:02}:{min:02}:{sec:02}Z")
}

pub fn now_utc() -> String {
    format_utc(now_secs())
}

/// Filename-safe UTC stamp, e.g. `20260101T120000Z`.
pub fn stamp() -> String {
    let s = format_utc(now_secs());
    s.replace('-', "").replace(':', "")
}

pub fn ensure_dir(path: &Path) -> io::Result<()> {
    fs::create_dir_all(path)
}

/// Recursively copy `src` into `dst`, skipping any directory whose name is in
/// `skip_dirs` and any file for which `skip_file` returns true.
pub fn copy_tree<F>(
    src: &Path,
    dst: &Path,
    skip_dirs: &[&str],
    skip_file: &F,
) -> io::Result<Vec<PathBuf>>
where
    F: Fn(&Path) -> bool,
{
    let mut copied = Vec::new();
    if !src.exists() {
        return Ok(copied);
    }
    ensure_dir(dst)?;
    copy_tree_inner(src, src, dst, skip_dirs, skip_file, &mut copied)?;
    Ok(copied)
}

fn copy_tree_inner<F>(
    root: &Path,
    current: &Path,
    dst_root: &Path,
    skip_dirs: &[&str],
    skip_file: &F,
    copied: &mut Vec<PathBuf>,
) -> io::Result<()>
where
    F: Fn(&Path) -> bool,
{
    for entry in fs::read_dir(current)? {
        let entry = entry?;
        let path = entry.path();
        let file_type = entry.file_type()?;
        if file_type.is_dir() {
            if skip_dirs.iter().any(|d| path.file_name().map(|n| n == *d).unwrap_or(false)) {
                continue;
            }
            copy_tree_inner(root, &path, dst_root, skip_dirs, skip_file, copied)?;
        } else if file_type.is_file() {
            if skip_file(&path) {
                continue;
            }
            let rel = path.strip_prefix(root).unwrap_or(&path);
            let target = dst_root.join(rel);
            if let Some(parent) = target.parent() {
                ensure_dir(parent)?;
            }
            fs::copy(&path, &target)?;
            copied.push(rel.to_path_buf());
        }
    }
    Ok(())
}

/// Write a `sha256  relative/path` manifest for files under `root`.
pub fn write_manifest(root: &Path, files: &[PathBuf], manifest_path: &Path) -> io::Result<()> {
    let mut lines = String::new();
    for rel in files {
        let abs = root.join(rel);
        let hash = sha256::hash_file(&abs)?;
        let rel_str = rel.to_string_lossy().replace('\\', "/");
        lines.push_str(&format!("{hash}  {rel_str}\n"));
    }
    fs::write(manifest_path, lines)
}

pub fn is_secret_filename(path: &Path) -> bool {
    let name = match path.file_name() {
        Some(n) => n.to_string_lossy().to_ascii_lowercase(),
        None => return false,
    };
    matches!(
        name.as_str(),
        "priv_validator_key.json"
            | "node_key.json"
            | "priv_validator_state.json"
            | "keyring"
            | ".env"
    ) || name.ends_with(".pem")
        || name.ends_with(".key")
        || name.ends_with(".p12")
        || name.ends_with(".pfx")
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn utc_formatting() {
        assert_eq!(format_utc(0), "1970-01-01T00:00:00Z");
        assert_eq!(format_utc(1_700_000_000), "2023-11-14T22:13:20Z");
        assert_eq!(format_utc(951_782_400), "2000-02-29T00:00:00Z");
    }

    #[test]
    fn secret_detection() {
        assert!(is_secret_filename(Path::new("priv_validator_key.json")));
        assert!(is_secret_filename(Path::new("x.PEM")));
        assert!(!is_secret_filename(Path::new("config.toml")));
    }
}
