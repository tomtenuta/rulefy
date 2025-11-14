package targeting

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/niklub/rulefy/internal/service/llm"
	"github.com/rs/zerolog"
)

// CritiqueService provides AI-powered critique of generated rules.
type CritiqueService interface {
	// Critique evaluates a generated rule for quality and correctness.
	Critique(ctx context.Context, opts CritiqueOpts) (*CritiqueSummary, error)
}

// CritiqueOpts holds options for rule critique.
type CritiqueOpts struct {
	RuleContent  string
	CategoryID   string
	Provider     string
	SeedGuidance *SeedGuidance
	SpecContext  []ContextSegment
}

// CritiqueSummary represents the result of a rule critique.
type CritiqueSummary struct {
	Outcome    string          // "pass", "review", "fail"
	Notes      []string        // General observations
	Issues     []CritiqueIssue // Specific issues found
	Model      string          // Model used for critique
	TokensUsed int             // Total tokens consumed
	CostUSD    float64         // Cost of the critique
}

// CritiqueIssue represents a specific issue found during critique.
type CritiqueIssue struct {
	Severity   string // "info", "warning", "error"
	Message    string
	Suggestion string
}

// defaultCritiqueService implements CritiqueService using LLM orchestrator.
type defaultCritiqueService struct {
	orchestrator llm.Orchestrator
	logger       zerolog.Logger
}

// CritiqueServiceConfig holds configuration for creating a critique service.
type CritiqueServiceConfig struct {
	Orchestrator llm.Orchestrator
	Logger       zerolog.Logger
}

// NewCritiqueService creates a new CritiqueService with LLM integration.
func NewCritiqueService(config CritiqueServiceConfig) (CritiqueService, error) {
	if config.Orchestrator == nil {
		return nil, fmt.Errorf("orchestrator is required")
	}

	return &defaultCritiqueService{
		orchestrator: config.Orchestrator,
		logger:       config.Logger,
	}, nil
}

// Critique evaluates a generated rule using LLM-based analysis.
func (cs *defaultCritiqueService) Critique(ctx context.Context, opts CritiqueOpts) (*CritiqueSummary, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("context cancelled: %w", err)
	}

	if opts.RuleContent == "" {
		return nil, fmt.Errorf("rule content cannot be empty")
	}

	cs.logger.Info().
		Str("category", opts.CategoryID).
		Str("provider", opts.Provider).
		Msg("starting rule critique")

	// Build critique prompt options
	critiquePromptOpts := buildCritiquePromptOpts(opts)

	// Call LLM via orchestrator
	result, err := cs.orchestrator.RunTargetedRule(ctx, critiquePromptOpts)
	if err != nil {
		return nil, fmt.Errorf("critique LLM call failed: %w", err)
	}

	// Parse response
	summary, err := cs.parseResponse(result.Response.GetText())
	if err != nil {
		cs.logger.Warn().Err(err).Msg("failed to parse critique response, using fallback")
		summary = cs.createFallbackSummary(result.Response.GetText())
	}

	// Populate metadata
	summary.Model = result.Response.Model
	summary.TokensUsed = result.InputTokens + result.OutputTokens
	summary.CostUSD = result.Cost

	cs.logger.Info().
		Str("outcome", summary.Outcome).
		Int("issues", len(summary.Issues)).
		Int("tokens", summary.TokensUsed).
		Float64("cost", summary.CostUSD).
		Msg("critique completed")

	return summary, nil
}

// buildCritiquePromptOpts constructs LLM options for critique prompt.
func buildCritiquePromptOpts(opts CritiqueOpts) llm.TargetedRuleOpts {
	var contextParts []string

	// Add category guidance
	if opts.SeedGuidance != nil {
		if len(opts.SeedGuidance.KeyConcepts) > 0 {
			contextParts = append(contextParts, fmt.Sprintf("Key Concepts: %s", strings.Join(opts.SeedGuidance.KeyConcepts, ", ")))
		}
		if len(opts.SeedGuidance.RelatedCategories) > 0 {
			contextParts = append(contextParts, fmt.Sprintf("Related Categories: %s", strings.Join(opts.SeedGuidance.RelatedCategories, ", ")))
		}
	}

	// Add spec context
	if len(opts.SpecContext) > 0 {
		var specParts []string
		for _, seg := range opts.SpecContext {
			specParts = append(specParts, seg.Content)
		}
		contextParts = append(contextParts, fmt.Sprintf("Specification Context:\n%s", strings.Join(specParts, "\n\n")))
	}

	// Construct critique request
	request := fmt.Sprintf(`Review the following rule for quality, clarity, and correctness:

---
%s
---

Evaluate the rule based on:
1. Clarity: Is the rule easy to understand?
2. Specificity: Is it specific enough to be actionable?
3. Correctness: Does it follow best practices?
4. Completeness: Are examples and rationale provided?
5. Consistency: Does it align with the category guidance?

Return a JSON object with:
{
  "outcome": "pass|review|fail",
  "notes": ["observation1", "observation2"],
  "issues": [
    {"severity": "info|warning|error", "message": "...", "suggestion": "..."}
  ]
}`, opts.RuleContent)

	return llm.TargetedRuleOpts{
		Request:       request,
		Context:       strings.Join(contextParts, "\n\n"),
		RelevantRules: []string{},
		SpecSegments:  []string{},
		Model:         "",
		MaxTokens:     4096,
		Temperature:   0.3, // Lower temperature for more consistent critique
	}
}

