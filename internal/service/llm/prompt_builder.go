package llm

import (
	"context"
	"fmt"
	"strings"
)

// PromptType represents the type of prompt being built.
type PromptType string

const (
	// PromptTypeCategorization creates category definitions from insights.
	PromptTypeCategorization PromptType = "categorization"
	// PromptTypeSynthesis generates rules from categorized insights.
	PromptTypeSynthesis PromptType = "synthesis"
	// PromptTypeAggregation summarizes aggregated clusters.
	PromptTypeAggregation PromptType = "aggregation"
	// PromptTypeTargeted generates specific rules based on a request.
	PromptTypeTargeted PromptType = "targeted"
	// PromptTypeCritique reviews and validates generated rules.
	PromptTypeCritique PromptType = "critique"
)

// PromptBuilder constructs prompts for different LLM workflows.
type PromptBuilder interface {
	// BuildCategorizationPrompt creates a prompt for categorizing insights.
	BuildCategorizationPrompt(ctx context.Context, opts CategorizationOpts) (MessageRequest, error)

	// BuildSynthesisPrompt creates a prompt for synthesizing rules from categories.
	BuildSynthesisPrompt(ctx context.Context, opts SynthesisOpts) (MessageRequest, error)

	// BuildAggregationPrompt creates a prompt for summarizing aggregated data.
	BuildAggregationPrompt(ctx context.Context, opts AggregationOpts) (MessageRequest, error)

	// BuildTargetedRulePrompt creates a prompt for generating a specific rule.
	BuildTargetedRulePrompt(ctx context.Context, opts TargetedRuleOpts) (MessageRequest, error)

	// BuildCritiquePrompt creates a prompt for critiquing generated rules.
	BuildCritiquePrompt(ctx context.Context, opts CritiqueOpts) (MessageRequest, error)
}

// CategorizationOpts holds options for building categorization prompts.
type CategorizationOpts struct {
	Insights     []string
	ExistingCats []string
	Model        string
	MaxTokens    int
	Temperature  float64
}

// SynthesisOpts holds options for building synthesis prompts.
type SynthesisOpts struct {
	Category     string
	Insights     []string
	Examples     []string
	Model        string
	MaxTokens    int
	Temperature  float64
}

// AggregationOpts holds options for building aggregation prompts.
type AggregationOpts struct {
	Clusters    []string
	Summary     string
	Model       string
	MaxTokens   int
	Temperature float64
}

// TargetedRuleOpts holds options for building targeted rule prompts.
type TargetedRuleOpts struct {
	Request        string
	Context        string
	RelevantRules  []string
	SpecSegments   []string
	Model          string
	MaxTokens      int
	Temperature    float64
}

// CritiqueOpts holds options for building critique prompts.
type CritiqueOpts struct {
	GeneratedRule string
	Requirements  []string
	Context       string
	Model         string
	MaxTokens     int
	Temperature   float64
}

// defaultPromptBuilder implements PromptBuilder with template-based prompts.
type defaultPromptBuilder struct {
	defaultModel       string
	defaultMaxTokens   int
	defaultTemperature float64
}

// NewPromptBuilder creates a new PromptBuilder with default settings.
func NewPromptBuilder(defaultModel string, defaultMaxTokens int, defaultTemperature float64) PromptBuilder {
	return &defaultPromptBuilder{
		defaultModel:       defaultModel,
		defaultMaxTokens:   defaultMaxTokens,
		defaultTemperature: defaultTemperature,
	}
}

