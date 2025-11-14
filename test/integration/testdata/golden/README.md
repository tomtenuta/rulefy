# Golden Files

This directory contains expected outputs for integration tests.

## Structure

```
golden/
├── generate/       - Expected outputs from generate command
├── install/        - Expected outputs from install command
├── specs/          - Expected outputs from specs command
└── aggregate/      - Expected outputs from aggregate command
```

## Usage

Golden files are used to verify that command outputs remain consistent across changes.

### Updating Golden Files

To update golden files after intentional changes:

```bash
UPDATE_GOLDEN=true go test -tags=integration ./test/integration/...
```

### Normalization

Golden file comparisons normalize:
- Timestamps (replaced with "TIMESTAMP")
- Run IDs (replaced with "RUN_ID")
- Line endings (normalized to \n)
- Trailing whitespace (removed)

This ensures tests are deterministic and don't fail due to timing variations.
