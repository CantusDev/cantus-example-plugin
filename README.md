# Cantus Example Plugins

Official polyglot plugin examples for **Cantus**.

## Structure

### `ipc_stdio/` — Out-of-Process JSON-RPC Stdio Source Plugins
Communicates with Cantus over newline-delimited JSON on `stdin`/`stdout` (`handshake`, `load_item`, `open_stream`).

- [`ipc_stdio/typescript`](ipc_stdio/typescript) — TypeScript (Bun)
- [`ipc_stdio/python`](ipc_stdio/python) — Python 3
- [`ipc_stdio/go`](ipc_stdio/go) — Go
- [`ipc_stdio/rust`](ipc_stdio/rust) — Rust

### `dsp_cdylib/` — In-Process C ABI Audio Filter Plugins
Exports `cantus_dsp_plugin_v1` returning a `CantusDspVTable` (`abi_version = 1`).

- [`dsp_cdylib/rust`](dsp_cdylib/rust) — Rust (`cdylib`)
- [`dsp_cdylib/go`](dsp_cdylib/go) — Go (`cgo -buildmode=c-shared`)
- `dsp_cdylib/cpp` — *(coming soon)*

## Other Languages

Languages not listed above are **still supported**:
- **`ipc_stdio`**: any language that can read/write newline-delimited JSON over `stdin`/`stdout` (e.g., Java, Kotlin, C#, Ruby, PHP, Lua, Deno, Node.js).
- **`dsp_cdylib`**: any language that can compile a C ABI shared library (`.so` / `.dylib` / `.dll`) exporting `cantus_dsp_plugin_v1` (e.g., C, C++, Zig, Nim).

## Quick Lint & Build

- **TypeScript**: `bunx @biomejs/biome check ipc_stdio/typescript/index.ts`
- **TypeScript (Standalone Binary)**: `cd ipc_stdio/typescript && bun build --compile index.ts --outfile example-ts` *(no Bun runtime needed on server)*
- **Python**: `uv run --with ruff ruff check ipc_stdio/python/main.py`
- **Python (Standalone Binary)**: `cd ipc_stdio/python && uv run --with pyinstaller pyinstaller --onefile --name example-python main.py` *(outputs `dist/example-python`, no Python runtime needed on server)*
- **Go (`ipc_stdio`)**: `cd ipc_stdio/go && go vet ./... && go build -o example-go .`
- **Go (`dsp_cdylib`)**: `cd dsp_cdylib/go && go vet ./... && go build -buildmode=c-shared -o libexample_dsp_go.so .`
- **Rust (`ipc_stdio` / `dsp_cdylib`)**: `cargo clippy --all-targets && cargo build --release`
