# Binary Compatibility

trezo-funk supports two runtime modes selected by `META_RUNTIME`:

- `native` (default): artifact must be a compatible Linux AMD64 executable
- `node`: artifact must be a JavaScript bundle executed by Node.js

If `META_RUNTIME` is omitted, `native` is used.

## Native Runtime Compatibility (`META_RUNTIME=native`)

Functions and processes running in native mode must be compiled as statically linked Linux AMD64 binaries.

## Native Build Requirements

Native binaries must be:

- **Static linking**: No dynamic library dependencies
- **Linux target**: Built for Linux operating system
- **AMD64 architecture**: 64-bit x86 architecture

## Go Build Example (Native)

For Go functions, use these build flags:

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o my-function my-function.go
```

**Build flags explained:**

- `CGO_ENABLED=0`: Disables CGO, ensuring static linking (no C library dependencies)
- `GOOS=linux`: Targets Linux operating system
- `GOARCH=amd64`: Targets 64-bit x86 architecture

## Validating Native Binaries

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

## Node Runtime Compatibility (`META_RUNTIME=node`)

Node runtime artifacts must follow this policy:

- Deploy self-contained JavaScript bundles (single-file artifacts are recommended)
- Use pure JavaScript dependencies only
- Do not rely on native addons (`node-gyp`, platform-specific compiled modules, etc.)

### PostgreSQL guidance

PostgreSQL works with Node runtime when using pure JavaScript drivers/configuration (for example, standard JS-mode `pg` usage without native bindings).

## Other Languages

For other compiled languages in native mode, ensure your build process produces statically linked Linux AMD64 binaries. Consult your language's documentation for static linking and cross-compilation options.
