# Cantus `dsp_cdylib` Plugin Template — Go (`cgo`)

Minimal in-process C ABI (`CantusDspVTable`, `abi_version = 1`) DSP plugin starter in Go.

## Build

```bash
go build -buildmode=c-shared -o libexample_dsp_go.so .
```

## Lint

```bash
go vet ./...
```
