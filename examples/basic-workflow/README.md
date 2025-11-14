# Basic Workflow Example

This example demonstrates the complete end-to-end workflow for generating and installing Cursor rules using Rulefy.

## Prerequisites

- Rulefy installed: `go install github.com/niklub/rulefy/cmd/rulefy@latest`
- Anthropic API key: `export ANTHROPIC_API_KEY="your-key"`
- A Go or TypeScript project to analyze

## Step-by-Step Workflow

### 1. Analyze Your Repository

```bash
# Navigate to your project
cd /path/to/your/project

# Generate rules with basic settings
rulefy generate . --description "My awesome project"

# For larger projects, adjust chunk size
rulefy generate . \
  --description "Large codebase with microservices" \
  --chunk-size 50000 \
  --synthesis-level 9 \
  --max-categories 12
```

**Expected output:**
```
✓ Repository packaged successfully (1.2M tokens)
✓ Created 12 chunks
✓ Analyzing chunks... (12/12 complete)
✓ Clustering insights (234 insights → 9 clusters)
✓ Aggregating insights
✓ Categorizing rules (9 categories discovered)
✓ Synthesizing rules... (9/9 complete)
✓ Generating charter
✓ Run saved: rulefy_rules/run-2025-11-14T15-30-00-123Z
```

**What happened:**
- Repository was packaged into a single file
- Content split into manageable chunks
- Each chunk analyzed for patterns
- Insights clustered by similarity
- Categories discovered automatically
- Rules synthesized for each category
- Project charter generated

### 2. Review Generated Rules

```bash
# Quick review
rulefy review

# Detailed review with output
rulefy review --output review-report.md
```

**Expected output:**
```
Run: run-2025-11-14T15-30-00-123Z
Status: pending
Total Categories: 9

Category: core-architecture
  Clarity: 92/100
  Specificity: 88/100
  Actionability: 90/100
  Overall: 90/100 ✓

Category: api-design
  Clarity: 87/100
  Specificity: 85/100
  Actionability: 88/100
  Overall: 87/100 ✓

[... 7 more categories ...]

Overall Score: 88/100 - Good
Recommendation: Ready for installation
```

### 3. Explore Generated Files

```bash
# View directory structure
ls -R rulefy_rules/latest/

# Read aggregation summary
cat rulefy_rules/latest/aggregation/summary.md

# View categories
ls rulefy_rules/latest/categorized/

# Read a specific rule
cat rulefy_rules/latest/categorized/core-architecture/core-architecture.rules.mdc

# Read charter
cat rulefy_rules/latest/charter/overarching.rules.mdc
```

**Directory structure:**
```
rulefy_rules/latest/
├── aggregation/
│   ├── summary.md          # Aggregated insights
│   ├── clusters.json       # Cluster data
│   ├── conflicts.md        # Conflicting patterns
│   └── examples.md         # Code examples
├── charter/
│   └── overarching.rules.mdc  # Project charter rule
└── categorized/
    ├── core-architecture/
    │   └── core-architecture.rules.mdc
    ├── api-design/
    │   └── api-design.rules.mdc
    ├── data-access/
    │   └── data-access.rules.mdc
    └── [... more categories ...]
```

### 4. Install Rules to Cursor

```bash
# Preview installation (recommended first)
rulefy install --dry-run

# Install with backup (safe)
rulefy install --backup --cursor-dir .cursor/rules

# Install only specific categories
rulefy install --include "core-*" --include "api-*" --backup
```

**Expected output:**
```
✓ Created backup: .cursor/rules.backup-2025-11-14T15-35-00
✓ Installing charter: overarching.rules.mdc
✓ Installing category: core-architecture.rules.mdc
✓ Installing category: api-design.rules.mdc
✓ Installing category: data-access.rules.mdc
[... more categories ...]

Installation Summary:
  Charter: 1 file
  Categories: 9 files
  Total: 10 rules installed

Restart Cursor to apply rules.
```

