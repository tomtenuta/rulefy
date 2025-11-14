package install

import (
	"testing"

	"github.com/niklub/rulefy/internal/domain"
	"github.com/niklub/rulefy/internal/repository/filesystem"
	"go.uber.org/zap"
)

func TestValidateOptions(t *testing.T) {
	t.Parallel()

	logger := zap.NewNop()
	fileRepo := filesystem.NewFileRepository(logger)
	categoryRepo := filesystem.NewCategoryRepository(fileRepo, logger)
	specRepo := filesystem.NewSpecRepository(fileRepo, logger)
	runRepo := filesystem.NewRunRepository(fileRepo, logger, "")

	planner := NewPlanner(categoryRepo, specRepo, fileRepo, runRepo).(*DefaultPlanner)

	tests := []struct {
		name    string
		opts    *PlanOptions
		wantErr bool
	}{
		{
			name: "valid options",
			opts: &PlanOptions{
				CursorRulesPath: "/path/to/.cursorrules",
				RunsBaseDir:     "/path/to/runs",
				Strategy:        StrategyMerge,
			},
			wantErr: false,
		},
		{
			name: "missing cursor rules path",
			opts: &PlanOptions{
				RunsBaseDir: "/path/to/runs",
				Strategy:    StrategyMerge,
			},
			wantErr: true,
		},
		{
			name: "missing runs base dir",
			opts: &PlanOptions{
				CursorRulesPath: "/path/to/.cursorrules",
				Strategy:        StrategyMerge,
			},
			wantErr: true,
		},
		{
			name: "invalid strategy",
			opts: &PlanOptions{
				CursorRulesPath: "/path/to/.cursorrules",
				RunsBaseDir:     "/path/to/runs",
				Strategy:        InstallStrategy("invalid"),
			},
			wantErr: true,
		},
		{
			name: "both charter-only and categories-only",
			opts: &PlanOptions{
				CursorRulesPath: "/path/to/.cursorrules",
				RunsBaseDir:     "/path/to/runs",
				Strategy:        StrategyMerge,
				CharterOnly:     true,
				CategoriesOnly:  true,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := planner.validateOptions(tt.opts)

			if (err != nil) != tt.wantErr {
				t.Errorf("validateOptions() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestShouldIncludeRule(t *testing.T) {
	t.Parallel()

	logger := zap.NewNop()
	fileRepo := filesystem.NewFileRepository(logger)
	categoryRepo := filesystem.NewCategoryRepository(fileRepo, logger)
	specRepo := filesystem.NewSpecRepository(fileRepo, logger)
	runRepo := filesystem.NewRunRepository(fileRepo, logger, "")

	planner := NewPlanner(categoryRepo, specRepo, fileRepo, runRepo).(*DefaultPlanner)

	rule := &domain.CategorizedRule{
		CategoryDefinition: domain.CategoryDefinition{
			ID:    "test-category",
			Group: "core",
		},
	}

	tests := []struct {
		name string
		rule *domain.CategorizedRule
		opts *PlanOptions
		want bool
	}{
		{
			name: "no filters - include all",
			rule: rule,
			opts: &PlanOptions{},
			want: true,
		},
		{
			name: "group filter matches",
			rule: rule,
			opts: &PlanOptions{
				IncludeGroups: []string{"core"},
			},
			want: true,
		},
		{
			name: "group filter does not match",
			rule: rule,
			opts: &PlanOptions{
				IncludeGroups: []string{"domain"},
			},
			want: false,
		},
		{
			name: "category ID filter matches",
			rule: rule,
			opts: &PlanOptions{
				IncludeCategories: []string{"test-category"},
			},
			want: true,
		},
		{
			name: "category ID filter does not match",
			rule: rule,
			opts: &PlanOptions{
				IncludeCategories: []string{"other-category"},
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := planner.shouldIncludeRule(tt.rule, tt.opts)

			if got != tt.want {
				t.Errorf("shouldIncludeRule() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestContainsSection(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		content string
		title   string
		want    bool
	}{
		{
			name:    "contains h1 section",
			content: "# Test Title\n\nContent here",
			title:   "Test Title",
			want:    true,
		},
		{
			name:    "contains h2 section",
			content: "## Test Title\n\nContent here",
			title:   "Test Title",
			want:    true,
		},
		{
			name:    "does not contain section",
			content: "Some content without the title",
			title:   "Test Title",
			want:    false,
		},
		{
			name:    "partial match should not count",
			content: "# Test\n\nContent here",
			title:   "Test Title",
			want:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := containsSection(tt.content, tt.title)

			if got != tt.want {
				t.Errorf("containsSection() = %v, want %v", got, tt.want)
			}
		})
	}
}
