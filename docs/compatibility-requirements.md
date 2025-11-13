# Rulify Compatibility Requirements

**Generated:** 2025-11-13
**Purpose:** Define exact compatibility requirements for Go migration

---

## Executive Summary

This document specifies the **exact** compatibility requirements between the TypeScript and Go implementations of Rulify. The Go implementation must produce byte-for-byte identical output (where possible) and semantically identical output (for LLM-generated content) to ensure existing users experience zero regressions.

---

## 1. Output File Formats

### 1.1 .rules.mdc Files

**.rules.mdc** files are Markdown files with YAML frontmatter containing Cursor AI rules.

**Format Requirements:**

```markdown
---
id: <rule-id>
title: <rule-title>
group: <rule-group>
---

# <Rule Title>

<Markdown content with rules and guidance>
```

**Compatibility Requirements:**

| Requirement | TypeScript | Go Must Match |
|-------------|------------|---------------|
| File extension | `.rules.mdc` | `.rules.mdc` |
| YAML frontmatter delimiter | `---` | `---` |
| Frontmatter required fields | `id`, `title` | `id`, `title` |
| Frontmatter optional fields | `group`, `description`, `keyConcepts`, `relatedCategories`, `recommendedGlobs` | Same |
| YAML formatting | Standard YAML, no quotes for simple strings | Same |
| Line endings | LF (`\n`) | LF (`\n`) |
| File encoding | UTF-8 | UTF-8 |
| Markdown structure | Heading followed by content | Same |

**Example TypeScript Output:**
```markdown
---
id: category-architecture
title: Architecture and Design Patterns
group: core
---

# Architecture and Design Patterns

This project follows a modular architecture with clear separation of concerns...
```

**Go Must Produce:**
```markdown
---
id: category-architecture
title: Architecture and Design Patterns
group: core
---

# Architecture and Design Patterns

This project follows a modular architecture with clear separation of concerns...
```

**Note:** LLM-generated content will differ between runs but must maintain semantic equivalence.

---

### 1.2 Manifest Files (runs.json)

**Format:** JSON with 2-space indentation

**Schema:**
```typescript
interface RunManifest {
  runs: RunManifestEntry[];
}

interface RunManifestEntry {
  runId: string;                   // Pattern: run-YYYYMMDD-HHMMSS
  createdAt: string;               // ISO 8601: YYYY-MM-DDTHH:mm:ss.sssZ
  chunkCount: number;
  categoriesCount: number;
  rawSourceCount?: number;
  criticalCount?: number;
  conflictCount?: number;
  reviewStatus?: 'pending' | 'approved';
  notes?: string[];
  outputDir: string;
  aggregationEnabled: boolean;
  options: Record<string, unknown>;
  charterGenerated?: boolean;
  charterPath?: string;
  charterProvider?: string;
  charterUpdatedAt?: string;      // ISO 8601
  lastInstalledAt?: string;       // ISO 8601
  promptedRules?: PromptedRuleSummary[];
}
```

**Compatibility Requirements:**

| Requirement | TypeScript | Go Must Match |
|-------------|------------|---------------|
| Field names | Exact camelCase | Exact camelCase |
| Field types | As defined in schema | As defined in schema |
| Optional fields | May be omitted | May be omitted |
| JSON formatting | 2-space indent, no trailing commas | 2-space indent, no trailing commas |
| Timestamp format | ISO 8601 with milliseconds and Z | ISO 8601 with milliseconds and Z |
| Number format | No decimal for integers, decimal for floats | Same |
| Boolean format | `true` / `false` (lowercase) | `true` / `false` (lowercase) |
| Array empty | `[]` | `[]` |
| Object empty | `{}` | `{}` |
| Null values | `null` | `null` |

**Example TypeScript Output:**
```json
{
  "runs": [
    {
      "runId": "run-20251113-143000",
      "createdAt": "2025-11-13T14:30:00.000Z",
      "chunkCount": 15,
      "categoriesCount": 8,
      "rawSourceCount": 120,
      "criticalCount": 5,
      "conflictCount": 2,
      "reviewStatus": "pending",
      "outputDir": "run-20251113-143000",
      "aggregationEnabled": true,
      "options": {
        "provider": "claude-opus-4-1-20250805",
        "synthesisLevel": 8
      }
    }
  ]
}
```

**Go Must Produce:** Exact same JSON structure.

---

### 1.3 Category Manifest (manifest.json)