### 5. Verify in Cursor

1. **Open Cursor Settings**
   - Navigate to: Settings > AI > Rules

2. **Check Rules Loaded**
   - Verify your rules appear in the list
   - Check that file paths are correct

3. **Restart Cursor**
   - Close and reopen Cursor to apply rules

4. **Test Rules**
   - Open a file in your project
   - Try using Cursor's AI features
   - Observe improved context-aware suggestions

### 6. Iterate and Improve

If rules need improvement:

```bash
# Option 1: Adjust parameters and regenerate
rulefy generate . \
  --synthesis-level 10 \
  --max-categories 15 \
  --description "Updated with new patterns"

# Option 2: Generate targeted rule for specific need
rulefy prompt "Add comprehensive error handling patterns for database operations"

# Option 3: Review and add notes
rulefy review --note "Version 1.0 - Initial production rules"
```

## Common Scenarios

### Scenario 1: Quick Start for Small Project

```bash
# One-command workflow
cd my-small-project
rulefy generate .
rulefy install --backup
```

**Use when:**
- Project < 50K LOC
- Want fast results
- Default settings are good enough

### Scenario 2: Large Project with Fine-Tuning

```bash
# Step-by-step with review
cd my-large-project

# Generate with custom settings
rulefy generate . \
  --chunk-size 30000 \
  --synthesis-level 10 \
  --max-categories 15 \
  --description "Enterprise microservices platform"

# Review aggregation
cat rulefy_rules/latest/aggregation/summary.md

# If needed, regenerate categories only
rulefy categorize \
  --synthesis-level 9 \
  --max-categories 12

# Review quality
rulefy review

# Install
rulefy install --backup
```

**Use when:**
- Project > 200K LOC
- Need precise categorization
- Want to review before installation

### Scenario 3: Continuous Updates

```bash
# Monthly update workflow
cd my-project

# Generate with timestamp
rulefy generate . \
  --description "Monthly update $(date +%Y-%m)"

# Compare with previous
rulefy review --list
rulefy review --show <previous-run-id>
rulefy review --show latest

# Install if improved
rulefy install --backup --prune-stale
```

**Use when:**
- Codebase evolves frequently
- Want to track rule evolution
- Need to compare versions

## Troubleshooting

### Issue: Rules not appearing in Cursor

**Solution:**
```bash
# Verify installation path
rulefy install --dry-run --cursor-dir .cursor/rules

# Check Cursor settings
# Settings > AI > Rules > Check file paths

# Restart Cursor
```

### Issue: Too many categories

**Solution:**
```bash
# Reduce categories
rulefy categorize --max-categories 8 --synthesis-level 6
```

### Issue: Categories too broad

**Solution:**
```bash
# Increase depth
rulefy categorize --synthesis-level 10 --max-categories 15
```

### Issue: Out of memory during analysis

**Solution:**
```bash
# Reduce chunk size
rulefy generate . --chunk-size 30000

# Or exclude large files
rulefy generate . --exclude "**/*.min.js" --exclude "**/vendor/**"
```

## Next Steps

- **Explore advanced features**: Check out [custom-rules](../custom-rules/) example
- **Integrate with CI/CD**: See [ci-cd-integration](../ci-cd-integration/) example
- **Read full documentation**: [User Guide](../../docs/user-guide.md)

## Best Practices

1. **Always use `--backup`** when installing to production
2. **Review before installing**: Use `rulefy review` to check quality
3. **Start small**: Test with subset of categories first
4. **Iterate**: Regenerate monthly or after major changes
5. **Version control**: Keep notes on what works: `rulefy review --note "..."`

## Expected Time

- **Small project** (<50K LOC): ~2-3 minutes
- **Medium project** (50-200K LOC): ~5-8 minutes
- **Large project** (>200K LOC): ~10-15 minutes

Most time is LLM API calls (~80%). Local processing is very fast.
