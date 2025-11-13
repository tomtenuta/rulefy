package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPromptContext_Validate(t *testing.T) {
	t.Parallel()

	validChunk := &ChunkInsight{
		ChunkID:    1,
		SourceFile: "test.go",
		Summary:    "Test summary",
	}

	validCategory := &CategoryDefinition{
		ID:          "test-cat",
		Title:       "Test Category",
		Description: "Test description",
		Group:       "test",
	}

	validCluster := AggregatedCluster{
		ID:       "cluster-1",
		Label:    "Test Cluster",
		Keywords: []string{"test"},
		ChunkIDs: []int{1},
		Synopsis: "Test",
		Sources:  []SourceExcerpt{{ChunkID: 1, File: "test.go", Content: "test"}},
	}

	validSegment := SpecSegment{
		SegmentID: "seg-1",
		Title:     "Test Segment",
		Content:   "Test content",
		Order:     0,
	}

	tests := []struct {
		name    string
		context PromptContext
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid context with chunk insights",
			context: PromptContext{
				Type:          ContextTypeChunk,
				ChunkInsights: []*ChunkInsight{validChunk},
				Instructions:  "Analyze these chunks",
				TargetFormat:  "markdown",
			},
			wantErr: false,
		},
		{
			name: "valid context with categories",
			context: PromptContext{
				Type:         ContextTypeCategory,
				Categories:   []*CategoryDefinition{validCategory},
				Instructions: "Generate category rules",
			},
			wantErr: false,
		},
		{
			name: "valid context with clusters",
			context: PromptContext{
				Type:         ContextTypeCluster,
				Clusters:     []AggregatedCluster{validCluster},
				Instructions: "Summarize clusters",
			},
			wantErr: false,
		},
		{
			name: "valid context with spec segments",
			context: PromptContext{
				Type:         ContextTypeSpec,
				SpecSegments: []SpecSegment{validSegment},
				Instructions: "Apply specification",
			},
			wantErr: false,
		},
		{
			name: "valid context with custom context",
			context: PromptContext{
				Type: ContextTypeCustom,
				CustomContext: map[string]interface{}{
					"key1": "value1",
					"key2": 123,
				},
				Instructions: "Process custom context",
			},
			wantErr: false,
		},
		{
			name: "valid context with multiple sources",
			context: PromptContext{
				Type:          ContextTypeChunk,
				ChunkInsights: []*ChunkInsight{validChunk},
				Categories:    []*CategoryDefinition{validCategory},
				Instructions:  "Analyze everything",
			},
			wantErr: false,
		},
		{
			name: "invalid context type",
			context: PromptContext{
				Type:          "invalid-type",
				ChunkInsights: []*ChunkInsight{validChunk},
				Instructions:  "Test",
			},
			wantErr: true,
			errMsg:  "invalid context type",
		},
		{
			name: "missing instructions",
			context: PromptContext{
				Type:          ContextTypeChunk,
				ChunkInsights: []*ChunkInsight{validChunk},
			},
			wantErr: true,
			errMsg:  "instructions",
		},
		{
			name: "no context sources",
			context: PromptContext{
				Type:         ContextTypeChunk,
				Instructions: "Test",
			},
			wantErr: true,
			errMsg:  "at least one source",
		},
		{
			name: "invalid chunk insight",
			context: PromptContext{
				Type: ContextTypeChunk,
				ChunkInsights: []*ChunkInsight{
					{ChunkID: -1, SourceFile: "test.go", Summary: "Test"},
				},
				Instructions: "Test",
			},
			wantErr: true,
			errMsg:  "chunk insight 0 validation failed",
		},
		{
			name: "invalid category",
			context: PromptContext{
				Type: ContextTypeCategory,
				Categories: []*CategoryDefinition{
					{ID: "", Title: "Invalid"},
				},
				Instructions: "Test",
			},
			wantErr: true,
			errMsg:  "category 0 validation failed",
		},
		{
			name: "invalid cluster",
			context: PromptContext{
				Type: ContextTypeCluster,
				Clusters: []AggregatedCluster{
					{ID: "", Label: "Invalid"},
				},
				Instructions: "Test",
			},
			wantErr: true,
			errMsg:  "cluster 0 validation failed",
		},
		{
			name: "invalid spec segment",
			context: PromptContext{
				Type: ContextTypeSpec,
				SpecSegments: []SpecSegment{
					{SegmentID: "", Title: "Invalid"},
				},
				Instructions: "Test",
			},
			wantErr: true,
			errMsg:  "spec segment 0 validation failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.context.Validate()

			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestPromptRequest_Validate(t *testing.T) {
	t.Parallel()

	now := time.Now()

	validContext := PromptContext{
		Type: ContextTypeChunk,
		ChunkInsights: []*ChunkInsight{
			{ChunkID: 1, SourceFile: "test.go", Summary: "Test"},
		},
		Instructions: "Analyze",
	}

	tests := []struct {
		name    string
		request PromptRequest
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid request with all fields",
			request: PromptRequest{
				RequestID:   "req-123",
				Provider:    "anthropic",
				Model:       "claude-opus-4",
				Context:     validContext,
				Temperature: 0.7,
				MaxTokens:   4000,
				CreatedAt:   now,
			},
			wantErr: false,
		},
		{
			name: "valid request with minimal fields",
			request: PromptRequest{
				RequestID: "req-456",
				Provider:  "openai",
				Model:     "gpt-4",
				Context:   validContext,
				CreatedAt: now,
			},
			wantErr: false,
		},
		{
			name: "valid request with zero temperature",
			request: PromptRequest{
				RequestID:   "req-789",
				Provider:    "anthropic",
				Model:       "claude-sonnet",
				Context:     validContext,
				Temperature: 0.0,
				CreatedAt:   now,
			},
			wantErr: false,
		},
		{
			name: "missing request ID",
			request: PromptRequest{
				Provider:  "anthropic",
				Model:     "claude-opus-4",
				Context:   validContext,
				CreatedAt: now,
			},
			wantErr: true,
			errMsg:  "request ID",
		},
		{
			name: "missing provider",
			request: PromptRequest{
				RequestID: "req-123",
				Model:     "claude-opus-4",
				Context:   validContext,
				CreatedAt: now,
			},
			wantErr: true,
			errMsg:  "provider",
		},
		{
			name: "missing model",
			request: PromptRequest{
				RequestID: "req-123",
				Provider:  "anthropic",
				Context:   validContext,
				CreatedAt: now,
			},
			wantErr: true,
			errMsg:  "model",
		},
		{
			name: "invalid context",
			request: PromptRequest{
				RequestID: "req-123",
				Provider:  "anthropic",
				Model:     "claude-opus-4",
				Context: PromptContext{
					Type:         ContextTypeChunk,
					Instructions: "Test",
				},
				CreatedAt: now,
			},
			wantErr: true,
			errMsg:  "context validation failed",
		},
		{
			name: "temperature too low",
			request: PromptRequest{
				RequestID:   "req-123",
				Provider:    "anthropic",
				Model:       "claude-opus-4",
				Context:     validContext,
				Temperature: -0.5,
				CreatedAt:   now,
			},
			wantErr: true,
			errMsg:  "temperature must be between",
		},
		{
			name: "temperature too high",
			request: PromptRequest{
				RequestID:   "req-123",
				Provider:    "anthropic",
				Model:       "claude-opus-4",
				Context:     validContext,
				Temperature: 2.5,
				CreatedAt:   now,
			},
			wantErr: true,
			errMsg:  "temperature must be between",
		},
		{
			name: "negative max tokens",
			request: PromptRequest{
				RequestID: "req-123",
				Provider:  "anthropic",
				Model:     "claude-opus-4",
				Context:   validContext,
				MaxTokens: -100,
				CreatedAt: now,
			},
			wantErr: true,
			errMsg:  "max tokens cannot be negative",
		},
		{
			name: "missing created timestamp",
			request: PromptRequest{
				RequestID: "req-123",
				Provider:  "anthropic",
				Model:     "claude-opus-4",
				Context:   validContext,
			},
			wantErr: true,
			errMsg:  "created timestamp",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.request.Validate()

			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestPromptResponse_Validate(t *testing.T) {
	t.Parallel()

	now := time.Now()

	tests := []struct {
		name     string
		response PromptResponse
		wantErr  bool
		errMsg   string
	}{
		{
			name: "valid response with all fields",
			response: PromptResponse{
				RequestID:    "req-123",
				Content:      "This is the generated response content",
				TokensUsed:   1500,
				Model:        "claude-opus-4",
				FinishReason: "stop",
				CompletedAt:  now,
				Metadata: map[string]interface{}{
					"cached_tokens": 100,
					"reasoning":     true,
				},
			},
			wantErr: false,
		},
		{
			name: "valid response with minimal fields",
			response: PromptResponse{
				RequestID:   "req-456",
				Content:     "Response content",
				Model:       "gpt-4",
				CompletedAt: now,
			},
			wantErr: false,
		},
		{
			name: "missing request ID",
			response: PromptResponse{
				Content:     "Content",
				Model:       "claude-opus-4",
				CompletedAt: now,
			},
			wantErr: true,
			errMsg:  "request ID",
		},
		{
			name: "missing content",
			response: PromptResponse{
				RequestID:   "req-123",
				Model:       "claude-opus-4",
				CompletedAt: now,
			},
			wantErr: true,
			errMsg:  "response content",
		},
		{
			name: "missing model",
			response: PromptResponse{
				RequestID:   "req-123",
				Content:     "Content",
				CompletedAt: now,
			},
			wantErr: true,
			errMsg:  "model",
		},
		{
			name: "negative tokens used",
			response: PromptResponse{
				RequestID:   "req-123",
				Content:     "Content",
				TokensUsed:  -100,
				Model:       "claude-opus-4",
				CompletedAt: now,
			},
			wantErr: true,
			errMsg:  "tokens used cannot be negative",
		},
		{
			name: "missing completed timestamp",
			response: PromptResponse{
				RequestID: "req-123",
				Content:   "Content",
				Model:     "claude-opus-4",
			},
			wantErr: true,
			errMsg:  "completed timestamp",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.response.Validate()

			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestPromptResult_Validate(t *testing.T) {
	t.Parallel()

	now := time.Now()

	validContext := PromptContext{
		Type: ContextTypeChunk,
		ChunkInsights: []*ChunkInsight{
			{ChunkID: 1, SourceFile: "test.go", Summary: "Test"},
		},
		Instructions: "Analyze",
	}

	validRequest := PromptRequest{
		RequestID: "req-123",
		Provider:  "anthropic",
		Model:     "claude-opus-4",
		Context:   validContext,
		CreatedAt: now,
	}

	validResponse := PromptResponse{
		RequestID:   "req-123",
		Content:     "Generated content",
		Model:       "claude-opus-4",
		CompletedAt: now,
	}

	tests := []struct {
		name    string
		result  PromptResult
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid result",
			result: PromptResult{
				Request:  validRequest,
				Response: validResponse,
			},
			wantErr: false,
		},
		{
			name: "invalid request",
			result: PromptResult{
				Request: PromptRequest{
					RequestID: "",
					Provider:  "anthropic",
					Model:     "claude-opus-4",
					Context:   validContext,
					CreatedAt: now,
				},
				Response: validResponse,
			},
			wantErr: true,
			errMsg:  "request validation failed",
		},
		{
			name: "invalid response",
			result: PromptResult{
				Request: validRequest,
				Response: PromptResponse{
					RequestID:   "req-123",
					Content:     "",
					Model:       "claude-opus-4",
					CompletedAt: now,
				},
			},
			wantErr: true,
			errMsg:  "response validation failed",
		},
		{
			name: "mismatched request IDs",
			result: PromptResult{
				Request: validRequest,
				Response: PromptResponse{
					RequestID:   "req-999",
					Content:     "Content",
					Model:       "claude-opus-4",
					CompletedAt: now,
				},
			},
			wantErr: true,
			errMsg:  "does not match request ID",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.result.Validate()

			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
