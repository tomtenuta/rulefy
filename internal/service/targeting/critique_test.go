package targeting

import (
	"context"
	"testing"
	"time"

	"github.com/niklub/rulefy/internal/service/llm"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// Mock orchestrator

type mockOrchestrator struct {
	mock.Mock
}

func (m *mockOrchestrator) RunCategorization(ctx context.Context, opts llm.CategorizationOpts) (*llm.CategorizationResult, error) {
	args := m.Called(ctx, opts)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*llm.CategorizationResult), args.Error(1)
}

func (m *mockOrchestrator) RunSynthesis(ctx context.Context, opts llm.SynthesisOpts) (*llm.SynthesisResult, error) {
	args := m.Called(ctx, opts)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*llm.SynthesisResult), args.Error(1)
}

func (m *mockOrchestrator) RunAggregation(ctx context.Context, opts llm.AggregationOpts) (*llm.AggregationResult, error) {
	args := m.Called(ctx, opts)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*llm.AggregationResult), args.Error(1)
}

func (m *mockOrchestrator) RunTargetedRule(ctx context.Context, opts llm.TargetedRuleOpts) (*llm.TargetedRuleResult, error) {
	args := m.Called(ctx, opts)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*llm.TargetedRuleResult), args.Error(1)
}

func (m *mockOrchestrator) GetCostSummary() llm.CostSummary {
	args := m.Called()
	return args.Get(0).(llm.CostSummary)
}

func TestNewCritiqueService(t *testing.T) {
	t.Run("creates service with valid config", func(t *testing.T) {
		mockOrch := &mockOrchestrator{}
		logger := zerolog.Nop()

		service, err := NewCritiqueService(CritiqueServiceConfig{
			Orchestrator: mockOrch,
			Logger:       logger,
		})

		require.NoError(t, err)
		assert.NotNil(t, service)
	})

	t.Run("returns error when orchestrator missing", func(t *testing.T) {
		logger := zerolog.Nop()

		_, err := NewCritiqueService(CritiqueServiceConfig{
			Logger: logger,
		})

		require.Error(t, err)
		assert.Contains(t, err.Error(), "orchestrator")
	})
}

func TestCritique(t *testing.T) {
	t.Run("successfully critiques rule", func(t *testing.T) {
		mockOrch := &mockOrchestrator{}
		logger := zerolog.Nop()

		// Setup mock response
		mockResponse := &llm.MessageResponse{
			ID:    "test-id",
			Type:  "message",
			Role:  "assistant",
			Model: "claude-3-5-sonnet-20241022",
			Content: []llm.ContentBlock{
				{
					Type: "text",
					Text: `{"outcome": "pass", "notes": ["Rule is clear and specific"], "issues": []}`,
				},
			},
			Usage: llm.Usage{
				InputTokens:  100,
				OutputTokens: 50,
			},
		}

		mockOrch.On("RunTargetedRule", mock.Anything, mock.Anything).Return(&llm.TargetedRuleResult{
			Response:     mockResponse,
			Rule:         mockResponse.GetText(),
			Cost:         0.001,
			InputTokens:  100,
			OutputTokens: 50,
			Duration:     time.Second,
			CachedHit:    false,
		}, nil)

		service, err := NewCritiqueService(CritiqueServiceConfig{
			Orchestrator: mockOrch,
			Logger:       logger,
		})
		require.NoError(t, err)

		opts := CritiqueOpts{
			RuleContent: "# Test Rule\n\nThis is a test rule.",
			CategoryID:  "test-category",
			Provider:    "anthropic",
		}

		summary, err := service.Critique(context.Background(), opts)

		require.NoError(t, err)
		assert.NotNil(t, summary)
		assert.Equal(t, "pass", summary.Outcome)
		assert.NotEmpty(t, summary.Notes)
		assert.Equal(t, "claude-3-5-sonnet-20241022", summary.Model)
		assert.Equal(t, 150, summary.TokensUsed)
	})

	t.Run("handles critique with issues", func(t *testing.T) {
		mockOrch := &mockOrchestrator{}
		logger := zerolog.Nop()

		mockResponse := &llm.MessageResponse{
			ID:    "test-id",
			Type:  "message",
			Role:  "assistant",
			Model: "claude-3-5-sonnet-20241022",
			Content: []llm.ContentBlock{
				{
					Type: "text",
					Text: `{
						"outcome": "review",
						"notes": ["Rule could be more specific"],
						"issues": [
							{
								"severity": "warning",
								"message": "Missing examples",
								"suggestion": "Add code examples"
							}
						]
					}`,
				},
			},
			Usage: llm.Usage{
				InputTokens:  100,
				OutputTokens: 50,
			},
		}

		mockOrch.On("RunTargetedRule", mock.Anything, mock.Anything).Return(&llm.TargetedRuleResult{
			Response:     mockResponse,
			Rule:         mockResponse.GetText(),
			Cost:         0.001,
			InputTokens:  100,
			OutputTokens: 50,
			Duration:     time.Second,
			CachedHit:    false,
		}, nil)

		service, err := NewCritiqueService(CritiqueServiceConfig{
			Orchestrator: mockOrch,
			Logger:       logger,
		})
		require.NoError(t, err)

		opts := CritiqueOpts{
			RuleContent: "# Test Rule",
			CategoryID:  "test",
		}

		summary, err := service.Critique(context.Background(), opts)

		require.NoError(t, err)
		assert.Equal(t, "review", summary.Outcome)
		assert.Len(t, summary.Issues, 1)
		assert.Equal(t, "warning", summary.Issues[0].Severity)
	})

	t.Run("returns error for empty rule content", func(t *testing.T) {
		mockOrch := &mockOrchestrator{}
		logger := zerolog.Nop()

		service, err := NewCritiqueService(CritiqueServiceConfig{
			Orchestrator: mockOrch,
			Logger:       logger,
		})
		require.NoError(t, err)

		opts := CritiqueOpts{
			RuleContent: "",
		}

		_, err = service.Critique(context.Background(), opts)

		require.Error(t, err)
		assert.Contains(t, err.Error(), "rule content cannot be empty")
	})

	t.Run("uses fallback when JSON parsing fails", func(t *testing.T) {
		mockOrch := &mockOrchestrator{}
		logger := zerolog.Nop()

		mockResponse := &llm.MessageResponse{
			ID:    "test-id",
			Type:  "message",
			Role:  "assistant",
			Model: "claude-3-5-sonnet-20241022",
			Content: []llm.ContentBlock{
				{
					Type: "text",
					Text: "The rule looks good overall. It passes validation.",
				},
			},
			Usage: llm.Usage{
				InputTokens:  100,
				OutputTokens: 50,
			},
		}

		mockOrch.On("RunTargetedRule", mock.Anything, mock.Anything).Return(&llm.TargetedRuleResult{
			Response:     mockResponse,
			Rule:         mockResponse.GetText(),
			Cost:         0.001,
			InputTokens:  100,
			OutputTokens: 50,
			Duration:     time.Second,
			CachedHit:    false,
		}, nil)

		service, err := NewCritiqueService(CritiqueServiceConfig{
			Orchestrator: mockOrch,
			Logger:       logger,
		})
		require.NoError(t, err)

		opts := CritiqueOpts{
			RuleContent: "# Test Rule",
			CategoryID:  "test",
		}

		summary, err := service.Critique(context.Background(), opts)

		require.NoError(t, err)
		assert.NotNil(t, summary)
		assert.Equal(t, "pass", summary.Outcome) // Should detect "pass" in text
	})
}

