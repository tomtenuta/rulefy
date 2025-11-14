package llm

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/niklub/rulefy/internal/domain"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// MockAnthropicClient is a mock implementation of AnthropicClient for testing.
type MockAnthropicClient struct {
	CreateMessageFunc func(ctx context.Context, req MessageRequest) (*MessageResponse, error)
	StreamMessageFunc func(ctx context.Context, req MessageRequest) (<-chan StreamEvent, error)
}

// CreateMessage implements AnthropicClient.
func (m *MockAnthropicClient) CreateMessage(ctx context.Context, req MessageRequest) (*MessageResponse, error) {
	if m.CreateMessageFunc != nil {
		return m.CreateMessageFunc(ctx, req)
	}
	return &MessageResponse{
		ID:   "msg_test",
		Type: "message",
		Role: RoleAssistant,
		Content: []ContentBlock{{
			Type: "text",
			Text: "Test response",
		}},
		Model:      req.Model,
		StopReason: "end_turn",
		Usage: Usage{
			InputTokens:  100,
			OutputTokens: 50,
		},
	}, nil
}

// StreamMessage implements AnthropicClient.
func (m *MockAnthropicClient) StreamMessage(ctx context.Context, req MessageRequest) (<-chan StreamEvent, error) {
	if m.StreamMessageFunc != nil {
		return m.StreamMessageFunc(ctx, req)
	}
	ch := make(chan StreamEvent, 1)
	close(ch)
	return ch, nil
}

func TestValidateMessageRequest(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		req     MessageRequest
		wantErr error
	}{
		{
			name: "valid request",
			req: MessageRequest{
				Model:       "claude-opus-4-20250514",
				MaxTokens:   1000,
				Temperature: 0.7,
				Messages: []Message{{
					Role: RoleUser,
					Content: []ContentBlock{{
						Type: "text",
						Text: "Hello",
					}},
				}},
			},
			wantErr: nil,
		},
		{
			name: "missing model",
			req: MessageRequest{
				MaxTokens:   1000,
				Temperature: 0.7,
				Messages: []Message{{
					Role: RoleUser,
					Content: []ContentBlock{{
						Type: "text",
						Text: "Hello",
					}},
				}},
			},
			wantErr: domain.ErrInvalidModel,
		},
		{
			name: "invalid max tokens",
			req: MessageRequest{
				Model:       "claude-opus-4-20250514",
				MaxTokens:   0,
				Temperature: 0.7,
				Messages: []Message{{
					Role: RoleUser,
					Content: []ContentBlock{{
						Type: "text",
						Text: "Hello",
					}},
				}},
			},
			wantErr: domain.ErrInvalidPrompt,
		},
		{
			name: "invalid temperature - too low",
			req: MessageRequest{
				Model:       "claude-opus-4-20250514",
				MaxTokens:   1000,
				Temperature: -0.1,
				Messages: []Message{{
					Role: RoleUser,
					Content: []ContentBlock{{
						Type: "text",
						Text: "Hello",
					}},
				}},
			},
			wantErr: domain.ErrInvalidPrompt,
		},
		{
			name: "invalid temperature - too high",
			req: MessageRequest{
				Model:       "claude-opus-4-20250514",
				MaxTokens:   1000,
				Temperature: 1.1,
				Messages: []Message{{
					Role: RoleUser,
					Content: []ContentBlock{{
						Type: "text",
						Text: "Hello",
					}},
				}},
			},
			wantErr: domain.ErrInvalidPrompt,
		},
		{
			name: "empty messages",
			req: MessageRequest{
				Model:       "claude-opus-4-20250514",
				MaxTokens:   1000,
				Temperature: 0.7,
				Messages:    []Message{},
			},
			wantErr: domain.ErrInvalidPrompt,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := validateMessageRequest(tt.req)

			if tt.wantErr != nil {
				require.Error(t, err)
				assert.ErrorIs(t, err, tt.wantErr)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestMockAnthropicClient_CreateMessage(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		req     MessageRequest
		mockFn  func(ctx context.Context, req MessageRequest) (*MessageResponse, error)
		want    *MessageResponse
		wantErr bool
	}{
		{
			name: "successful request",
			req: MessageRequest{
				Model:       "claude-opus-4-20250514",
				MaxTokens:   1000,
				Temperature: 0.7,
				Messages: []Message{{
					Role: RoleUser,
					Content: []ContentBlock{{
						Type: "text",
						Text: "Hello",
					}},
				}},
			},
			mockFn: nil, // Use default mock behavior
			want: &MessageResponse{
				ID:   "msg_test",
				Type: "message",
				Role: RoleAssistant,
				Content: []ContentBlock{{
					Type: "text",
					Text: "Test response",
				}},
				Model:      "claude-opus-4-20250514",
				StopReason: "end_turn",
				Usage: Usage{
					InputTokens:  100,
					OutputTokens: 50,
				},
			},
			wantErr: false,
		},
		{
			name: "rate limit error",
			req: MessageRequest{
				Model:       "claude-opus-4-20250514",
				MaxTokens:   1000,
				Temperature: 0.7,
				Messages: []Message{{
					Role: RoleUser,
					Content: []ContentBlock{{
						Type: "text",
						Text: "Hello",
					}},
				}},
			},
			mockFn: func(ctx context.Context, req MessageRequest) (*MessageResponse, error) {
				return nil, domain.ErrRateLimitExceeded
			},
			want:    nil,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mock := &MockAnthropicClient{
				CreateMessageFunc: tt.mockFn,
			}

			ctx := context.Background()
			got, err := mock.CreateMessage(ctx, tt.req)

			if tt.wantErr {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.want.ID, got.ID)
			assert.Equal(t, tt.want.Model, got.Model)
			assert.Equal(t, tt.want.Usage.InputTokens, got.Usage.InputTokens)
			assert.Equal(t, tt.want.Usage.OutputTokens, got.Usage.OutputTokens)
		})
	}
}

func TestMessageResponse_GetText(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		resp MessageResponse
		want string
	}{
		{
			name: "single text block",
			resp: MessageResponse{
				Content: []ContentBlock{{
					Type: "text",
					Text: "Hello, world!",
				}},
			},
			want: "Hello, world!",
		},
		{
			name: "multiple text blocks",
			resp: MessageResponse{
				Content: []ContentBlock{
					{
						Type: "text",
						Text: "Hello, ",
					},
					{
						Type: "text",
						Text: "world!",
					},
				},
			},
			want: "Hello, world!",
		},
		{
			name: "empty content",
			resp: MessageResponse{
				Content: []ContentBlock{},
			},
			want: "",
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := tt.resp.GetText()
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestClassifyAnthropicError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		err     error
		wantErr error
	}{
		{
			name:    "nil error",
			err:     nil,
			wantErr: nil,
		},
		{
			name:    "rate limit error",
			err:     errors.New("rate_limit exceeded"),
			wantErr: domain.ErrRateLimitExceeded,
		},
		{
			name:    "invalid request error",
			err:     errors.New("invalid_request: bad format"),
			wantErr: domain.ErrInvalidPrompt,
		},
		{
			name:    "timeout error",
			err:     errors.New("request timeout"),
			wantErr: domain.ErrLLMTimeout,
		},
		{
			name:    "generic error",
			err:     errors.New("something went wrong"),
			wantErr: domain.ErrLLMAPIError,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := classifyAnthropicError(tt.err)

			if tt.wantErr == nil {
				assert.NoError(t, got)
			} else {
				require.Error(t, got)
				assert.ErrorIs(t, got, tt.wantErr)
			}
		})
	}
}