// BuildCategorizationPrompt creates a prompt for categorizing insights.
func (pb *defaultPromptBuilder) BuildCategorizationPrompt(ctx context.Context, opts CategorizationOpts) (MessageRequest, error) {
	if err := ctx.Err(); err != nil {
		return MessageRequest{}, fmt.Errorf("context cancelled: %w", err)
	}

	if len(opts.Insights) == 0 {
		return MessageRequest{}, fmt.Errorf("insights cannot be empty")
	}

	systemPrompt := `You are an expert at analyzing code insights and organizing them into meaningful categories.
Your task is to group related insights into categories that represent common themes or patterns.
Each category should have a clear title, description, and list of key concepts.`

	insightsText := strings.Join(opts.Insights, "\n\n")
	existingCatsText := ""
	if len(opts.ExistingCats) > 0 {
		existingCatsText = "\n\nExisting categories:\n" + strings.Join(opts.ExistingCats, "\n")
	}

	userPrompt := fmt.Sprintf(`Please analyze these insights and organize them into categories:

%s%s

Return a JSON array of categories, where each category has:
- "id": a unique identifier (lowercase, hyphenated)
- "title": a descriptive title
- "description": what this category represents
- "keyConcepts": array of key concepts/keywords
- "insightIDs": array of insight indices that belong to this category`, insightsText, existingCatsText)

	return MessageRequest{
		Model:       pb.getModel(opts.Model),
		MaxTokens:   pb.getMaxTokens(opts.MaxTokens),
		Temperature: pb.getTemperature(opts.Temperature),
		System:      systemPrompt,
		Messages: []Message{{
			Role: RoleUser,
			Content: []ContentBlock{{
				Type: "text",
				Text: userPrompt,
			}},
		}},
	}, nil
}

// BuildSynthesisPrompt creates a prompt for synthesizing rules from categories.
func (pb *defaultPromptBuilder) BuildSynthesisPrompt(ctx context.Context, opts SynthesisOpts) (MessageRequest, error) {
	if err := ctx.Err(); err != nil {
		return MessageRequest{}, fmt.Errorf("context cancelled: %w", err)
	}

	if opts.Category == "" {
		return MessageRequest{}, fmt.Errorf("category cannot be empty")
	}

	systemPrompt := `You are an expert at synthesizing coding rules from analyzed insights.
Your task is to generate clear, actionable rules that can be used for code review and validation.
Each rule should be specific, measurable, and include examples.`

	insightsText := strings.Join(opts.Insights, "\n\n")
	examplesText := ""
	if len(opts.Examples) > 0 {
		examplesText = "\n\nExample patterns:\n" + strings.Join(opts.Examples, "\n")
	}

	userPrompt := fmt.Sprintf(`Generate coding rules for the category: %s

Insights:
%s%s

Return a JSON array of rules, where each rule has:
- "id": unique identifier
- "title": short, descriptive title
- "description": what the rule checks
- "rationale": why this rule matters
- "examples": array of example violations and fixes
- "severity": "error", "warning", or "info"`, opts.Category, insightsText, examplesText)

	return MessageRequest{
		Model:       pb.getModel(opts.Model),
		MaxTokens:   pb.getMaxTokens(opts.MaxTokens),
		Temperature: pb.getTemperature(opts.Temperature),
		System:      systemPrompt,
		Messages: []Message{{
			Role: RoleUser,
			Content: []ContentBlock{{
				Type: "text",
				Text: userPrompt,
			}},
		}},
	}, nil
}

// BuildAggregationPrompt creates a prompt for summarizing aggregated data.
func (pb *defaultPromptBuilder) BuildAggregationPrompt(ctx context.Context, opts AggregationOpts) (MessageRequest, error) {
	if err := ctx.Err(); err != nil {
		return MessageRequest{}, fmt.Errorf("context cancelled: %w", err)
	}

	systemPrompt := `You are an expert at aggregating and summarizing code analysis results.
Your task is to create a concise summary that highlights the most important patterns and insights.`

	clustersText := strings.Join(opts.Clusters, "\n\n")

	userPrompt := fmt.Sprintf(`Summarize these clusters of insights:

%s

Existing summary:
%s

Return a JSON object with:
- "keyPatterns": array of most important patterns
- "recommendations": array of high-level recommendations
- "conflicts": any conflicting patterns or rules
- "coverage": areas well-covered and areas needing attention`, clustersText, opts.Summary)

	return MessageRequest{
		Model:       pb.getModel(opts.Model),
		MaxTokens:   pb.getMaxTokens(opts.MaxTokens),
		Temperature: pb.getTemperature(opts.Temperature),
		System:      systemPrompt,
		Messages: []Message{{
			Role: RoleUser,
			Content: []ContentBlock{{
				Type: "text",
				Text: userPrompt,
			}},
		}},
	}, nil
}

