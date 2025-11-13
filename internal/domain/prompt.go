package domain

import "time"

// TODO: Complete implementation in Phase 1 finalization
// This file contains skeleton types for prompt context and result domain models.
// Full validation logic and methods will be implemented when prompt
// service implementation begins.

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
// TODO: Implement full validation logic
func (p *PromptContext) Validate() error {
	// Placeholder - implement validation:
	// - Type must be valid ContextType
	// - Instructions cannot be empty
	// - At least one context source must be provided
	// - All provided chunks/categories/clusters must be valid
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
// TODO: Implement full validation logic
func (p *PromptRequest) Validate() error {
	// Placeholder - implement validation:
	// - RequestID cannot be empty
	// - Provider cannot be empty
	// - Model cannot be empty
	// - Context must be valid
	// - Temperature must be between 0 and 2 (if set)
	// - MaxTokens must be positive (if set)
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
// TODO: Implement full validation logic
func (p *PromptResponse) Validate() error {
	// Placeholder - implement validation:
	// - RequestID cannot be empty
	// - Content cannot be empty
	// - Model cannot be empty
	return nil
}

// PromptResult combines a request and its response for storage and retrieval.
type PromptResult struct {
	Request  PromptRequest  `json:"request"`
	Response PromptResponse `json:"response"`
}

// Validate ensures both request and response are valid.
// TODO: Implement full validation logic
func (p *PromptResult) Validate() error {
	// Placeholder - implement validation:
	// - Request must be valid
	// - Response must be valid
	// - Request and response IDs must match
	return nil
}