func TestExtractJSON(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "extracts simple JSON",
			input:    `Here is the result: {"outcome": "pass"}`,
			expected: `{"outcome": "pass"}`,
		},
		{
			name:     "extracts nested JSON",
			input:    `Result: {"outcome": "pass", "issues": [{"severity": "info"}]}`,
			expected: `{"outcome": "pass", "issues": [{"severity": "info"}]}`,
		},
		{
			name:     "returns empty for no JSON",
			input:    "No JSON here",
			expected: "",
		},
		{
			name:     "handles JSON with newlines",
			input:    "{\n  \"outcome\": \"pass\"\n}",
			expected: "{\n  \"outcome\": \"pass\"\n}",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := extractJSON(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestNormalizeOutcome(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"pass", "pass"},
		{"PASS", "pass"},
		{"passed", "pass"},
		{"ok", "pass"},
		{"fail", "fail"},
		{"failed", "fail"},
		{"reject", "fail"},
		{"review", "review"},
		{"unknown", "review"},
		{"", "review"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := normalizeOutcome(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestNormalizeSeverity(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"error", "error"},
		{"ERROR", "error"},
		{"critical", "error"},
		{"warning", "warning"},
		{"warn", "warning"},
		{"info", "info"},
		{"INFO", "info"},
		{"unknown", "info"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := normalizeSeverity(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestShouldRegenerate(t *testing.T) {
	t.Run("should regenerate on fail outcome", func(t *testing.T) {
		summary := &CritiqueSummary{
			Outcome: "fail",
			Issues:  []CritiqueIssue{},
		}

		assert.True(t, ShouldRegenerate(summary))
	})

	t.Run("should regenerate with 3+ errors", func(t *testing.T) {
		summary := &CritiqueSummary{
			Outcome: "review",
			Issues: []CritiqueIssue{
				{Severity: "error", Message: "Error 1"},
				{Severity: "error", Message: "Error 2"},
				{Severity: "error", Message: "Error 3"},
			},
		}

		assert.True(t, ShouldRegenerate(summary))
	})

	t.Run("should not regenerate on pass", func(t *testing.T) {
		summary := &CritiqueSummary{
			Outcome: "pass",
			Issues:  []CritiqueIssue{},
		}

		assert.False(t, ShouldRegenerate(summary))
	})

	t.Run("should not regenerate with few errors", func(t *testing.T) {
		summary := &CritiqueSummary{
			Outcome: "review",
			Issues: []CritiqueIssue{
				{Severity: "error", Message: "Error 1"},
				{Severity: "warning", Message: "Warning 1"},
			},
		}

		assert.False(t, ShouldRegenerate(summary))
	})
}

func TestGetImprovementSuggestions(t *testing.T) {
	summary := &CritiqueSummary{
		Notes: []string{"Note 1", "Note 2"},
		Issues: []CritiqueIssue{
			{Severity: "warning", Message: "Issue 1", Suggestion: "Fix 1"},
			{Severity: "info", Message: "Issue 2", Suggestion: "Fix 2"},
		},
	}

	suggestions := GetImprovementSuggestions(summary)

	assert.Len(t, suggestions, 4) // 2 notes + 2 suggestions
	assert.Contains(t, suggestions, "Note 1")
	assert.Contains(t, suggestions, "Fix 1")
}
