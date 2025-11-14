# Release Checklist

This document provides a comprehensive checklist for releasing new versions of Rulefy, ensuring quality, completeness, and proper distribution.

## Table of Contents

1. [Pre-Release Verification](#pre-release-verification)
2. [Version Preparation](#version-preparation)
3. [Testing & Quality Assurance](#testing--quality-assurance)
4. [Documentation Updates](#documentation-updates)
5. [Binary Build & Distribution](#binary-build--distribution)
6. [npm Package Publishing](#npm-package-publishing)
7. [GitHub Release](#github-release)
8. [Post-Release Activities](#post-release-activities)
9. [Rollback Procedures](#rollback-procedures)

---

## Pre-Release Verification

### Code Quality

- [ ] All CI/CD tests passing on main branch
- [ ] No open critical or high-priority bugs
- [ ] Code review completed for all new changes
- [ ] Linting passes with zero warnings (`npm run lint`)
- [ ] Type checking passes (`npm run type-check`)
- [ ] Security audit clean (`npm audit --production`)

### Performance Verification

- [ ] Performance benchmarks run and documented
- [ ] Go binary performance validated (32x improvement maintained)
- [ ] Memory usage within expected bounds (<15MB for Go)
- [ ] No performance regressions vs previous release

### Bridge System Health

- [ ] Binary detection working on all platforms
- [ ] Compatibility checking functional
- [ ] Fallback mechanism tested
- [ ] Cache management working correctly
- [ ] Error recovery tested

---

## Version Preparation

### Version Number

Determine version number following [Semantic Versioning](https://semver.org/):

- [ ] **MAJOR** (x.0.0): Breaking changes
- [ ] **MINOR** (0.x.0): New features, backward compatible
- [ ] **PATCH** (0.0.x): Bug fixes, backward compatible

**Version for this release**: `_______`

### Update Version References

- [ ] Update `package.json` version
  ```bash
  npm version [major|minor|patch] --no-git-tag-version
  ```

- [ ] Update Go binary version constants
  - [ ] `cmd/rulefy/version.go` (if applicable)
  - [ ] `src/bridge/config.ts` - minimum/maximum compatible versions

- [ ] Verify version consistency across:
  - [ ] `package.json`
  - [ ] `package-lock.json`
  - [ ] `README.md` badges (if any)
  - [ ] Documentation references

---

## Testing & Quality Assurance

### Unit Tests

- [ ] Run full test suite: `npm test`
- [ ] All tests passing (target: 100%)
- [ ] No flaky tests
- [ ] Coverage maintained or improved (target: >80%)

### Integration Tests

- [ ] TypeScript implementation tests passing
- [ ] Go binary integration tests passing
- [ ] Bridge system tests passing
- [ ] End-to-end workflow tests passing

### Platform Testing

Test on all supported platforms:

#### macOS ARM64 (M1/M2/M3)
- [ ] Binary installation
- [ ] Command execution
- [ ] Performance validation
- [ ] Gatekeeper handling

#### macOS AMD64 (Intel)
- [ ] Binary installation
- [ ] Command execution
- [ ] Performance validation

#### Linux ARM64
- [ ] Binary installation
- [ ] Command execution
- [ ] Permissions handling

#### Linux AMD64
- [ ] Binary installation
- [ ] Command execution
- [ ] Permissions handling

#### Windows AMD64
- [ ] Binary installation
- [ ] Command execution
- [ ] Windows Defender handling
- [ ] Path handling (backslashes)

### Compatibility Testing

- [ ] Node.js 18.x
- [ ] Node.js 20.x
- [ ] Node.js 22.x (latest LTS)

### Real-World Testing

- [ ] Test with small repository (<1K LOC)
- [ ] Test with medium repository (10K-100K LOC)
- [ ] Test with large repository (>100K LOC)
- [ ] Test with multiple programming languages
- [ ] Test categorize command with 10+ chunks
- [ ] Test install command with Cursor

---

## Documentation Updates

### Changelog

- [ ] Update `CHANGELOG.md` with all changes
  - [ ] Added features
  - [ ] Changed behaviors
  - [ ] Fixed bugs
  - [ ] Security updates
  - [ ] Deprecated features
  - [ ] Breaking changes
  - [ ] Migration notes

### README

- [ ] Update version badges (if applicable)
- [ ] Update performance numbers if changed
- [ ] Update installation instructions
- [ ] Add any new features to feature list
- [ ] Update usage examples if needed

### Migration Guide

- [ ] Document breaking changes (if any)
- [ ] Provide migration steps
- [ ] Update compatibility matrix
- [ ] Add troubleshooting for new issues

### API Documentation

- [ ] Update API reference if interfaces changed
- [ ] Document new configuration options
- [ ] Update command documentation

### Binary Installation Guide

- [ ] Verify download links work
- [ ] Update platform support table
- [ ] Update troubleshooting section

### Other Documentation

- [ ] Architecture documentation current
- [ ] Development guide updated
- [ ] Contributing guide current

---

## Binary Build & Distribution

### Build Go Binaries

Run the build script for all platforms:

```bash
# Build all platform binaries
make build-all

# Or individually:
make build-darwin-arm64
make build-darwin-amd64
make build-linux-arm64
make build-linux-amd64
make build-windows-amd64
```

### Verify Binaries

For each binary:

- [ ] **macOS ARM64** (`rulefy-darwin-arm64`)
  - [ ] File exists
  - [ ] Executable permissions set
  - [ ] Version check: `./rulefy-darwin-arm64 --version`
  - [ ] Help command works
  - [ ] Size reasonable (~10-15MB)

- [ ] **macOS AMD64** (`rulefy-darwin-amd64`)
  - [ ] File exists
  - [ ] Executable permissions set
  - [ ] Version check works
  - [ ] Help command works
  - [ ] Size reasonable (~10-15MB)

- [ ] **Linux ARM64** (`rulefy-linux-arm64`)
  - [ ] File exists
  - [ ] Executable permissions set
  - [ ] Version check works
  - [ ] Help command works
  - [ ] Size reasonable (~10-15MB)

- [ ] **Linux AMD64** (`rulefy-linux-amd64`)
  - [ ] File exists
  - [ ] Executable permissions set
  - [ ] Version check works
  - [ ] Help command works
  - [ ] Size reasonable (~10-15MB)

- [ ] **Windows AMD64** (`rulefy-windows-amd64.exe`)
  - [ ] File exists
  - [ ] Version check works
  - [ ] Help command works
  - [ ] Size reasonable (~10-15MB)

### Binary Signing (Optional but Recommended)

- [ ] Sign macOS binaries with Developer ID
- [ ] Notarize macOS binaries with Apple
- [ ] Sign Windows binary with code signing certificate
- [ ] Verify signatures

### Checksum Generation

Generate SHA256 checksums for all binaries:

```bash
sha256sum rulefy-darwin-arm64 > checksums.txt
sha256sum rulefy-darwin-amd64 >> checksums.txt
sha256sum rulefy-linux-arm64 >> checksums.txt
sha256sum rulefy-linux-amd64 >> checksums.txt
sha256sum rulefy-windows-amd64.exe >> checksums.txt
```

- [ ] Checksums generated
- [ ] Checksums verified
- [ ] Checksums documented

---

## npm Package Publishing

### Pre-Publish Checks

- [ ] Update `package.json` version (already done in Version Preparation)
- [ ] Verify `package.json` `files` field includes all necessary files
- [ ] Check `.npmignore` excludes development files
- [ ] Build distribution: `npm run build`
- [ ] Verify built artifacts in `dist/` or `lib/`

### Test Package Locally

```bash
# Pack and test locally
npm pack
tar -tzf rulefy-*.tgz  # Verify contents

# Install locally
npm install -g ./rulefy-*.tgz

# Test installation
rulefy --version
rulefy --help
```

- [ ] Package created successfully
- [ ] Package contents correct
- [ ] Local installation works
- [ ] Commands execute properly

### Publish to npm

#### Dry Run

```bash
npm publish --dry-run
```

- [ ] Dry run successful
- [ ] Package size reasonable (<1MB excluding binaries)
- [ ] No unexpected files included

#### Publish

```bash
# Login to npm (if needed)
npm login

# Publish
npm publish

# For beta/rc releases:
# npm publish --tag beta
```

- [ ] Package published successfully
- [ ] Version visible on npm: `https://www.npmjs.com/package/rulefy`
- [ ] Installation works: `npm install -g rulefy`

### Verify npm Distribution

- [ ] Install from npm globally: `npm install -g rulefy`
- [ ] Verify version: `rulefy --version`
- [ ] Test basic commands
- [ ] Verify binary auto-download works
- [ ] Test on clean machine (if possible)

---

## GitHub Release

### Create Git Tag

```bash
# Create annotated tag
git tag -a v0.2.0 -m "Release v0.2.0: Native Go binary integration"

# Push tag
git push origin v0.2.0
```

- [ ] Tag created
- [ ] Tag pushed to GitHub

### Create GitHub Release

Navigate to: `https://github.com/niklub/rulefy/releases/new`

#### Release Information

- [ ] **Tag version**: v0.2.0 (use the tag created above)
- [ ] **Release title**: "v0.2.0 - Native Go Binary Integration"
- [ ] **Description**: Copy from CHANGELOG.md, formatted for GitHub

#### Upload Binary Assets

Upload all binaries with checksums:

- [ ] `rulefy-darwin-arm64`
- [ ] `rulefy-darwin-amd64`
- [ ] `rulefy-linux-arm64`
- [ ] `rulefy-linux-amd64`
- [ ] `rulefy-windows-amd64.exe`
- [ ] `checksums.txt`

#### Release Options

- [ ] Mark as pre-release if beta/RC
- [ ] Do NOT mark as pre-release if stable
- [ ] Set as latest release (if stable)

#### Publish Release

- [ ] Click "Publish release"
- [ ] Verify release is visible: `https://github.com/niklub/rulefy/releases`
- [ ] Verify download links work for all binaries

---

## Post-Release Activities

### Verification

#### npm Package

- [ ] Install globally on clean machine
- [ ] Verify version matches release
- [ ] Test basic functionality
- [ ] Verify binary auto-download works

#### GitHub Release

- [ ] Download each binary
- [ ] Verify checksums match
- [ ] Test binary execution
- [ ] Verify release notes correct

### Communication

#### Announcement

Prepare release announcement for:

- [ ] GitHub Discussions
- [ ] Twitter/X (if applicable)
- [ ] Blog post (if applicable)
- [ ] Discord/Slack communities (if applicable)

**Announcement Template**:
```markdown
🚀 Rulefy v0.2.0 Released!

We're excited to announce Rulefy v0.2.0 with native Go binary integration!

✨ Highlights:
- 32x faster execution
- 7.6x less memory usage
- Automatic binary download
- Zero-configuration migration

📦 Install/Upgrade:
npm install -g rulefy

📖 Docs: https://github.com/niklub/rulefy
🔗 Release notes: https://github.com/niklub/rulefy/releases/v0.2.0

#Rulefy #CursorAI #Developer Tools
```

#### Update External Resources

- [ ] Update website (if applicable)
- [ ] Update documentation site (if applicable)
- [ ] Update examples/tutorials
- [ ] Update integration guides

### Monitoring

#### First 24 Hours

Monitor for:

- [ ] npm download counts
- [ ] GitHub issue reports
- [ ] User feedback in discussions
- [ ] Error reports (if telemetry enabled)

#### Common Issues to Watch For

- [ ] Binary download failures
- [ ] Platform-specific issues
- [ ] Permission problems
- [ ] Compatibility issues with specific Node versions
- [ ] Windows Defender false positives
- [ ] macOS Gatekeeper warnings

### Bug Triage

If issues are discovered:

- [ ] Assess severity (critical, high, medium, low)
- [ ] Create GitHub issues
- [ ] Determine if hotfix needed
- [ ] Communicate with users

---

## Rollback Procedures

### If Critical Bug Discovered

#### Option 1: Hotfix Release

1. [ ] Fix the bug
2. [ ] Increment patch version (e.g., 0.2.0 → 0.2.1)
3. [ ] Run abbreviated release process
4. [ ] Publish hotfix

#### Option 2: Deprecate Release

1. [ ] Deprecate npm version:
   ```bash
   npm deprecate rulefy@0.2.0 "Critical bug - use 0.2.1 instead"
   ```

2. [ ] Mark GitHub release as pre-release
3. [ ] Update release notes with warning
4. [ ] Publish hotfix

#### Option 3: Full Rollback (Last Resort)

1. [ ] Unpublish from npm (only within 72 hours):
   ```bash
   npm unpublish rulefy@0.2.0
   ```

2. [ ] Delete GitHub release
3. [ ] Delete git tag:
   ```bash
   git tag -d v0.2.0
   git push origin :refs/tags/v0.2.0
   ```

4. [ ] Communicate rollback to users
5. [ ] Fix issues
6. [ ] Re-release with proper version

### User Rollback Instructions

Provide users with rollback instructions:

```bash
# Rollback to previous version
npm install -g rulefy@0.1.0

# Use TypeScript fallback
export RULEFY_USE_TYPESCRIPT=true
```

---

## Release Completion Checklist

### Final Verification

- [ ] Release published on npm
- [ ] Release published on GitHub
- [ ] Binaries downloadable
- [ ] Documentation updated
- [ ] Announcement sent
- [ ] No critical issues reported in first 24 hours

### Archive

- [ ] Save release artifacts
- [ ] Save binary checksums
- [ ] Archive test results
- [ ] Document any issues encountered
- [ ] Update internal release notes

### Next Release Prep

- [ ] Create milestone for next version
- [ ] Move incomplete issues to next milestone
- [ ] Review feedback for next release planning
- [ ] Update roadmap

---

## Release Timeline Estimate

| Phase | Duration | Notes |
|-------|----------|-------|
| **Pre-Release Verification** | 2-4 hours | Testing and validation |
| **Version Preparation** | 1 hour | Version updates, changelog |
| **Testing & QA** | 4-8 hours | Multi-platform testing |
| **Documentation** | 2-3 hours | Updates and review |
| **Binary Build** | 1 hour | Build and verify all platforms |
| **npm Publishing** | 30 minutes | Test and publish |
| **GitHub Release** | 30 minutes | Create release, upload binaries |
| **Post-Release** | 2-4 hours | Monitoring, communication |
| **Total** | **13-21 hours** | Can be spread over 2-3 days |

---

## Emergency Contacts

**Release Manager**: [Name]
**Technical Lead**: [Name]
**npm Access**: [Credentials location]
**GitHub Admin**: [Name]

---

## Tools & Resources

### Required Tools

- [ ] npm account with publish access
- [ ] GitHub account with admin access
- [ ] Go toolchain (for binary builds)
- [ ] Access to all test platforms

### Helpful Commands

```bash
# Check npm package info
npm view rulefy

# Check npm downloads
npm info rulefy

# List local tags
git tag -l

# View package size
npm pack --dry-run

# View installed files
npm ls -g rulefy
```

---

## Notes Section

Use this section to document anything unusual about this release:

**Release Notes**:
-

**Issues Encountered**:
-

**Lessons Learned**:
-

**Improvements for Next Release**:
-

---

**Release Checklist Version**: 1.0
**Last Updated**: 2025-11-14
