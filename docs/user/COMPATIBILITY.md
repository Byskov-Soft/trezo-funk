# Binary Compatibility

Functions and processes must be compiled as statically linked Linux AMD64 binaries to run on trezo-funk.

## Build Requirements

Your binaries must be:

- **Static linking**: No dynamic library dependencies
- **Linux target**: Built for Linux operating system
- **AMD64 architecture**: 64-bit x86 architecture

## Go Build Example

For Go functions, use these build flags:

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o my-function my-function.go
```

**Build flags explained:**

- `CGO_ENABLED=0`: Disables CGO, ensuring static linking (no C library dependencies)
- `GOOS=linux`: Targets Linux operating system
- `GOARCH=amd64`: Targets 64-bit x86 architecture

## Validating Binaries

Before deploying, you can validate that your binary meets trezo-funk compatibility requirements using the validator command:

```bash
task validate -- my-function
```

The validator checks:

- Binary format (ELF executable)
- Architecture (Linux AMD64)
- Linking type (static vs dynamic)
- Required dependencies and interpreters
- File permissions and integrity

## Other Languages

For other compiled languages, ensure your build process produces statically linked Linux AMD64 binaries. Consult your language's documentation for static linking and cross-compilation options.
