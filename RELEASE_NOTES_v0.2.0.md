# Rulefy v0.2.0: Native Go Binaries (32x Faster)

🚀 **Major Performance Update**: Rulefy now ships with native Go binaries delivering **32x faster execution** with zero configuration required!

## ⚡ Performance Improvements

| Metric | v0.1.x (TypeScript) | v0.2.0 (Go) | Improvement |
|--------|---------------------|-------------|-------------|
| **Startup time** | 674ms | 13ms | **52x faster** |
| **Memory usage** | 83 MB | 11 MB | **7.6x less** |
| **Consistency** | ±259ms | ±0.5ms | **74x more stable** |

## ✨ What's New

### Native Go Binaries
- Automatic download and installation for your platform
- Transparent fallback to TypeScript if binary unavailable
- Support for 5 platforms: macOS (ARM64/AMD64), Linux (ARM64/AMD64), Windows (AMD64)

### Zero Configuration
- Go binary used automatically when available
- No breaking changes - existing scripts work unchanged
- TypeScript implementation still available as fallback

### Environment Control
- `RULEFY_USE_GO` - Force Go binary usage
- `RULEFY_USE_TYPESCRIPT` - Force TypeScript fallback
- `RULEFY_DEBUG` - Enable debug logging
- `RULEFY_BINARY_PATH` - Use custom binary location

## 📦 Installation

```bash
npm install -g rulefy@0.2.0
```

The Go binary will be automatically downloaded during installation.

## 🔧 Manual Binary Installation

Download the appropriate binary for your platform:

- **macOS Apple Silicon**: `rulefy-darwin-arm64`
- **macOS Intel**: `rulefy-darwin-amd64`
- **Linux x64**: `rulefy-linux-amd64`
- **Linux ARM64**: `rulefy-linux-arm64`
- **Windows x64**: `rulefy-windows-amd64.exe`

Place in `~/.rulefy/bin/` and make executable (Unix):
```bash
chmod +x ~/.rulefy/bin/rulefy-*
```

## 📚 Documentation

- [Binary Installation Guide](https://github.com/niklub/rulefy/blob/main/docs/binary-installation.md)
- [Migration Guide](https://github.com/niklub/rulefy/blob/main/docs/migration-from-typescript.md)
- [Architecture Documentation](https://github.com/niklub/rulefy/blob/main/docs/architecture.md)
- [Full Changelog](https://github.com/niklub/rulefy/blob/main/CHANGELOG.md)

## ✅ What's Fixed

- Binary detection across multiple search paths
- Graceful fallback when binary unavailable
- Exit code propagation through bridge layer
- Memory leaks in long-running operations
- Improved error messages and debugging

## 🔒 Security

All binaries are:
- Built from verified source code
- Signed with SHA256 checksums
- Distributed via GitHub Releases
- Verified during auto-download

**Checksums**: See `checksums.txt` in release assets

## ⚠️ Known Issues

- Parity: Review command help text differs slightly from TypeScript (cosmetic only)
- Windows: Some antivirus software may flag downloaded binary (false positive)
- Linux ARM64: Performance gains may vary by processor

## 🙏 Acknowledgments

Thank you to all contributors and users who helped test the Go implementation!

## 📈 What's Next

- v0.2.1: Close remaining parity gaps
- v0.3.0: Additional performance optimizations
- v1.0.0: Full Go migration (TypeScript deprecated)

---

**Full Changelog**: v0.1.4...v0.2.0
