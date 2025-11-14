package handler

import (
	"testing"
)

func TestValidateSpecsOptions(t *testing.T) {
	tests := []struct {
		name    string
		opts    SpecsOptions
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid init command",
			opts: SpecsOptions{
				Subcommand: "init",
			},
			wantErr: false,
		},
		{
			name: "valid add command with required fields",
			opts: SpecsOptions{
				Subcommand: "add",
				ID:         "test-segment",
				Title:      "Test Segment",
			},
			wantErr: false,
		},
		{
			name: "valid list command",
			opts: SpecsOptions{
				Subcommand: "list",
			},
			wantErr: false,
		},
		{
			name: "valid show command with ID",
			opts: SpecsOptions{
				Subcommand: "show",
				ID:         "test-segment",
			},
			wantErr: false,
		},
		{
			name: "valid validate command",
			opts: SpecsOptions{
				Subcommand: "validate",
			},
			wantErr: false,
		},
		{
			name: "missing subcommand",
			opts: SpecsOptions{
				Subcommand: "",
			},
			wantErr: true,
			errMsg:  "subcommand is required",
		},
		{
			name: "invalid subcommand",
			opts: SpecsOptions{
				Subcommand: "invalid",
			},
			wantErr: true,
			errMsg:  "invalid subcommand",
		},
		{
			name: "add command missing ID",
			opts: SpecsOptions{
				Subcommand: "add",
				Title:      "Test",
			},
			wantErr: true,
			errMsg:  "segment ID is required",
		},
		{
			name: "add command missing title",
			opts: SpecsOptions{
				Subcommand: "add",
				ID:         "test",
			},
			wantErr: true,
			errMsg:  "segment title is required",
		},
		{
			name: "show command missing ID",
			opts: SpecsOptions{
				Subcommand: "show",
			},
			wantErr: true,
			errMsg:  "segment ID is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateSpecsOptions(&tt.opts)

			if tt.wantErr {
				if err == nil {
					t.Errorf("ValidateSpecsOptions() expected error containing %q, got nil", tt.errMsg)
				} else if tt.errMsg != "" && !contains(err.Error(), tt.errMsg) {
					t.Errorf("ValidateSpecsOptions() error = %q, want error containing %q", err.Error(), tt.errMsg)
				}
			} else {
				if err != nil {
					t.Errorf("ValidateSpecsOptions() unexpected error = %v", err)
				}
			}
		})
	}
}

func TestIsValidSegmentID(t *testing.T) {
	tests := []struct {
		name string
		id   string
		want bool
	}{
		{
			name: "valid lowercase alphanumeric",
			id:   "test123",
			want: true,
		},
		{
			name: "valid with hyphens",
			id:   "test-segment-123",
			want: true,
		},
		{
			name: "valid with underscores",
			id:   "test_segment_123",
			want: true,
		},
		{
			name: "valid mixed",
			id:   "test-segment_123",
			want: true,
		},
		{
			name: "empty string",
			id:   "",
			want: false,
		},
		{
			name: "uppercase letters",
			id:   "TestSegment",
			want: false,
		},
		{
			name: "spaces",
			id:   "test segment",
			want: false,
		},
		{
			name: "special characters",
			id:   "test@segment",
			want: false,
		},
		{
			name: "dots",
			id:   "test.segment",
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isValidSegmentID(tt.id)
			if got != tt.want {
				t.Errorf("isValidSegmentID(%q) = %v, want %v", tt.id, got, tt.want)
			}
		})
	}
}

func TestTruncate(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		maxLen int
		want   string
	}{
		{
			name:   "no truncation needed",
			input:  "short",
			maxLen: 10,
			want:   "short",
		},
		{
			name:   "exact length",
			input:  "exactly10c",
			maxLen: 10,
			want:   "exactly10c",
		},
		{
			name:   "truncate with ellipsis",
			input:  "this is a very long string",
			maxLen: 15,
			want:   "this is a ve...",
		},
		{
			name:   "very short maxLen",
			input:  "test",
			maxLen: 2,
			want:   "te",
		},
		{
			name:   "maxLen exactly 3",
			input:  "testing",
			maxLen: 3,
			want:   "tes",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := truncate(tt.input, tt.maxLen)
			if got != tt.want {
				t.Errorf("truncate(%q, %d) = %q, want %q", tt.input, tt.maxLen, got, tt.want)
			}
			if len(got) > tt.maxLen {
				t.Errorf("truncate(%q, %d) result length %d exceeds maxLen", tt.input, tt.maxLen, len(got))
			}
		})
	}
}

// contains checks if s contains substr
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 || 
		(len(s) > 0 && len(substr) > 0 && stringContains(s, substr)))
}

func stringContains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
