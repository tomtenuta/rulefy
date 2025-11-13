package filesystem

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"

	"github.com/niklub/rulefy/internal/domain"
	"go.uber.org/zap"
)

var chunkFilePattern = regexp.MustCompile(`^chunk-(\d+)\.json$`)

// ChunkRepository implements domain.ChunkRepository for filesystem storage
type ChunkRepository struct {
	fileRepo *FileRepository
	logger   *zap.Logger
}

// NewChunkRepository creates a filesystem chunk repository
func NewChunkRepository(fileRepo *FileRepository, logger *zap.Logger) *ChunkRepository {
	return &ChunkRepository{
		fileRepo: fileRepo,
		logger:   logger,
	}
}

// Save writes a chunk insight to a JSON file in the specified directory
func (r *ChunkRepository) Save(ctx context.Context, chunk *domain.ChunkInsight, dir string) error {
	if err := chunk.Validate(); err != nil {
		return fmt.Errorf("chunk validation failed: %w", err)
	}

	filename := fmt.Sprintf("chunk-%d.json", chunk.ChunkID)
	filePath := filepath.Join(dir, filename)

	r.logger.Debug("saving chunk",
		zap.Int("chunk_id", chunk.ChunkID),
		zap.String("path", filePath),
	)

	// Marshal to JSON with indentation (TypeScript compatibility: 2 spaces)
	data, err := json.MarshalIndent(chunk, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling chunk %d: %w", chunk.ChunkID, err)
	}

	// Add newline at end (POSIX compliance)
	data = append(data, '\n')

	// Write atomically
	if err := r.fileRepo.WriteFile(ctx, filePath, data, 0644); err != nil {
		return fmt.Errorf("writing chunk file: %w", err)
	}

	return nil
}

// Load reads a single chunk by ID from a directory
func (r *ChunkRepository) Load(ctx context.Context, chunkID int, dir string) (*domain.ChunkInsight, error) {
	filename := fmt.Sprintf("chunk-%d.json", chunkID)
	filePath := filepath.Join(dir, filename)

	r.logger.Debug("loading chunk",
		zap.Int("chunk_id", chunkID),
		zap.String("path", filePath),
	)

	data, err := r.fileRepo.ReadFile(ctx, filePath)
	if err != nil {
		return nil, fmt.Errorf("reading chunk file: %w", err)
	}

	var chunk domain.ChunkInsight
	if err := json.Unmarshal(data, &chunk); err != nil {
		return nil, fmt.Errorf("unmarshaling chunk %d: %w", chunkID, err)
	}

	// Validate loaded chunk
	if err := chunk.Validate(); err != nil {
		return nil, fmt.Errorf("loaded chunk validation failed: %w", err)
	}

	return &chunk, nil
}

// LoadAll reads all chunks from a directory
func (r *ChunkRepository) LoadAll(ctx context.Context, dir string) ([]*domain.ChunkInsight, error) {
	r.logger.Debug("loading all chunks", zap.String("dir", dir))

	entries, err := r.fileRepo.ListDir(ctx, dir)
	if err != nil {
		return nil, fmt.Errorf("listing directory: %w", err)
	}

	var chunks []*domain.ChunkInsight

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		matches := chunkFilePattern.FindStringSubmatch(entry.Name())
		if len(matches) < 2 {
			continue // Not a chunk file
		}

		chunkID, err := strconv.Atoi(matches[1])
		if err != nil {
			r.logger.Warn("invalid chunk filename",
				zap.String("name", entry.Name()),
				zap.Error(err),
			)
			continue
		}

		chunk, err := r.Load(ctx, chunkID, dir)
		if err != nil {
			r.logger.Warn("failed to load chunk",
				zap.Int("chunk_id", chunkID),
				zap.Error(err),
			)
			continue
		}

		chunks = append(chunks, chunk)
	}

	// Sort by chunk ID
	sort.Slice(chunks, func(i, j int) bool {
		return chunks[i].ChunkID < chunks[j].ChunkID
	})

	r.logger.Debug("loaded chunks", zap.Int("count", len(chunks)))

	return chunks, nil
}

// List returns chunk IDs in a directory, sorted ascending
func (r *ChunkRepository) List(ctx context.Context, dir string) ([]int, error) {
	r.logger.Debug("listing chunk IDs", zap.String("dir", dir))

	entries, err := r.fileRepo.ListDir(ctx, dir)
	if err != nil {
		return nil, fmt.Errorf("listing directory: %w", err)
	}

	var ids []int

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		matches := chunkFilePattern.FindStringSubmatch(entry.Name())
		if len(matches) < 2 {
			continue
		}

		id, err := strconv.Atoi(matches[1])
		if err != nil {
			continue
		}

		ids = append(ids, id)
	}

	sort.Ints(ids)

	r.logger.Debug("listed chunk IDs", zap.Int("count", len(ids)))

	return ids, nil
}

// Delete removes a chunk file
func (r *ChunkRepository) Delete(ctx context.Context, chunkID int, dir string) error {
	filename := fmt.Sprintf("chunk-%d.json", chunkID)
	filePath := filepath.Join(dir, filename)

	r.logger.Debug("deleting chunk",
		zap.Int("chunk_id", chunkID),
		zap.String("path", filePath),
	)

	return r.fileRepo.Delete(ctx, filePath)
}

// Exists checks if a chunk file exists in the directory
func (r *ChunkRepository) Exists(ctx context.Context, chunkID int, dir string) (bool, error) {
	filename := fmt.Sprintf("chunk-%d.json", chunkID)
	filePath := filepath.Join(dir, filename)

	return r.fileRepo.Exists(ctx, filePath)
}
