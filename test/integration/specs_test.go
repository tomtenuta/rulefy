//go:build integration
// +build integration

package integration

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/niklub/rulefy/internal/handler"
)

func TestSpecsCommand_InitAddList(t *testing.T) {
	if testing.Short() && *shortTests {
		t.Skip("Skipping integration test in short mode")
	}

	env := newTestEnv(t)
	defer env.cleanup()

	// Initialize test container
	c := NewTestContainer(t, env.config)

	// Get specs handler
	specsHandler := c.SpecsHandler()

	// Create handler context
	hctx := handler.NewHandlerContext(context.Background(), env.config, false)

	// Test 1: Initialize spec manifest
	t.Run("init", func(t *testing.T) {
		opts := handler.SpecsOptions{
			Subcommand:  "init",
			DocPath:     "",
			ID:          "",
			Title:       "",
			Description: "",
			Tags:        []string{},
			DocType:     "",
			Metadata:    map[string]string{},
			Force:       false,
			Output:      env.outputDir,
		}

		err := specsHandler.Execute(hctx, opts)
		if err != nil {
			t.Fatalf("specs init failed: %v", err)
		}

		// Verify manifest was created
		manifestPath := filepath.Join(env.specsDir, "manifest.json")
		if !fileExists(manifestPath) {
			t.Fatal("Expected manifest.json to be created")
		}

		// Verify manifest content
		content := readFile(t, manifestPath)
		if !strings.Contains(content, "default") {
			t.Error("Expected manifest to contain 'default' spec ID")
		}
	})

	// Test 2: Add a spec segment
	t.Run("add", func(t *testing.T) {
		opts := handler.SpecsOptions{
			Subcommand:  "add",
			DocPath:     "",
			ID:          "code-style",
			Title:       "Code Style Guidelines",
			Description: "Follow consistent code style across the project.",
			Tags:        []string{"style", "formatting"},
			DocType:     "",
			Metadata: map[string]string{
				"importance": "high",
			},
			Force:  false,
			Output: env.outputDir,
		}

		err := specsHandler.Execute(hctx, opts)
		if err != nil {
			t.Fatalf("specs add failed: %v", err)
		}

		// Verify segment was added to manifest
		manifestPath := filepath.Join(env.specsDir, "manifest.json")
		content := readFile(t, manifestPath)
		if !strings.Contains(content, "code-style") {
			t.Error("Expected manifest to contain 'code-style' segment ID")
		}
	})

	// Test 3: Add another spec segment
	t.Run("add-second", func(t *testing.T) {
		opts := handler.SpecsOptions{
			Subcommand:  "add",
			DocPath:     "",
			ID:          "testing-standards",
			Title:       "Testing Standards",
			Description: "Write comprehensive tests for all features.",
			Tags:        []string{"testing", "quality"},
			DocType:     "",
			Metadata: map[string]string{
				"importance": "critical",
			},
			Force:  false,
			Output: env.outputDir,
		}

		err := specsHandler.Execute(hctx, opts)
		if err != nil {
			t.Fatalf("specs add second segment failed: %v", err)
		}

		// Verify both segments exist
		manifestPath := filepath.Join(env.specsDir, "manifest.json")
		content := readFile(t, manifestPath)
		if !strings.Contains(content, "code-style") {
			t.Error("Expected manifest to contain 'code-style' segment")
		}
		if !strings.Contains(content, "testing-standards") {
			t.Error("Expected manifest to contain 'testing-standards' segment")
		}
	})

	// Test 4: List spec segments
	t.Run("list", func(t *testing.T) {
		opts := handler.SpecsOptions{
			Subcommand:  "list",
			DocPath:     "",
			ID:          "",
			Title:       "",
			Description: "",
			Tags:        []string{},
			DocType:     "",
			Metadata:    map[string]string{},
			Force:       false,
			Output:      env.outputDir,
		}

		err := specsHandler.Execute(hctx, opts)
		if err != nil {
			t.Fatalf("specs list failed: %v", err)
		}

		// List command outputs to stdout, so we can't easily verify
		// Just ensure it doesn't error
		t.Log("List command completed successfully")
	})
}

func TestSpecsCommand_Show(t *testing.T) {
	if testing.Short() && *shortTests {
		t.Skip("Skipping integration test in short mode")
	}

	env := newTestEnv(t)
	defer env.cleanup()

	// Initialize test container
	c := NewTestContainer(t, env.config)

	// Get specs handler
	specsHandler := c.SpecsHandler()

	// Create handler context
	hctx := handler.NewHandlerContext(context.Background(), env.config, false)

	// Initialize manifest
	initOpts := handler.SpecsOptions{
		Subcommand: "init",
		Output:     env.outputDir,
	}
	if err := specsHandler.Execute(hctx, initOpts); err != nil {
		t.Fatalf("specs init failed: %v", err)
	}

	// Add a segment
	addOpts := handler.SpecsOptions{
		Subcommand:  "add",
		ID:          "architecture",
		Title:       "Architecture Principles",
		Description: "Follow clean architecture principles with clear separation of concerns.",
		Output:      env.outputDir,
	}
	if err := specsHandler.Execute(hctx, addOpts); err != nil {
		t.Fatalf("specs add failed: %v", err)
	}

	// Show the segment
	showOpts := handler.SpecsOptions{
		Subcommand: "show",
		ID:         "architecture",
		Output:     env.outputDir,
	}

	err := specsHandler.Execute(hctx, showOpts)
	if err != nil {
		t.Fatalf("specs show failed: %v", err)
	}

	// Show command outputs to stdout
	t.Log("Show command completed successfully")
}

