//! Shared SVC product identity for the validator CLI.
//!
//! Artwork lives once in `assets/brand`; this module carries the wordmark text
//! and the exact tagline used by the terminal banner.

pub const NAME: &str = "SVC";
pub const TAGLINE: &str = "INDEPENDENT. PERMISSIONLESS. VERIFIABLE.";

pub fn banner() -> String {
    format!("{NAME}\n{TAGLINE}\n")
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn tagline_is_exact() {
        assert_eq!(TAGLINE, "INDEPENDENT. PERMISSIONLESS. VERIFIABLE.");
    }
}
