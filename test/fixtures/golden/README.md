# Golden Test Fixtures

These fixtures are designed to ensure output compatibility with the TypeScript version of Rulify and to provide realistic test data for integration tests.

## Purpose

Golden fixtures serve two primary purposes:

1. **Compatibility Testing**: Verify that the Go implementation produces output compatible with the TypeScript version
2. **Integration Testing**: Provide realistic, complex test data for end-to-end testing

## Structure

```
golden/
├── README.md              # This file
├── chunks/                # Sample chunk insights
│   ├── chunk-0.json
│   ├── chunk-1.json
│   └── chunk-2.json
├── categorized/           # Sample categorized outputs
│   └── manifest.json
├── aggregated/            # Sample aggregated summaries
│   └── summary.json
└── specs/                 # Sample specifications
    └── clean-arch.json
```

## Generation

To generate golden fixtures from the TypeScript version:

```bash
# Run TypeScript version on a small, well-known test repository
cd /path/to/typescript/rulefy
node ./bin/rulefy.cjs /path/to/test/repo --output test-output

# Copy outputs to golden fixtures
cp test-output/run-*/chunks/chunk-*.json fixtures/golden/chunks/
cp test-output/run-*/categorized/manifest.json fixtures/golden/categorized/
cp test-output/run-*/aggregated/summary.json fixtures/golden/aggregated/
```

## Usage in Tests

```go
import "github.com/niklub/rulefy/test/testutil"

func TestChunkFormat(t *testing.T) {
    // Load golden fixture
    data := testutil.ReadFile(t, "test/fixtures/golden/chunks/chunk-0.json")
    
    // Parse into domain model
    var chunk domain.ChunkInsight
    err := json.Unmarshal([]byte(data), &chunk)
    require.NoError(t, err)
    
    // Validate against domain model
    require.NoError(t, chunk.Validate())
}
```

## Regeneration

Regenerate golden fixtures when:
- The TypeScript output format changes
- New fields are added to domain models
- Bug fixes change the expected output format

Always document changes to golden fixtures in commit messages.

## Example Fixtures

The repository includes hand-crafted example fixtures that represent:
- **chunks/**: Individual code analysis chunks with summaries, keywords, and bullet points
- **categorized/**: Categorized chunks grouped by domain concepts
- **aggregated/**: Clustered and aggregated insights with conflict detection
- **specs/**: Reusable specification templates

These examples are based on analyzing a hypothetical Go microservice and represent realistic output from the Rulify analysis pipeline.