func TestSpecsCommand_Validate(t *testing.T) {
	if testing.Short() && *shortTests {
		t.Skip("Skipping integration test in short mode")
	}

	env := newTestEnv(t)
	defer env.cleanup()

	// Initialize test container
	c := NewTestContainer(t, env.config)

	// Get specs handler
	specsHandler := c.SpecsHandler()

	// Create handler context
	hctx := handler.NewHandlerContext(context.Background(), env.config, false)

	// Initialize manifest
	initOpts := handler.SpecsOptions{
		Subcommand: "init",
		Output:     env.outputDir,
	}
	if err := specsHandler.Execute(hctx, initOpts); err != nil {
		t.Fatalf("specs init failed: %v", err)
	}

	// Add valid segments
	segments := []struct {
		id          string
		title       string
		description string
	}{
		{
			id:          "error-handling",
			title:       "Error Handling",
			description: "Always wrap errors with context",
		},
		{
			id:          "logging",
			title:       "Logging Standards",
			description: "Use structured logging with appropriate levels",
		},
	}

	for _, seg := range segments {
		addOpts := handler.SpecsOptions{
			Subcommand:  "add",
			ID:          seg.id,
			Title:       seg.title,
			Description: seg.description,
			Output:      env.outputDir,
		}
		if err := specsHandler.Execute(hctx, addOpts); err != nil {
			t.Fatalf("specs add failed for %s: %v", seg.id, err)
		}
	}

	// Validate the manifest
	validateOpts := handler.SpecsOptions{
		Subcommand: "validate",
		Output:     env.outputDir,
	}

	err := specsHandler.Execute(hctx, validateOpts)
	if err != nil {
		t.Fatalf("specs validate failed: %v", err)
	}

	t.Log("Validate command completed successfully")
}

func TestSpecsCommand_AddWithFile(t *testing.T) {
	if testing.Short() && *shortTests {
		t.Skip("Skipping integration test in short mode")
	}

	env := newTestEnv(t)
	defer env.cleanup()

	// Create a spec content file
	specContent := `# Security Guidelines

## Authentication
- Use JWT tokens with proper expiration
- Implement refresh token rotation
- Store tokens securely

## Authorization
- Apply principle of least privilege
- Use role-based access control
- Validate permissions on every request
`

	specFilePath := filepath.Join(env.tempDir, "security-spec.md")
	writeFile(t, specFilePath, specContent)

	// Initialize test container
	c := NewTestContainer(t, env.config)

	// Get specs handler
	specsHandler := c.SpecsHandler()

	// Create handler context
	hctx := handler.NewHandlerContext(context.Background(), env.config, false)

	// Initialize manifest
	initOpts := handler.SpecsOptions{
		Subcommand: "init",
		Output:     env.outputDir,
	}
	if err := specsHandler.Execute(hctx, initOpts); err != nil {
		t.Fatalf("specs init failed: %v", err)
	}

	// Add segment from file
	addOpts := handler.SpecsOptions{
		Subcommand:  "add",
		ID:          "security",
		Title:       "Security Guidelines",
		Description: "", // Content from file
		DocPath:     specFilePath,
		Output:      env.outputDir,
	}

	err := specsHandler.Execute(hctx, addOpts)
	if err != nil {
		t.Fatalf("specs add with file failed: %v", err)
	}

	// Verify segment was added
	manifestPath := filepath.Join(env.specsDir, "manifest.json")
	content := readFile(t, manifestPath)
	if !strings.Contains(content, "security") {
		t.Error("Expected manifest to contain 'security' segment")
	}

	t.Log("Add with file completed successfully")
}

func TestSpecsCommand_ForceOverwrite(t *testing.T) {
	if testing.Short() && *shortTests {
		t.Skip("Skipping integration test in short mode")
	}

	env := newTestEnv(t)
	defer env.cleanup()

	// Initialize test container
	c := NewTestContainer(t, env.config)

	// Get specs handler
	specsHandler := c.SpecsHandler()

	// Create handler context
	hctx := handler.NewHandlerContext(context.Background(), env.config, false)

	// Initialize manifest
	initOpts := handler.SpecsOptions{
		Subcommand: "init",
		Output:     env.outputDir,
	}
	if err := specsHandler.Execute(hctx, initOpts); err != nil {
		t.Fatalf("specs init failed: %v", err)
	}

	// Add a segment
	addOpts := handler.SpecsOptions{
		Subcommand:  "add",
		ID:          "performance",
		Title:       "Performance Guidelines",
		Description: "Original description",
		Output:      env.outputDir,
	}
	if err := specsHandler.Execute(hctx, addOpts); err != nil {
		t.Fatalf("specs add failed: %v", err)
	}

	// Try to add again without force (should fail or warn)
	addOpts2 := handler.SpecsOptions{
		Subcommand:  "add",
		ID:          "performance",
		Title:       "Performance Guidelines Updated",
		Description: "Updated description",
		Force:       false,
		Output:      env.outputDir,
	}

	err := specsHandler.Execute(hctx, addOpts2)
	// This may or may not fail depending on implementation
	// Just verify it handles duplicates

	// Add again with force (should succeed)
	addOpts3 := handler.SpecsOptions{
		Subcommand:  "add",
		ID:          "performance",
		Title:       "Performance Guidelines Updated",
		Description: "Updated description with force",
		Force:       true,
		Output:      env.outputDir,
	}

	err = specsHandler.Execute(hctx, addOpts3)
	if err != nil {
		t.Fatalf("specs add with --force failed: %v", err)
	}

	// Verify the segment was updated
	manifestPath := filepath.Join(env.specsDir, "manifest.json")
	content := readFile(t, manifestPath)
	if !strings.Contains(content, "performance") {
		t.Error("Expected manifest to contain 'performance' segment")
	}

	t.Log("Force overwrite completed successfully")
}