// parseResponse parses the LLM response into a CritiqueSummary.
func (cs *defaultCritiqueService) parseResponse(response string) (*CritiqueSummary, error) {
	// Try to extract JSON from response
	jsonStr := extractJSON(response)
	if jsonStr == "" {
		return nil, fmt.Errorf("no JSON found in response")
	}

	// Parse JSON
	var raw struct {
		Outcome string `json:"outcome"`
		Notes   []string `json:"notes"`
		Issues  []struct {
			Severity   string `json:"severity"`
			Message    string `json:"message"`
			Suggestion string `json:"suggestion"`
		} `json:"issues"`
	}

	if err := json.Unmarshal([]byte(jsonStr), &raw); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	// Convert to CritiqueSummary
	summary := &CritiqueSummary{
		Outcome: normalizeOutcome(raw.Outcome),
		Notes:   raw.Notes,
		Issues:  make([]CritiqueIssue, len(raw.Issues)),
	}

	for i, issue := range raw.Issues {
		summary.Issues[i] = CritiqueIssue{
			Severity:   normalizeSeverity(issue.Severity),
			Message:    issue.Message,
			Suggestion: issue.Suggestion,
		}
	}

	return summary, nil
}

// createFallbackSummary creates a basic summary when parsing fails.
func (cs *defaultCritiqueService) createFallbackSummary(response string) *CritiqueSummary {
	// Try to extract basic outcome from text
	outcome := "review" // Default to review if unsure

	responseLower := strings.ToLower(response)
	if strings.Contains(responseLower, "pass") || strings.Contains(responseLower, "looks good") {
		outcome = "pass"
	} else if strings.Contains(responseLower, "fail") || strings.Contains(responseLower, "reject") {
		outcome = "fail"
	}

	// Split response into notes
	notes := []string{}
	lines := strings.Split(response, "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" && len(trimmed) > 10 {
			notes = append(notes, trimmed)
			if len(notes) >= 5 {
				break
			}
		}
	}

	return &CritiqueSummary{
		Outcome: outcome,
		Notes:   notes,
		Issues:  []CritiqueIssue{},
	}
}

// extractJSON attempts to extract JSON content from response text.
func extractJSON(text string) string {
	// Find JSON object boundaries
	start := strings.Index(text, "{")
	if start == -1 {
		return ""
	}

	// Find matching closing brace
	depth := 0
	for i := start; i < len(text); i++ {
		switch text[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return text[start : i+1]
			}
		}
	}

	return ""
}

// normalizeOutcome ensures outcome is one of the valid values.
func normalizeOutcome(outcome string) string {
	outcomeLower := strings.ToLower(strings.TrimSpace(outcome))

	switch outcomeLower {
	case "pass", "passed", "ok", "approved":
		return "pass"
	case "fail", "failed", "reject", "rejected":
		return "fail"
	default:
		return "review"
	}
}

// normalizeSeverity ensures severity is one of the valid values.
func normalizeSeverity(severity string) string {
	severityLower := strings.ToLower(strings.TrimSpace(severity))

	switch severityLower {
	case "error", "critical", "high":
		return "error"
	case "warning", "warn", "medium":
		return "warning"
	default:
		return "info"
	}
}

// ShouldRegenerate determines if a rule should be regenerated based on critique.
func ShouldRegenerate(summary *CritiqueSummary) bool {
	if summary.Outcome == "fail" {
		return true
	}

	// Count error-level issues
	errorCount := 0
	for _, issue := range summary.Issues {
		if issue.Severity == "error" {
			errorCount++
		}
	}

	// Regenerate if there are 3+ error issues
	return errorCount >= 3
}

// GetImprovementSuggestions extracts actionable suggestions from critique.
func GetImprovementSuggestions(summary *CritiqueSummary) []string {
	suggestions := make([]string, 0)

	// Add notes as suggestions
	suggestions = append(suggestions, summary.Notes...)

	// Add specific issue suggestions
	for _, issue := range summary.Issues {
		if issue.Suggestion != "" {
			suggestions = append(suggestions, issue.Suggestion)
		}
	}

	return suggestions
}
