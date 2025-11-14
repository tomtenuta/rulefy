package handler

import (
	"testing"

	"github.com/niklub/rulefy/internal/service/targeting"
)

func TestValidateReviewOptions(t *testing.T) {
	tests := []struct {
		name    string
		opts    ReviewOptions
		wantErr bool
		errMsg  string
	}{
		{
			name: "default options (no flags)",
			opts: ReviewOptions{},
			wantErr: false,
		},
		{
			name: "list flag only",
			opts: ReviewOptions{
				List: true,
			},
			wantErr: false,
		},
		{
			name: "show flag only",
			opts: ReviewOptions{
				Show: "run-123",
			},
			wantErr: false,
		},
		{
			name: "run ID only",
			opts: ReviewOptions{
				RunID: "run-456",
			},
			wantErr: false,
		},
		{
			name: "mutually exclusive: list and show",
			opts: ReviewOptions{
				List: true,
				Show: "run-123",
			},
			wantErr: true,
			errMsg: "only one of",
		},
		{
			name: "mutually exclusive: list and run",
			opts: ReviewOptions{
				List: true,
				RunID: "run-123",
			},
			wantErr: true,
			errMsg: "only one of",
		},
		{
			name: "mutually exclusive: show and run",
			opts: ReviewOptions{
				Show: "run-123",
				RunID: "run-456",
			},
			wantErr: true,
			errMsg: "only one of",
		},
		{
			name: "all three specified",
			opts: ReviewOptions{
				List: true,
				Show: "run-123",
				RunID: "run-456",
			},
			wantErr: true,
			errMsg: "only one of",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateReviewOptions(&tt.opts)

			if tt.wantErr {
				if err == nil {
					t.Errorf("ValidateReviewOptions() expected error containing %q, got nil", tt.errMsg)
				} else if tt.errMsg != "" && !contains(err.Error(), tt.errMsg) {
					t.Errorf("ValidateReviewOptions() error = %q, want error containing %q", err.Error(), tt.errMsg)
				}
			} else {
				if err != nil {
					t.Errorf("ValidateReviewOptions() unexpected error = %v", err)
				}
			}
		})
	}
}

func TestCalculateScores(t *testing.T) {
	handler := &ReviewHandler{}

	tests := []struct {
		name           string
		summary        *targeting.CritiqueSummary
		wantMinClarity float64
		wantMaxClarity float64
		wantOutcome    string
	}{
		{
			name: "pass outcome with no issues",
			summary: &targeting.CritiqueSummary{
				Outcome: "pass",
				Issues:  []targeting.CritiqueIssue{},
			},
			wantMinClarity: 0.8,
			wantMaxClarity: 1.0,
			wantOutcome:    "pass",
		},
		{
			name: "fail outcome with errors",
			summary: &targeting.CritiqueSummary{
				Outcome: "fail",
				Issues: []targeting.CritiqueIssue{
					{Severity: "error", Message: "Test error"},
				},
			},
			wantMinClarity: 0.0,
			wantMaxClarity: 0.4,
			wantOutcome:    "fail",
		},
		{
			name: "review outcome with warnings",
			summary: &targeting.CritiqueSummary{
				Outcome: "review",
				Issues: []targeting.CritiqueIssue{
					{Severity: "warning", Message: "Test warning"},
				},
			},
			wantMinClarity: 0.4,
			wantMaxClarity: 0.7,
			wantOutcome:    "review",
		},
		{
			name: "pass with multiple warnings",
			summary: &targeting.CritiqueSummary{
				Outcome: "pass",
				Issues: []targeting.CritiqueIssue{
					{Severity: "warning", Message: "Warning 1"},
					{Severity: "warning", Message: "Warning 2"},
					{Severity: "info", Message: "Info"},
				},
			},
			wantMinClarity: 0.6,
			wantMaxClarity: 1.0,
			wantOutcome:    "pass",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scores := handler.calculateScores(tt.summary)

			// Verify clarity score is in expected range
			if scores.Clarity < tt.wantMinClarity || scores.Clarity > tt.wantMaxClarity {
				t.Errorf("calculateScores() clarity = %v, want between %v and %v",
					scores.Clarity, tt.wantMinClarity, tt.wantMaxClarity)
			}

			// Verify all scores are in valid range [0, 1]
			if scores.Clarity < 0 || scores.Clarity > 1 {
				t.Errorf("calculateScores() clarity = %v, want in range [0, 1]", scores.Clarity)
			}
			if scores.Specificity < 0 || scores.Specificity > 1 {
				t.Errorf("calculateScores() specificity = %v, want in range [0, 1]", scores.Specificity)
			}
			if scores.Actionability < 0 || scores.Actionability > 1 {
				t.Errorf("calculateScores() actionability = %v, want in range [0, 1]", scores.Actionability)
			}
			if scores.Overall < 0 || scores.Overall > 1 {
				t.Errorf("calculateScores() overall = %v, want in range [0, 1]", scores.Overall)
			}

			// Verify overall is average of other scores
			expectedOverall := (scores.Clarity + scores.Specificity + scores.Actionability) / 3.0
			if abs(scores.Overall-expectedOverall) > 0.01 {
				t.Errorf("calculateScores() overall = %v, want %v (average of other scores)",
					scores.Overall, expectedOverall)
			}
		})
	}
}

