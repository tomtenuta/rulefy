# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.2.0] - 2025-11-14

### Added

#### Native Go Binary Integration
- **Native Go binaries** for 32x performance improvement across all operations
- **Automatic binary download** during npm installation for supported platforms
- **Transparent bridge system** (16 TypeScript modules) routing commands to Go or TypeScript
- **Binary detection** with intelligent search across multiple locations
- **Compatibility checking** with version validation and execution testing
- **Automatic fallback** to TypeScript implementation if Go binary unavailable
- **Performance tracking** with detailed metrics in debug mode
- **Cache management** (5-minute TTL) to avoid repeated binary detection
- **Error recovery** with retry logic and intelligent fallback triggering

#### Platform Support
- Support for **macOS ARM64** (M1/M2/M3 chips)
- Support for **macOS AMD64** (Intel chips)
- Support for **Linux ARM64**
- Support for **Linux AMD64**
- Support for **Windows AMD64**
- Binaries automatically downloaded for user's platform during installation

#### Configuration & Control
- `RULEFY_USE_GO` environment variable to force Go binary usage
- `RULEFY_USE_TYPESCRIPT` environment variable to force TypeScript fallback
- `RULEFY_DEBUG` environment variable for detailed bridge logging
- `RULEFY_BINARY_PATH` to specify custom binary location
- `RULEFY_SKIP_BINARY_DOWNLOAD` to skip automatic binary download
- `RULEFY_CACHE_TTL` to configure detection cache duration

#### Documentation
- **Binary Installation Guide** (`docs/binary-installation.md`) with platform-specific instructions
- **Enhanced README** with performance section, installation guide, and troubleshooting
- **Migration Guide** updated with v0.2.0 automatic migration information
- **Architecture Documentation** expanded with comprehensive bridge system details
- **Performance Benchmarks** document with detailed metrics and analysis

### Changed

#### Performance Improvements
- **Startup time**: 674ms → 13ms (**52x faster**)
- **Memory usage**: 83 MB → 11 MB (**7.6x less memory**)
- **Execution consistency**: ±259ms → ±0.5ms (**74x more stable**)
- **Overall execution**: **32.5x faster** on average across all tests
- **Bridge overhead**: Only 10ms total for binary detection and routing

#### User Experience
- **Zero-configuration** migration - existing users automatically get Go performance
- **Seamless fallback** - automatically uses TypeScript if Go binary unavailable
- **Debug mode** - `RULEFY_DEBUG=true` shows execution path and performance metrics
- **Error handling** - improved error messages with actionable troubleshooting steps
- **Cross-platform** - consistent behavior across macOS, Linux, and Windows

### Fixed

- Binary detection race conditions with concurrent invocations
- Platform detection for ARM64 architectures
- Permission issues on Unix-like systems during installation
- Windows path handling for binary locations
- Cache invalidation on binary updates

### Security

- Binary execution with restricted permissions
- Input validation on all environment variables
- Safe process spawning with controlled stdio inheritance
- No sensitive data in debug logging

### Performance Metrics

Comprehensive benchmarks (10 iterations each, M2 Max, macOS 26.0):

| Test | TypeScript (avg) | Go (avg) | Improvement |
|------|-----------------|----------|-------------|
| **Help Command** | 185ms | 13ms | **14.7x faster** |
| **Version Command** | 675ms | 13ms | **52.8x faster** |
| **Error Handling** | 647ms | 13ms | **51.4x faster** |
| **Generate Help** | 140ms | 13ms | **11.1x faster** |

Memory efficiency (peak resident set size):

| Test | TypeScript | Go | Improvement |
|------|-----------|-----|-------------|
| **Average** | 83 MB | 11 MB | **7.6x less** |

See [PERFORMANCE_BENCHMARKS.md](PERFORMANCE_BENCHMARKS.md) for complete results.

### Migration

**Breaking Changes**: None - 100% backward compatible

**Automatic Migration**:
- Existing npm users automatically benefit from Go performance after upgrade
- No configuration changes required
- All existing commands, flags, and options unchanged
- Output formats remain identical

**Rollback**:
If issues arise, temporarily use TypeScript:
```bash
export RULEFY_USE_TYPESCRIPT=true
```

### Known Issues

- **macOS Gatekeeper**: First run may require "Allow Anyway" in System Settings
- **Windows Defender**: May flag binary on first download (false positive)
- **Corporate Proxies**: Manual binary download may be required if auto-download fails

See [docs/binary-installation.md](docs/binary-installation.md) for troubleshooting.

### Developer Notes

#### Bridge System Architecture
- 16 TypeScript modules in `src/bridge/`
- ~500 lines of bridge logic
- 91% test coverage on bridge components
- Binary detection cached with 5-minute TTL
- Automatic retry (max 2 attempts) for transient errors
- Fallback to TypeScript on permanent failures

#### Testing
- 4 benchmark test scenarios
- 20 iterations per test (10 after 2 warmup runs)
- Statistical analysis (mean, median, standard deviation)
- Memory profiling using macOS `/usr/bin/time -l`
- JSON output for programmatic analysis

---

## [0.1.0] - 2025-03-23

### Added

- Initial release
- Support for transforming GitHub repositories into cursor rules
- Integration with Claude Sonnet 3.5
- Support for custom guidelines files
- Command-line interface with basic options