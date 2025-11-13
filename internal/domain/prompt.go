package domain

import (
	"fmt"
	"time"
)

// ContextType represents the type of context provided to the LLM.
type ContextType string

const (
	// ContextTypeChunk indicates context from chunk insights
	ContextTypeChunk ContextType = "chunk"

	// ContextTypeCategory indicates context from category definitions
	ContextTypeCategory ContextType = "category"

	// ContextTypeCluster indicates context from aggregated clusters
	ContextTypeCluster ContextType = "cluster"

	// ContextTypeSpec indicates context from spec segments
	ContextTypeSpec ContextType = "spec"

	// ContextTypeCustom indicates user-provided custom context
	ContextTypeCustom ContextType = "custom"
)

// PromptContext represents the context provided to an LLM for prompt generation.
// This aggregates all relevant information needed for the LLM to generate output.
type PromptContext struct {
	Type             ContextType              `json:"type"`
	ChunkInsights    []*ChunkInsight          `json:"chunkInsights,omitempty"`
	Categories       []*CategoryDefinition    `json:"categories,omitempty"`
	Clusters         []AggregatedCluster      `json:"clusters,omitempty"`
	SpecSegments     []SpecSegment            `json:"specSegments,omitempty"`
	CustomContext    map[string]interface{}   `json:"customContext,omitempty"`
	Instructions     string                   `json:"instructions"`
	TargetFormat     string                   `json:"targetFormat,omitempty"`
}

// Validate ensures the PromptContext has all required fields and valid structure.
func (p *PromptContext) Validate() error {
	// Validate context type
	validTypes := map[ContextType]bool{
		ContextTypeChunk:    true,
		ContextTypeCategory: true,
		ContextTypeCluster:  true,
		ContextTypeSpec:     true,
		ContextTypeCustom:   true,
	}

	if !validTypes[p.Type] {
		return NewValidationError("Type", p.Type, ErrInvalidContextType)
	}

	if p.Instructions == "" {
		return NewValidationError("Instructions", p.Instructions,
			fmt.Errorf("instructions are required"))
	}

	// Validate at least one context source is provided
	hasContext := len(p.ChunkInsights) > 0 ||
		len(p.Categories) > 0 ||
		len(p.Clusters) > 0 ||
		len(p.SpecSegments) > 0 ||
		len(p.CustomContext) > 0

	if !hasContext {
		return NewValidationError("Context", nil, ErrEmptyContextSources)
	}

	// Validate each chunk insight
	for i, chunk := range p.ChunkInsights {
		if chunk != nil {
			if err := chunk.Validate(); err != nil {
				return fmt.Errorf("chunk insight %d validation failed: %w", i, err)
			}
		}
	}

	// Validate each category
	for i, category := range p.Categories {
		if category != nil {
			if err := category.Validate(); err != nil {
				return fmt.Errorf("category %d validation failed: %w", i, err)
			}
		}
	}

	// Validate each cluster
	for i, cluster := range p.Clusters {
		if err := cluster.Validate(); err != nil {
			return fmt.Errorf("cluster %d validation failed: %w", i, err)
		}
	}

	// Validate each spec segment
	for i, segment := range p.SpecSegments {
		if err := segment.Validate(); err != nil {
			return fmt.Errorf("spec segment %d validation failed: %w", i, err)
		}
	}

	return nil
}

// PromptRequest represents a request to generate content via LLM.
type PromptRequest struct {
	RequestID   string        `json:"requestId"`
	Provider    string        `json:"provider"`
	Model       string        `json:"model"`
	Context     PromptContext `json:"context"`
	Temperature float64       `json:"temperature,omitempty"`
	MaxTokens   int           `json:"maxTokens,omitempty"`
	CreatedAt   time.Time     `json:"createdAt"`
}

// Validate ensures the PromptRequest has all required fields.
func (p *PromptRequest) Validate() error {
	if p.RequestID == "" {
		return NewValidationError("RequestID", p.RequestID,
			fmt.Errorf("request ID is required"))
	}

	if p.Provider == "" {
		return NewValidationError("Provider", p.Provider,
			fmt.Errorf("provider is required"))
	}

	if p.Model == "" {
		return NewValidationError("Model", p.Model,
			fmt.Errorf("model is required"))
	}

	// Validate context
	if err := p.Context.Validate(); err != nil {
		return fmt.Errorf("context validation failed: %w", err)
	}

	// Validate temperature if set
	if p.Temperature != 0 && (p.Temperature < 0 || p.Temperature > 2) {
		return NewValidationError("Temperature", p.Temperature,
			fmt.Errorf("temperature must be between 0 and 2"))
	}

	// Validate max tokens if set
	if p.MaxTokens < 0 {
		return NewValidationError("MaxTokens", p.MaxTokens,
			fmt.Errorf("max tokens cannot be negative"))
	}

	if p.CreatedAt.IsZero() {
		return NewValidationError("CreatedAt", p.CreatedAt,
			fmt.Errorf("created timestamp is required"))
	}

	return nil
}

// PromptResponse represents the response from an LLM prompt.
type PromptResponse struct {
	RequestID      string                 `json:"requestId"`
	Content        string                 `json:"content"`
	TokensUsed     int                    `json:"tokensUsed,omitempty"`
	Model          string                 `json:"model"`
	FinishReason   string                 `json:"finishReason,omitempty"`
	CompletedAt    time.Time              `json:"completedAt"`
	Metadata       map[string]interface{} `json:"metadata,omitempty"`
}

// Validate ensures the PromptResponse has all required fields.
func (p *PromptResponse) Validate() error {
	if p.RequestID == "" {
		return NewValidationError("RequestID", p.RequestID,
			fmt.Errorf("request ID is required"))
	}

	if p.Content == "" {
		return NewValidationError("Content", p.Content,
			fmt.Errorf("response content is required"))
	}

	if p.Model == "" {
		return NewValidationError("Model", p.Model,
			fmt.Errorf("model is required"))
	}

	if p.TokensUsed < 0 {
		return NewValidationError("TokensUsed", p.TokensUsed,
			fmt.Errorf("tokens used cannot be negative"))
	}

	if p.CompletedAt.IsZero() {
		return NewValidationError("CompletedAt", p.CompletedAt,
			fmt.Errorf("completed timestamp is required"))
	}

	return nil
}

// PromptResult combines a request and its response for storage and retrieval.
type PromptResult struct {
	Request  PromptRequest  `json:"request"`
	Response PromptResponse `json:"response"`
}

// Validate ensures both request and response are valid.
func (p *PromptResult) Validate() error {
	// Validate request
	if err := p.Request.Validate(); err != nil {
		return fmt.Errorf("request validation failed: %w", err)
	}

	// Validate response
	if err := p.Response.Validate(); err != nil {
		return fmt.Errorf("response validation failed: %w", err)
	}

	// Verify request and response IDs match
	if p.Request.RequestID != p.Response.RequestID {
		return NewValidationError("RequestID", p.Response.RequestID,
			fmt.Errorf("response request ID (%s) does not match request ID (%s)",
				p.Response.RequestID, p.Request.RequestID))
	}

	return nil
}
