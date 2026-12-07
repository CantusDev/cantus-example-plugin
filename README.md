<div align="center">

# Cantus Example Plugins

**build cantus plugins your own way.**

</div>

---

## Examples

### `ipc_stdio/` — Out-of-Process JSON-RPC Plugins

Communicates with Cantus over newline-delimited JSON on `stdin`/`stdout` (`handshake`, `load_item`, `open_stream`). Any language that can read/write `stdin`/`stdout` is supported.

| Language | Path |
| --- | --- |
| TypeScript (Bun) | [`ipc_stdio/typescript`](ipc_stdio/typescript) |
| Python 3 | [`ipc_stdio/python`](ipc_stdio/python) |
| Go | [`ipc_stdio/go`](ipc_stdio/go) |
| Rust | [`ipc_stdio/rust`](ipc_stdio/rust) |

### `dsp_cdylib/` — In-Process C ABI Audio Filters

Exports `cantus_dsp_plugin_v1` returning a `CantusDspVTable` (`abi_version = 1`). Any language that can compile a C ABI shared library (`.so` / `.dylib` / `.dll`) is supported.

| Language | Path |
| --- | --- |
| Rust (`cdylib`) | [`dsp_cdylib/rust`](dsp_cdylib/rust) |
| Go (`cgo -buildmode=c-shared`) | [`dsp_cdylib/go`](dsp_cdylib/go) |

## Lint & Build

```bash
# TypeScript (lint & standalone binary)
bunx @biomejs/biome check ipc_stdio/typescript/index.ts
cd ipc_stdio/typescript && bun build --compile index.ts --outfile example-ts

# Python (lint & standalone binary)
uv run --with ruff ruff check ipc_stdio/python/main.py
cd ipc_stdio/python && uv run --with pyinstaller pyinstaller --onefile --name example-python main.py

# Go (ipc_stdio & dsp_cdylib)
cd ipc_stdio/go && go vet ./... && go build -o example-go .
cd dsp_cdylib/go && go vet ./... && go build -buildmode=c-shared -o libexample_dsp_go.so .

# Rust (ipc_stdio & dsp_cdylib)
cargo clippy --all-targets && cargo build --release
```