**Location:** `<run-id>/categorized/manifest.json`

**Schema:**
```typescript
interface CategoryManifest {
  generatedAt?: string;           // ISO 8601
  categories: CategoryManifestEntry[];
}

interface CategoryManifestEntry {
  id: string;
  title: string;
  description: string;
  group: string;
  keyConcepts: string[];
  relatedCategories: string[];
  recommendedGlobs: string[];
  rulePath: string;
}
```

**Compatibility Requirements:**

Same JSON formatting rules as runs.json.

**Example:**
```json
{
  "generatedAt": "2025-11-13T14:35:00.000Z",
  "categories": [
    {
      "id": "category-architecture",
      "title": "Architecture and Design Patterns",
      "description": "Guidelines for system architecture",
      "group": "core",
      "keyConcepts": ["modularity", "separation of concerns"],
      "relatedCategories": ["category-testing"],
      "recommendedGlobs": ["src/**/*.ts"],
      "rulePath": "categorized/category-architecture.rules.mdc"
    }
  ]
}
```

---

### 1.4 Aggregation Artifacts

**Location:** `<run-id>/aggregation/`

**Files:**
- `summary.md` - Markdown synthesis
- `clusters.json` - Cluster metadata
- `stats.json` - Statistics
- `sources.json` - Source excerpts

**summary.md Format:**

- Plain Markdown (no frontmatter)
- UTF-8 encoding
- LF line endings

**JSON Files Format:**

- 2-space indentation
- ISO 8601 timestamps
- Same formatting rules as manifests

---

## 2. Directory Layout

### 2.1 Run Directory Structure

```
<output-dir>/
  <run-id>/                         # Pattern: run-YYYYMMDD-HHMMSS
    aggregation/
      summary.md
      clusters.json
      stats.json
      sources.json
    categorized/
      category-<id>.rules.mdc
      manifest.json
    charter/
      overarching.rules.mdc
    prompted/
      <timestamp>-<slug>/
        request.txt
        plan.json
        generated.rules.mdc
        metadata.json
  manifests/
    runs.json
  latest -> <run-id>                # Symlink to latest run
```

**Compatibility Requirements:**

| Requirement | TypeScript | Go Must Match |
|-------------|------------|---------------|
| Run ID pattern | `run-YYYYMMDD-HHMMSS` | `run-YYYYMMDD-HHMMSS` |
| Subdirectory names | Exact (aggregation, categorized, charter, prompted, manifests) | Exact |
| Category file pattern | `category-<id>.rules.mdc` | `category-<id>.rules.mdc` |
| Charter filename | `overarching.rules.mdc` | `overarching.rules.mdc` |
| Symlink name | `latest` | `latest` |
| Symlink target | Relative path to run directory | Relative path to run directory |

---

### 2.2 Generate Command Output

**Location:** `<repo-name>-output/`

**Files:**
- `<repo-name>.rules.mdc` - Final rules
- `cursorrules_chunk_N_of_M.md` - Intermediate chunks
- `repomix-output` - Raw repomix output

**Compatibility:** File naming patterns must match exactly.

---

## 3. CLI Behavior

### 3.1 Command Flags

All flags must:
- Have identical names (kebab-case)
- Accept identical value types
- Use identical default values
- Support identical value formats

**Example:**
```bash
# TypeScript
rulefy categorize ./chunks --synthesis-level 8 --cluster-similarity 0.3

# Go must accept identical command
rulefy categorize ./chunks --synthesis-level 8 --cluster-similarity 0.3
```

### 3.2 Exit Codes

| Scenario | TypeScript | Go Must Match |
|----------|------------|---------------|
| Success | 0 | 0 |
| Error | 1 | 1 |

### 3.3 Error Messages

Error messages should be **semantically equivalent**, not necessarily byte-for-byte identical.

**Acceptable Differences:**
- Capitalization of error messages
- Specific file path formatting
- Stack trace details

**Must Preserve:**
- Error type (file not found, validation error, etc.)
- Actionable guidance
- Required information (file paths, IDs, etc.)

**Example:**

TypeScript: `Error: Directory not found: ./chunks`

Go (acceptable): `Error: directory not found: ./chunks`

Go (not acceptable): `Error: ./chunks does not exist` (less specific)

---

## 4. Timestamp Formats

### 4.1 Run IDs

**Pattern:** `run-YYYYMMDD-HHMMSS`

