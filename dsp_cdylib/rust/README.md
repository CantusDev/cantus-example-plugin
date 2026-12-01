# Cantus `dsp_cdylib` Plugin Template — Rust

Minimal in-process C ABI (`CantusDspVTable`, `abi_version = 1`) DSP plugin starter in Rust.

## Build

```bash
cargo build --release
```

Output: `target/release/libexample_dsp_rust.so`

## Lint

```bash
cargo clippy --all-targets
```