func TestExtractTopIssues(t *testing.T) {
	handler := &ReviewHandler{}

	tests := []struct {
		name        string
		reviews     []RuleReview
		wantCount   int
		wantContain string
	}{
		{
			name:      "no reviews",
			reviews:   []RuleReview{},
			wantCount: 0,
		},
		{
			name: "single review with issues",
			reviews: []RuleReview{
				{
					Issues: []targeting.CritiqueIssue{
						{Severity: "error", Message: "Missing examples"},
						{Severity: "warning", Message: "Unclear language"},
					},
				},
			},
			wantCount:   2,
			wantContain: "Missing examples",
		},
		{
			name: "multiple reviews with duplicate issues",
			reviews: []RuleReview{
				{
					Issues: []targeting.CritiqueIssue{
						{Severity: "error", Message: "Missing examples"},
						{Severity: "warning", Message: "Too vague"},
					},
				},
				{
					Issues: []targeting.CritiqueIssue{
						{Severity: "error", Message: "Missing examples"},
						{Severity: "info", Message: "Consider adding more context"},
					},
				},
			},
			wantCount:   2,
			wantContain: "Missing examples (×2)",
		},
		{
			name: "info issues not included",
			reviews: []RuleReview{
				{
					Issues: []targeting.CritiqueIssue{
						{Severity: "info", Message: "Just information"},
					},
				},
			},
			wantCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			issues := handler.extractTopIssues(tt.reviews)

			if len(issues) != tt.wantCount {
				t.Errorf("extractTopIssues() returned %d issues, want %d", len(issues), tt.wantCount)
			}

			if tt.wantContain != "" {
				found := false
				for _, issue := range issues {
					if contains(issue, tt.wantContain) {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("extractTopIssues() issues don't contain %q, got %v", tt.wantContain, issues)
				}
			}
		})
	}
}

func TestGenerateRecommendations(t *testing.T) {
	handler := &ReviewHandler{}

	tests := []struct {
		name        string
		results     *ReviewResults
		wantMin     int
		wantContain string
	}{
		{
			name: "low clarity score",
			results: &ReviewResults{
				TotalReviewed: 10,
				AverageScores: ScoreMetrics{
					Clarity:       0.5,
					Specificity:   0.8,
					Actionability: 0.8,
				},
				PerRuleResults: []RuleReview{},
			},
			wantMin:     1,
			wantContain: "clarity",
		},
		{
			name: "low specificity score",
			results: &ReviewResults{
				TotalReviewed: 10,
				AverageScores: ScoreMetrics{
					Clarity:       0.8,
					Specificity:   0.4,
					Actionability: 0.8,
				},
				PerRuleResults: []RuleReview{},
			},
			wantMin:     1,
			wantContain: "specificity",
		},
		{
			name: "high failure rate",
			results: &ReviewResults{
				TotalReviewed: 10,
				AverageScores: ScoreMetrics{
					Clarity:       0.7,
					Specificity:   0.7,
					Actionability: 0.7,
				},
				PerRuleResults: []RuleReview{
					{Outcome: "fail"},
					{Outcome: "fail"},
					{Outcome: "fail"},
					{Outcome: "pass"},
				},
			},
			wantMin:     1,
			wantContain: "Review failed rules",
		},
		{
			name: "good scores",
			results: &ReviewResults{
				TotalReviewed: 10,
				AverageScores: ScoreMetrics{
					Clarity:       0.8,
					Specificity:   0.8,
					Actionability: 0.8,
				},
				PerRuleResults: []RuleReview{
					{Outcome: "pass"},
					{Outcome: "pass"},
				},
			},
			wantMin:     1,
			wantContain: "performing well",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recommendations := handler.generateRecommendations(tt.results)

			if len(recommendations) < tt.wantMin {
				t.Errorf("generateRecommendations() returned %d recommendations, want at least %d",
					len(recommendations), tt.wantMin)
			}

			if tt.wantContain != "" {
				found := false
				for _, rec := range recommendations {
					if contains(rec, tt.wantContain) {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("generateRecommendations() doesn't contain %q, got %v",
						tt.wantContain, recommendations)
				}
			}
		})
	}
}

// abs returns absolute value of float64
func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