**Example:** `run-20251113-143022`

**Requirements:**
- Zero-padded fields
- Local timezone (not UTC)
- 24-hour format

**TypeScript Implementation:**
```typescript
function generateRunId(): string {
  const now = new Date();
  const year = now.getFullYear();
  const month = String(now.getMonth() + 1).padStart(2, '0');
  const day = String(now.getDate()).padStart(2, '0');
  const hours = String(now.getHours()).padStart(2, '0');
  const minutes = String(now.getMinutes()).padStart(2, '0');
  const seconds = String(now.getSeconds()).padStart(2, '0');

  return `run-${year}${month}${day}-${hours}${minutes}${seconds}`;
}
```

**Go Must Produce:**
```go
func GenerateRunID() string {
    now := time.Now()
    return fmt.Sprintf("run-%04d%02d%02d-%02d%02d%02d",
        now.Year(), now.Month(), now.Day(),
        now.Hour(), now.Minute(), now.Second())
}
```

---

### 4.2 ISO 8601 Timestamps

**Pattern:** `YYYY-MM-DDTHH:mm:ss.sssZ`

**Example:** `2025-11-13T14:30:22.000Z`

**Requirements:**
- UTC timezone (Z suffix)
- Milliseconds precision (3 digits)
- Zero-padded fields

**TypeScript Implementation:**
```typescript
function toISO8601(date: Date): string {
  return date.toISOString(); // 2025-11-13T14:30:22.000Z
}
```

**Go Must Produce:**
```go
func ToISO8601(t time.Time) string {
    return t.UTC().Format("2006-01-02T15:04:05.000Z")
}
```

---

## 5. File Operations

### 5.1 File Permissions

| File Type | TypeScript | Go Must Match |
|-----------|------------|---------------|
| Regular files | 0644 (rw-r--r--) | 0644 |
| Directories | 0755 (rwxr-xr-x) | 0755 |

### 5.2 Symlinks

**Creation:**
- Must be relative symlinks (not absolute)
- Must point to run directory

**Example:**
```bash
# TypeScript creates
latest -> run-20251113-143000

# Go must create
latest -> run-20251113-143000
```

### 5.3 File Encoding

All text files: **UTF-8 without BOM**

### 5.4 Line Endings

All text files: **LF** (`\n`), not CRLF

---

## 6. JSON Serialization

### 6.1 Formatting Rules

| Requirement | Value |
|-------------|-------|
| Indentation | 2 spaces |
| Trailing commas | None |
| Quote style | Double quotes (`"`) |
| Key ordering | Stable (same keys in same order) |
| Empty arrays | `[]` |
| Empty objects | `{}` |
| Null values | `null` (not omitted) |

### 6.2 Number Formatting

| Type | Format |
|------|--------|
| Integers | No decimal point: `42` |
| Floats | With decimal point: `3.14` |
| Zero | `0` (not `0.0` for integers) |

### 6.3 Boolean Formatting

Always lowercase: `true`, `false`

---

## 7. LLM-Generated Content

### 7.1 Semantic Equivalence

LLM outputs will differ between runs, but must maintain:

**Structure:**
- Same sections and headings
- Similar organization
- Comparable length

**Content:**
- Same key concepts
- Similar recommendations
- Equivalent guidance

**Testing Strategy:**
- Use **semantic diff** (not byte-for-byte comparison)
- Check for presence of key concepts
- Verify structural markers (headings, lists, code blocks)

### 7.2 Prompt Consistency

To maximize LLM output similarity:

**Go Must Use:**
- Identical prompt templates
- Identical system messages
- Identical few-shot examples
- Identical prompt ordering

**Example:**

TypeScript prompt:
```
You are an expert AI system designed to analyze code repositories...
Please categorize the following insights...
```

Go prompt:
```
You are an expert AI system designed to analyze code repositories...
Please categorize the following insights...
```

(Exact same wording)

---

## 8. Hashing and Checksums

### 8.1 File Hashing (Install Command)

**Algorithm:** SHA-256

**Output Format:** Hexadecimal (lowercase)

**Example:**
```
a3f5b8c2d1e9f4a7b3c8d2e1f9a4b7c3d8e2f1a9b4c7d3e8f2a1b9c4d7e3f8a2b1
```

**TypeScript Implementation:**
```typescript
import crypto from 'node:crypto';

function hashFile(content: string): string {
  return crypto.createHash('sha256').update(content).digest('hex');
}
```

