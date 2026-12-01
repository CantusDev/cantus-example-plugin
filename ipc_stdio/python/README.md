# Cantus `ipc_stdio` Plugin Template — Python

Minimal `ipc_stdio` plugin starter for Cantus using Python 3.

## Run (Dev)

```bash
python3 main.py
```

## Build Standalone Binary (Production)

```bash
uv run --with pyinstaller pyinstaller --onefile --name example-python main.py
```

Then copy `dist/example-python` and update `plugin.toml` to `command = ["./example-python"]` (no Python runtime needed on the server).

## Lint

```bash
uv run --with ruff ruff check main.py
```