func TestNewAnthropicClient_Validation(t *testing.T) {
	t.Parallel()

	logger := zerolog.Nop()

	tests := []struct {
		name    string
		cfg     AnthropicClientConfig
		wantErr bool
	}{
		{
			name: "valid config",
			cfg: AnthropicClientConfig{
				APIKey:  "test-key",
				Timeout: 30 * time.Second,
				Logger:  logger,
			},
			wantErr: false,
		},
		{
			name: "missing API key",
			cfg: AnthropicClientConfig{
				Timeout: 30 * time.Second,
				Logger:  logger,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			client, err := NewAnthropicClient(tt.cfg)

			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, client)
			} else {
				require.NoError(t, err)
				assert.NotNil(t, client)
			}
		})
	}
}

func TestMockAnthropicClient_ContextCancellation(t *testing.T) {
	t.Parallel()

	mock := &MockAnthropicClient{
		CreateMessageFunc: func(ctx context.Context, req MessageRequest) (*MessageResponse, error) {
			// Simulate slow operation
			select {
			case <-ctx.Done():
				return nil, fmt.Errorf("context cancelled: %w", ctx.Err())
			case <-time.After(100 * time.Millisecond):
				return &MessageResponse{ID: "msg_test"}, nil
			}
		},
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	req := MessageRequest{
		Model:     "claude-opus-4-20250514",
		MaxTokens: 1000,
		Messages: []Message{{
			Role: RoleUser,
			Content: []ContentBlock{{
				Type: "text",
				Text: "Hello",
			}},
		}},
	}

	_, err := mock.CreateMessage(ctx, req)
	require.Error(t, err)
	assert.ErrorIs(t, err, context.Canceled)
}
