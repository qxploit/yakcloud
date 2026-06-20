//! YakCloud secrets service.
//!
//! Rust because this is security-critical: secret leasing/rotation, provider-credential
//! custody, and auth-token signing must be memory-safe with no GC and a minimal attack
//! surface (docs/DECISIONS.md §1, ADR on Rust-for-security-critical). Interim backend is
//! SOPS+age; this service fronts it behind the Secrets port.
//!
//! Tagged scope:secrets / type:app / lang:rust.

fn main() {
    println!("yakcloud secrets service — scaffold (no implementation yet)");
}
