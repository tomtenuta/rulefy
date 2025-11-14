package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/niklub/rulefy/internal/domain"
)

// ModelPricing defines pricing per 1 million tokens for a model.
type ModelPricing struct {
	InputTokenPrice  float64 // Price per input token (e.g., 3e-6 = $3 per 1M tokens)
	OutputTokenPrice float64 // Price per output token
}

// AnthropicPricing contains pricing for Anthropic Claude models as of Feb 2025.
var AnthropicPricing = map[string]ModelPricing{
	"claude-opus-4-20250514": {
		InputTokenPrice:  3e-6,  // $3 per 1M input tokens
		OutputTokenPrice: 15e-6, // $15 per 1M output tokens
	},
	"claude-sonnet-4-20250514": {
		InputTokenPrice:  3e-6,  // $3 per 1M input tokens
		OutputTokenPrice: 15e-6, // $15 per 1M output tokens
	},
	"claude-3-7-sonnet-20250219": {
		InputTokenPrice:  3e-6,  // $3 per 1M input tokens
		OutputTokenPrice: 15e-6, // $15 per 1M output tokens
	},
}

// UsageRecord represents a single LLM API call usage record.
type UsageRecord struct {
	Timestamp    time.Time `json:"timestamp"`
	Model        string    `json:"model"`
	InputTokens  int       `json:"input_tokens"`
	OutputTokens int       `json:"output_tokens"`
	InputCost    float64   `json:"input_cost"`
	OutputCost   float64   `json:"output_cost"`
	TotalCost    float64   `json:"total_cost"`
	RequestID    string    `json:"request_id,omitempty"`
}

// CostTracker tracks token usage and costs for LLM API calls.
// It is thread-safe and can be used to enforce cost ceilings.
type CostTracker struct {
	mu sync.RWMutex

	// Configuration
	costCeiling float64
	pricing     map[string]ModelPricing

	// Metrics
	totalInputTokens  int64
	totalOutputTokens int64
	totalCost         float64
	requestCount      int64

	// Detailed records
	records []UsageRecord
}

// CostTrackerConfig defines configuration for cost tracking.
type CostTrackerConfig struct {
	CostCeiling    float64                 // Maximum allowed cost in dollars
	CustomPricing  map[string]ModelPricing // Optional custom pricing (overrides defaults)
	RecordDetails  bool                    // Whether to store detailed records
	MaxRecords     int                     // Maximum number of records to keep (0 = unlimited)
}

// NewCostTracker creates a new CostTracker with the given configuration.
func NewCostTracker(config CostTrackerConfig) *CostTracker {
	pricing := AnthropicPricing
	if config.CustomPricing != nil {
		pricing = config.CustomPricing
	}

	return &CostTracker{
		costCeiling: config.CostCeiling,
		pricing:     pricing,
		records:     make([]UsageRecord, 0, config.MaxRecords),
	}
}

// TrackUsage records token usage and calculates costs.
// It returns an error if the cost ceiling would be exceeded.
func (ct *CostTracker) TrackUsage(ctx context.Context, model string, inputTokens, outputTokens int) error {
	// Get pricing for the model
	pricing, ok := ct.pricing[model]
	if !ok {
		return fmt.Errorf("unknown model pricing: %s: %w", model, domain.ErrInvalidModel)
	}

	// Calculate costs
	inputCost := float64(inputTokens) * pricing.InputTokenPrice
	outputCost := float64(outputTokens) * pricing.OutputTokenPrice
	totalCost := inputCost + outputCost

	ct.mu.Lock()
	defer ct.mu.Unlock()

	// Check cost ceiling BEFORE adding
	if ct.costCeiling > 0 {
		projectedCost := ct.totalCost + totalCost
		if projectedCost > ct.costCeiling {
			return fmt.Errorf("%w: cost would be $%.4f, ceiling is $%.4f",
				domain.ErrCostCeilingExceeded, projectedCost, ct.costCeiling)
		}
	}

	// Update metrics
	ct.totalInputTokens += int64(inputTokens)
	ct.totalOutputTokens += int64(outputTokens)
	ct.totalCost += totalCost
	ct.requestCount++

	// Store detailed record
	record := UsageRecord{
		Timestamp:    time.Now(),
		Model:        model,
		InputTokens:  inputTokens,
		OutputTokens: outputTokens,
		InputCost:    inputCost,
		OutputCost:   outputCost,
		TotalCost:    totalCost,
	}
	ct.records = append(ct.records, record)

	return nil
}