**Go Must Produce:**
```go
import (
    "crypto/sha256"
    "encoding/hex"
)

func HashFile(content string) string {
    h := sha256.Sum256([]byte(content))
    return hex.EncodeToString(h[:])
}
```

---

## 9. Concurrency and Ordering

### 9.1 File Write Order

When writing multiple files concurrently, final results must be deterministic.

**Requirements:**
- Category files may be written in any order
- Manifest files must reflect final state
- Run ID generation must be sequential (no duplicates)

### 9.2 Clustering Order

Clusters may be ordered differently if similarity scores are identical, but:
- Cluster IDs must be stable
- Cluster membership must be deterministic
- Representative points must be consistent

---

## 10. Testing Strategy

### 10.1 Golden File Tests

**Approach:**
1. Generate output with TypeScript implementation
2. Capture all output files as "golden" fixtures
3. Generate output with Go implementation
4. Compare Go output against golden fixtures

**Files to Compare:**
- Manifests (JSON) - exact match after normalization
- Category files (.rules.mdc) - semantic match
- Aggregation artifacts - semantic match
- Directory structure - exact match

### 10.2 Regression Test Suite

**Test Coverage:**
- All 8 commands
- All flag combinations
- Small, medium, large repositories
- Edge cases (empty chunks, single chunk, etc.)

**Example Test:**
```bash
# Generate with TypeScript
export RULEFY_FORCE_TS=true
rulefy categorize ./test/fixtures/chunks --output ./test/output/ts

# Generate with Go
export RULEFY_FORCE_TS=false
rulefy categorize ./test/fixtures/chunks --output ./test/output/go

# Compare manifests (normalized JSON)
diff <(jq --sort-keys . test/output/ts/manifests/runs.json) \
     <(jq --sort-keys . test/output/go/manifests/runs.json)

# Compare category count
ts_count=$(ls test/output/ts/run-*/categorized/category-*.rules.mdc | wc -l)
go_count=$(ls test/output/go/run-*/categorized/category-*.rules.mdc | wc -l)
[ "$ts_count" -eq "$go_count" ] || exit 1
```

---

## 11. Acceptance Criteria

The Go implementation is considered compatible when:

- [ ] All CLI flags supported with identical behavior
- [ ] Output directory structure matches exactly
- [ ] JSON manifests match byte-for-byte (after normalization)
- [ ] .rules.mdc files have identical frontmatter structure
- [ ] Timestamps use correct formats (run IDs, ISO 8601)
- [ ] File permissions match (0644 for files, 0755 for dirs)
- [ ] Symlinks are relative and point correctly
- [ ] Hashing produces identical checksums
- [ ] Exit codes match
- [ ] Error messages are semantically equivalent
- [ ] Regression tests pass with 100% success rate

---

## 12. Known Acceptable Differences

The following differences are acceptable and do not constitute breaking changes:

### 12.1 Performance

- Go implementation may be faster (2-3x)
- Memory usage may be lower
- Startup time may be faster

### 12.2 Internal Logging

- Log message wording may differ
- Log levels may differ (as long as user-facing output is same)

### 12.3 LLM Outputs

- LLM-generated content will differ (semantic equivalence required)
- Category names may vary slightly
- Rule wording may vary slightly

### 12.4 Progress Display

- Progress bar formatting may differ
- Timing precision may differ
- Color/styling may differ (as long as information is same)

---

## 13. Breaking Changes to Avoid

The following would constitute **breaking changes** and must be avoided:

- Changing manifest field names or types
- Changing directory structure
- Changing file naming patterns
- Changing timestamp formats
- Changing JSON formatting
- Removing support for any CLI flags
- Changing exit code meanings
- Changing file permissions
- Breaking symlink compatibility

---

## Summary

This document defines exact compatibility requirements to ensure the Go implementation can be a drop-in replacement for the TypeScript version. By adhering to these requirements, users will experience zero breaking changes during the migration.

**Key Compatibility Points:**
1. Output formats (JSON, Markdown, YAML frontmatter)
2. Directory layouts and file naming
3. Timestamp formats (run IDs, ISO 8601)
4. CLI flags and behavior
5. File operations (permissions, encoding, line endings)
6. Hashing algorithms and outputs

**Validation:**
- Comprehensive regression test suite
- Golden file comparisons
- Byte-for-byte matching for deterministic outputs
- Semantic matching for LLM-generated content
