//! Minimal PE/COFF inspection so the supervisor can refuse to launch a
//! non-Windows or non-x64 node binary, and so packaged artifacts can be
//! verified as genuine Windows x64 executables.

use std::fs::File;
use std::io::{self, Read};
use std::path::Path;

pub const MACHINE_AMD64: u16 = 0x8664;
pub const MACHINE_ARM64: u16 = 0xaa64;
pub const MACHINE_I386: u16 = 0x014c;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct PeInfo {
    pub is_pe: bool,
    pub machine: u16,
    pub subsystem: u16,
}

impl PeInfo {
    pub fn is_x64(&self) -> bool {
        self.is_pe && self.machine == MACHINE_AMD64
    }

    pub fn machine_name(&self) -> &'static str {
        match self.machine {
            MACHINE_AMD64 => "x86-64",
            MACHINE_ARM64 => "ARM64",
            MACHINE_I386 => "i386",
            _ => "unknown",
        }
    }

    pub fn subsystem_name(&self) -> &'static str {
        match self.subsystem {
            2 => "windows-gui",
            3 => "windows-console",
            _ => "other",
        }
    }
}

/// Parse the PE header from the first bytes of a file. Returns `Ok` with
/// `is_pe = false` for non-PE inputs rather than failing, so callers can
/// produce a helpful message.
pub fn inspect(path: &Path) -> io::Result<PeInfo> {
    let mut file = File::open(path)?;
    let mut header = [0u8; 4096];
    let n = file.read(&mut header)?;
    Ok(parse(&header[..n]))
}

pub fn parse(bytes: &[u8]) -> PeInfo {
    let not_pe = PeInfo {
        is_pe: false,
        machine: 0,
        subsystem: 0,
    };
    if bytes.len() < 0x40 || &bytes[0..2] != b"MZ" {
        return not_pe;
    }
    let e_lfanew = u32::from_le_bytes([bytes[0x3c], bytes[0x3d], bytes[0x3e], bytes[0x3f]]) as usize;
    if e_lfanew + 24 > bytes.len() {
        return not_pe;
    }
    if &bytes[e_lfanew..e_lfanew + 4] != b"PE\0\0" {
        return not_pe;
    }
    let machine = u16::from_le_bytes([bytes[e_lfanew + 4], bytes[e_lfanew + 5]]);
    // COFF header is 20 bytes; Subsystem lives at offset 68 of the optional header.
    let subsystem_off = e_lfanew + 24 + 68;
    let subsystem = if subsystem_off + 2 <= bytes.len() {
        u16::from_le_bytes([bytes[subsystem_off], bytes[subsystem_off + 1]])
    } else {
        0
    };
    PeInfo {
        is_pe: true,
        machine,
        subsystem,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn fake_pe(machine: u16, subsystem: u16) -> Vec<u8> {
        let mut b = vec![0u8; 0x200];
        b[0] = b'M';
        b[1] = b'Z';
        let e_lfanew: u32 = 0x80;
        b[0x3c..0x40].copy_from_slice(&e_lfanew.to_le_bytes());
        let off = e_lfanew as usize;
        b[off..off + 4].copy_from_slice(b"PE\0\0");
        b[off + 4..off + 6].copy_from_slice(&machine.to_le_bytes());
        b[off + 24 + 68..off + 24 + 70].copy_from_slice(&subsystem.to_le_bytes());
        b
    }

    #[test]
    fn detects_x64_console() {
        let info = parse(&fake_pe(MACHINE_AMD64, 3));
        assert!(info.is_pe);
        assert!(info.is_x64());
        assert_eq!(info.machine_name(), "x86-64");
        assert_eq!(info.subsystem_name(), "windows-console");
    }

    #[test]
    fn rejects_arm64_and_text() {
        assert!(!parse(&fake_pe(MACHINE_ARM64, 3)).is_x64());
        assert!(!parse(b"#!/bin/sh\necho hi\n").is_pe);
        assert!(!parse(b"MZ").is_pe);
    }
}
