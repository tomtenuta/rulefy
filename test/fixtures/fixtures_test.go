package fixtures

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/niklub/rulefy/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestGoldenFixtures_ChunkFormat verifies that golden chunk fixtures
// can be loaded and validated against the domain model.
func TestGoldenFixtures_ChunkFormat(t *testing.T) {
	t.Parallel()

	fixturesDir := filepath.Join("golden", "chunks")
	files, err := filepath.Glob(filepath.Join(fixturesDir, "chunk-*.json"))
	require.NoError(t, err, "should be able to list fixture files")
	require.NotEmpty(t, files, "should have at least one chunk fixture")

	for _, file := range files {
		t.Run(filepath.Base(file), func(t *testing.T) {
			// Read fixture file
			data, err := os.ReadFile(file)
			require.NoError(t, err, "should be able to read fixture file")

			// Unmarshal into ChunkInsight
			var chunk domain.ChunkInsight
			err = json.Unmarshal(data, &chunk)
			require.NoError(t, err, "fixture should unmarshal into ChunkInsight")

			// Validate against domain model
			err = chunk.Validate()
			require.NoError(t, err, "fixture should pass domain validation")

			// Verify expected fields are present
			assert.NotEmpty(t, chunk.SourceFile, "should have source file")
			assert.NotEmpty(t, chunk.Summary, "should have summary")
			assert.NotEmpty(t, chunk.Keywords, "should have keywords")
			assert.GreaterOrEqual(t, chunk.ChunkID, 0, "chunk ID should be non-negative")
			assert.GreaterOrEqual(t, chunk.ImportanceScore, 0.0, "importance score should be non-negative")
			assert.LessOrEqual(t, chunk.ImportanceScore, 1.0, "importance score should be <= 1.0")
		})
	}
}

// TestGoldenFixtures_RoundTrip verifies that fixtures can be loaded,
// marshaled back to JSON, and remain valid.
func TestGoldenFixtures_RoundTrip(t *testing.T) {
	t.Parallel()

	fixturesDir := filepath.Join("golden", "chunks")
	files, err := filepath.Glob(filepath.Join(fixturesDir, "chunk-*.json"))
	require.NoError(t, err)
	require.NotEmpty(t, files)

	for _, file := range files {
		t.Run(filepath.Base(file), func(t *testing.T) {
			// Read and unmarshal
			data, err := os.ReadFile(file)
			require.NoError(t, err)

			var chunk1 domain.ChunkInsight
			err = json.Unmarshal(data, &chunk1)
			require.NoError(t, err)

			// Marshal back to JSON
			marshaled, err := json.Marshal(&chunk1)
			require.NoError(t, err)

			// Unmarshal again
			var chunk2 domain.ChunkInsight
			err = json.Unmarshal(marshaled, &chunk2)
			require.NoError(t, err)

			// Validate both are still valid
			require.NoError(t, chunk1.Validate())
			require.NoError(t, chunk2.Validate())

			// Key fields should match
			assert.Equal(t, chunk1.ChunkID, chunk2.ChunkID)
			assert.Equal(t, chunk1.SourceFile, chunk2.SourceFile)
			assert.Equal(t, chunk1.Summary, chunk2.Summary)
		})
	}
}

// LoadChunkFixture is a helper function to load a chunk fixture by filename.
// This can be used in other tests that need realistic chunk data.
func LoadChunkFixture(t *testing.T, filename string) *domain.ChunkInsight {
	t.Helper()

	path := filepath.Join("golden", "chunks", filename)
	data, err := os.ReadFile(path)
	require.NoError(t, err, "should be able to read fixture %s", filename)

	var chunk domain.ChunkInsight
	err = json.Unmarshal(data, &chunk)
	require.NoError(t, err, "should be able to unmarshal fixture %s", filename)

	return &chunk
}

// TestLoadChunkFixture_Helper tests the helper function itself.
func TestLoadChunkFixture_Helper(t *testing.T) {
	t.Parallel()

	chunk := LoadChunkFixture(t, "chunk-0.json")
	require.NotNil(t, chunk)
	require.NoError(t, chunk.Validate())
}