// EstimateCost estimates the cost for a given token count without tracking it.
// This is useful for pre-request cost checks.
func (ct *CostTracker) EstimateCost(model string, inputTokens, outputTokens int) (float64, error) {
	pricing, ok := ct.pricing[model]
	if !ok {
		return 0, fmt.Errorf("unknown model pricing: %s: %w", model, domain.ErrInvalidModel)
	}

	inputCost := float64(inputTokens) * pricing.InputTokenPrice
	outputCost := float64(outputTokens) * pricing.OutputTokenPrice
	return inputCost + outputCost, nil
}

// CheckCeiling checks if adding a cost would exceed the ceiling.
// It returns an error if the ceiling would be exceeded.
func (ct *CostTracker) CheckCeiling(additionalCost float64) error {
	ct.mu.RLock()
	defer ct.mu.RUnlock()

	if ct.costCeiling > 0 {
		projectedCost := ct.totalCost + additionalCost
		if projectedCost > ct.costCeiling {
			return fmt.Errorf("%w: cost would be $%.4f, ceiling is $%.4f",
				domain.ErrCostCeilingExceeded, projectedCost, ct.costCeiling)
		}
	}

	return nil
}

// GetSummary returns a summary of tracked costs.
func (ct *CostTracker) GetSummary() CostSummary {
	ct.mu.RLock()
	defer ct.mu.RUnlock()

	return CostSummary{
		TotalInputTokens:  ct.totalInputTokens,
		TotalOutputTokens: ct.totalOutputTokens,
		TotalCost:         ct.totalCost,
		RequestCount:      ct.requestCount,
		CostCeiling:       ct.costCeiling,
		RemainingBudget:   ct.costCeiling - ct.totalCost,
	}
}

// CostSummary holds a summary of cost tracking metrics.
type CostSummary struct {
	TotalInputTokens  int64   `json:"total_input_tokens"`
	TotalOutputTokens int64   `json:"total_output_tokens"`
	TotalCost         float64 `json:"total_cost"`
	RequestCount      int64   `json:"request_count"`
	CostCeiling       float64 `json:"cost_ceiling"`
	RemainingBudget   float64 `json:"remaining_budget"`
}

// GetRecords returns all usage records.
func (ct *CostTracker) GetRecords() []UsageRecord {
	ct.mu.RLock()
	defer ct.mu.RUnlock()

	// Return a copy to prevent external modification
	records := make([]UsageRecord, len(ct.records))
	copy(records, ct.records)
	return records
}

// ExportJSON exports the cost summary and records as JSON.
func (ct *CostTracker) ExportJSON() ([]byte, error) {
	ct.mu.RLock()
	defer ct.mu.RUnlock()

	export := struct {
		Summary CostSummary   `json:"summary"`
		Records []UsageRecord `json:"records"`
	}{
		Summary: CostSummary{
			TotalInputTokens:  ct.totalInputTokens,
			TotalOutputTokens: ct.totalOutputTokens,
			TotalCost:         ct.totalCost,
			RequestCount:      ct.requestCount,
			CostCeiling:       ct.costCeiling,
			RemainingBudget:   ct.costCeiling - ct.totalCost,
		},
		Records: ct.records,
	}

	return json.MarshalIndent(export, "", "  ")
}

// Reset resets all cost tracking metrics.
// This should be used sparingly, typically at the start of a new billing period.
func (ct *CostTracker) Reset() {
	ct.mu.Lock()
	defer ct.mu.Unlock()

	ct.totalInputTokens = 0
	ct.totalOutputTokens = 0
	ct.totalCost = 0
	ct.requestCount = 0
	ct.records = ct.records[:0]
}

// SetCeiling updates the cost ceiling.
func (ct *CostTracker) SetCeiling(ceiling float64) {
	ct.mu.Lock()
	defer ct.mu.Unlock()
	ct.costCeiling = ceiling
}
