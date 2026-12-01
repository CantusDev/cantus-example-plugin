# Cantus `ipc_stdio` Plugin Template — TypeScript (Bun)

Minimal `ipc_stdio` plugin starter for Cantus using TypeScript & Bun.

## Run (Dev)

```bash
bun run index.ts
```

## Build Standalone Binary (Production)

```bash
bun build --compile index.ts --outfile example-ts
```

Then update `plugin.toml` to `command = ["./example-ts"]`.

## Lint

```bash
bunx @biomejs/biome check index.ts
```