// BuildTargetedRulePrompt creates a prompt for generating a specific rule.
func (pb *defaultPromptBuilder) BuildTargetedRulePrompt(ctx context.Context, opts TargetedRuleOpts) (MessageRequest, error) {
	if err := ctx.Err(); err != nil {
		return MessageRequest{}, fmt.Errorf("context cancelled: %w", err)
	}

	if opts.Request == "" {
		return MessageRequest{}, fmt.Errorf("request cannot be empty")
	}

	systemPrompt := `You are an expert at generating targeted coding rules based on specific requirements.
Your task is to create a precise rule that addresses the user's request while maintaining consistency with existing rules.`

	relevantRulesText := ""
	if len(opts.RelevantRules) > 0 {
		relevantRulesText = "\n\nRelevant existing rules:\n" + strings.Join(opts.RelevantRules, "\n")
	}

	specSegmentsText := ""
	if len(opts.SpecSegments) > 0 {
		specSegmentsText = "\n\nRelevant spec segments:\n" + strings.Join(opts.SpecSegments, "\n")
	}

	userPrompt := fmt.Sprintf(`Generate a rule based on this request:
%s

Context:
%s%s%s

Return a JSON object with:
- "id": unique identifier
- "title": descriptive title
- "description": what the rule checks
- "rationale": why this rule is needed
- "implementation": how to implement this check
- "examples": array of examples
- "relatedRules": IDs of related existing rules`, opts.Request, opts.Context, relevantRulesText, specSegmentsText)

	return MessageRequest{
		Model:       pb.getModel(opts.Model),
		MaxTokens:   pb.getMaxTokens(opts.MaxTokens),
		Temperature: pb.getTemperature(opts.Temperature),
		System:      systemPrompt,
		Messages: []Message{{
			Role: RoleUser,
			Content: []ContentBlock{{
				Type: "text",
				Text: userPrompt,
			}},
		}},
	}, nil
}

// BuildCritiquePrompt creates a prompt for critiquing generated rules.
func (pb *defaultPromptBuilder) BuildCritiquePrompt(ctx context.Context, opts CritiqueOpts) (MessageRequest, error) {
	if err := ctx.Err(); err != nil {
		return MessageRequest{}, fmt.Errorf("context cancelled: %w", err)
	}

	if opts.GeneratedRule == "" {
		return MessageRequest{}, fmt.Errorf("generated rule cannot be empty")
	}

	systemPrompt := `You are an expert code rule reviewer.
Your task is to critique generated rules for clarity, completeness, and correctness.
Identify any issues and suggest improvements.`

	requirementsText := ""
	if len(opts.Requirements) > 0 {
		requirementsText = "\n\nRequirements:\n" + strings.Join(opts.Requirements, "\n")
	}

	userPrompt := fmt.Sprintf(`Review this generated rule:

%s

Context:
%s%s

Return a JSON object with:
- "outcome": "pass", "review", or "fail"
- "issues": array of identified issues
- "suggestions": array of improvement suggestions
- "score": overall quality score (0-100)
- "reasoning": explanation of the assessment`, opts.GeneratedRule, opts.Context, requirementsText)

	return MessageRequest{
		Model:       pb.getModel(opts.Model),
		MaxTokens:   pb.getMaxTokens(opts.MaxTokens),
		Temperature: pb.getTemperature(opts.Temperature),
		System:      systemPrompt,
		Messages: []Message{{
			Role: RoleUser,
			Content: []ContentBlock{{
				Type: "text",
				Text: userPrompt,
			}},
		}},
	}, nil
}

// Helper methods to get values with defaults

func (pb *defaultPromptBuilder) getModel(model string) string {
	if model != "" {
		return model
	}
	return pb.defaultModel
}

func (pb *defaultPromptBuilder) getMaxTokens(maxTokens int) int {
	if maxTokens > 0 {
		return maxTokens
	}
	return pb.defaultMaxTokens
}

func (pb *defaultPromptBuilder) getTemperature(temperature float64) float64 {
	if temperature >= 0 && temperature <= 1 {
		return temperature
	}
	return pb.defaultTemperature
}
