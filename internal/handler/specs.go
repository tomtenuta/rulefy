package handler

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/fatih/color"
	"github.com/niklub/rulefy/internal/domain"
	"github.com/niklub/rulefy/internal/repository/filesystem"
)

// SpecsHandler manages specification manifests for rule generation guidance.
type SpecsHandler struct {
	specRepo *filesystem.SpecRepository
	fileRepo *filesystem.FileRepository
}

// NewSpecsHandler creates a new specs handler.
func NewSpecsHandler(
	specRepo *filesystem.SpecRepository,
	fileRepo *filesystem.FileRepository,
) *SpecsHandler {
	return &SpecsHandler{
		specRepo: specRepo,
		fileRepo: fileRepo,
	}
}

// Execute runs the specs command.
func (h *SpecsHandler) Execute(hctx *HandlerContext, opts SpecsOptions) error {
	reporter := hctx.Reporter

	// Validate options
	if err := ValidateSpecsOptions(&opts); err != nil {
		return fmt.Errorf("invalid options: %w", err)
	}

	// Route to appropriate subcommand handler
	switch opts.Subcommand {
	case "init":
		return h.handleInit(hctx, opts)
	case "add":
		return h.handleAdd(hctx, opts)
	case "list":
		return h.handleList(hctx, opts)
	case "show":
		return h.handleShow(hctx, opts)
	case "validate":
		return h.handleValidate(hctx, opts)
	default:
		reporter.Fail(fmt.Errorf("unknown subcommand: %s", opts.Subcommand))
		return fmt.Errorf("unknown subcommand: %s", opts.Subcommand)
	}
}

// handleInit creates initial spec manifest.
func (h *SpecsHandler) handleInit(hctx *HandlerContext, opts SpecsOptions) error {
	reporter := hctx.Reporter
	ctx := hctx.Ctx

	PrintBanner(reporter, "Initializing specification manifest")

	// Determine spec directory
	specDir := filepath.Join(hctx.Config.OutputDir, "specs")
	manifestPath := filepath.Join(specDir, "manifest.json")

	// Check if manifest exists
	exists, err := h.fileRepo.Exists(ctx, manifestPath)
	if err != nil {
		reporter.Fail(err)
		return fmt.Errorf("checking manifest: %w", err)
	}

	if exists && !opts.Force {
		reporter.Warning("Manifest already exists. Use --force to overwrite.")
		return fmt.Errorf("manifest already exists at %s", manifestPath)
	}

	reporter.Start("Creating specification manifest")

	// Create default manifest
	now := time.Now()
	manifest := &domain.SpecManifest{
		SpecID:      "default",
		Title:       "Default Specification",
		Description: "Default specification for rule generation",
		Version:     "1.0.0",
		Author:      "",
		Tags:        []string{},
		CreatedAt:   now,
		UpdatedAt:   now,
		SegmentIDs:  []string{},
	}

	// Create empty segments list
	segments := []domain.SpecSegment{}

	// Register the spec
	if err := h.specRepo.Register(ctx, manifest, segments, specDir); err != nil {
		reporter.Fail(err)
		return fmt.Errorf("registering spec: %w", err)
	}

	reporter.Complete(fmt.Sprintf("Manifest created: %s", manifestPath))
	reporter.Info(fmt.Sprintf("Spec ID: %s", manifest.SpecID))
	reporter.Info(fmt.Sprintf("Version: %s", manifest.Version))

	return nil
}

// handleAdd adds a new spec segment.
func (h *SpecsHandler) handleAdd(hctx *HandlerContext, opts SpecsOptions) error {
	reporter := hctx.Reporter
	ctx := hctx.Ctx

	PrintBanner(reporter, "Adding specification segment")

	// Validate required fields
	if opts.ID == "" {
		return fmt.Errorf("segment ID is required (--id)")
	}
	if opts.Title == "" {
		return fmt.Errorf("segment title is required (--title)")
	}

	// Validate segment ID format
	if !isValidSegmentID(opts.ID) {
		return fmt.Errorf("invalid segment ID format: must be lowercase alphanumeric with hyphens")
	}

	// Determine spec directory
	specDir := filepath.Join(hctx.Config.OutputDir, "specs")

	reporter.Start("Loading existing manifest")

	// Load existing manifest
	manifest, segments, err := h.specRepo.Load(ctx, "default", specDir)
	if err != nil {
		reporter.Fail(err)
		return fmt.Errorf("loading manifest: %w (hint: run 'specs init' first)", err)
	}

	// Check for duplicate segment ID
	for _, seg := range segments {
		if seg.SegmentID == opts.ID {
			reporter.Warning(fmt.Sprintf("Segment with ID '%s' already exists", opts.ID))
			if !opts.Force {
				return fmt.Errorf("segment already exists (use --force to overwrite)")
			}
		}
	}

	reporter.Start("Creating segment")

	// Read content from file if specified
	content := opts.Description
	if opts.DocPath != "" {
		data, err := h.fileRepo.ReadFile(ctx, opts.DocPath)
		if err != nil {
			reporter.Fail(err)
			return fmt.Errorf("reading content file: %w", err)
		}
		content = string(data)
	}

	// Create new segment
	newSegment := domain.SpecSegment{
		SegmentID:   opts.ID,
		Title:       opts.Title,
		Content:     content,
		Order:       len(segments),
		Variables:   opts.Metadata,
		Conditional: false,
	}

	// Validate segment
	if err := newSegment.Validate(); err != nil {
		reporter.Fail(err)
		return fmt.Errorf("segment validation failed: %w", err)
	}

	// Add or update segment
	updated := false
	for i, seg := range segments {
		if seg.SegmentID == opts.ID {
			segments[i] = newSegment
			updated = true
			break
		}
	}
	if !updated {
		segments = append(segments, newSegment)
		manifest.SegmentIDs = append(manifest.SegmentIDs, opts.ID)
	}

	// Update manifest timestamp
	manifest.UpdatedAt = time.Now()

	reporter.Start("Saving manifest")

	// Save updated manifest and segments
	if err := h.specRepo.Update(ctx, "default", manifest, segments, specDir); err != nil {
		reporter.Fail(err)
		return fmt.Errorf("updating spec: %w", err)
	}

	reporter.Complete(fmt.Sprintf("Segment '%s' added successfully", opts.ID))
	reporter.Info(fmt.Sprintf("Title: %s", newSegment.Title))
	reporter.Info(fmt.Sprintf("Order: %d", newSegment.Order))

	return nil
}

// handleList lists all spec segments.
func (h *SpecsHandler) handleList(hctx *HandlerContext, opts SpecsOptions) error {
	reporter := hctx.Reporter
	ctx := hctx.Ctx

	PrintBanner(reporter, "Listing specification segments")

	// Determine spec directory
	specDir := filepath.Join(hctx.Config.OutputDir, "specs")

	reporter.Start("Loading manifest")

	// Load manifest
	manifest, segments, err := h.specRepo.Load(ctx, "default", specDir)
	if err != nil {
		reporter.Fail(err)
		return fmt.Errorf("loading manifest: %w (hint: run 'specs init' first)", err)
	}

	// Filter by tags if specified
	filteredSegments := segments
	if len(opts.Tags) > 0 {
		filteredSegments = []domain.SpecSegment{}
		tagSet := make(map[string]bool)
		for _, tag := range opts.Tags {
			tagSet[tag] = true
		}
		// Note: current domain model doesn't have tags on segments
		// This is a placeholder for future enhancement
		filteredSegments = segments
	}

	// Sort by order
	sort.Slice(filteredSegments, func(i, j int) bool {
		return filteredSegments[i].Order < filteredSegments[j].Order
	})

	reporter.Complete(fmt.Sprintf("Found %d segments", len(filteredSegments)))

	// Display table header
	fmt.Println()
	cyan := color.New(color.FgCyan, color.Bold)
	cyan.Println("Specification Segments:")
	fmt.Println()

	// Column widths
	const (
		idWidth    = 20
		titleWidth = 40
		orderWidth = 8
	)

	// Header
	gray := color.New(color.FgHiBlack)
	gray.Printf("%-*s  %-*s  %-*s\n", idWidth, "ID", titleWidth, "Title", orderWidth, "Order")
	gray.Printf("%s  %s  %s\n", strings.Repeat("-", idWidth), strings.Repeat("-", titleWidth), strings.Repeat("-", orderWidth))

	// Rows
	for _, seg := range filteredSegments {
		id := truncate(seg.SegmentID, idWidth)
		title := truncate(seg.Title, titleWidth)
		fmt.Printf("%-*s  %-*s  %-*d\n", idWidth, id, titleWidth, title, orderWidth, seg.Order)
	}

	fmt.Println()
	reporter.Info(fmt.Sprintf("Manifest version: %s", manifest.Version))
	reporter.Info(fmt.Sprintf("Last updated: %s", manifest.UpdatedAt.Format(time.RFC3339)))

	return nil
}

// handleShow displays a specific spec segment.
func (h *SpecsHandler) handleShow(hctx *HandlerContext, opts SpecsOptions) error {
	reporter := hctx.Reporter
	ctx := hctx.Ctx

	if opts.ID == "" {
		return fmt.Errorf("segment ID is required (--id)")
	}

	PrintBanner(reporter, fmt.Sprintf("Showing segment: %s", opts.ID))

	// Determine spec directory
	specDir := filepath.Join(hctx.Config.OutputDir, "specs")

	reporter.Start("Loading manifest")

	// Load manifest
	_, segments, err := h.specRepo.Load(ctx, "default", specDir)
	if err != nil {
		reporter.Fail(err)
		return fmt.Errorf("loading manifest: %w", err)
	}

	// Find segment
	var segment *domain.SpecSegment
	for _, seg := range segments {
		if seg.SegmentID == opts.ID {
			segment = &seg
			break
		}
	}

	if segment == nil {
		reporter.Fail(fmt.Errorf("segment not found"))
		return fmt.Errorf("segment '%s' not found", opts.ID)
	}

	reporter.Complete("Segment loaded")

	// Display segment details
	fmt.Println()
	cyan := color.New(color.FgCyan, color.Bold)
	green := color.New(color.FgGreen)
	gray := color.New(color.FgHiBlack)

	cyan.Println("Segment Details:")
	fmt.Println()

	gray.Print("ID: ")
	green.Println(segment.SegmentID)

	gray.Print("Title: ")
	green.Println(segment.Title)

	gray.Print("Order: ")
	green.Println(segment.Order)

	if len(segment.Variables) > 0 {
		gray.Println("\nVariables:")
		for k, v := range segment.Variables {
			fmt.Printf("  %s: %s\n", k, v)
		}
	}

	gray.Println("\nContent:")
	fmt.Println(strings.Repeat("-", 80))
	fmt.Println(segment.Content)
	fmt.Println(strings.Repeat("-", 80))

	return nil
}

// handleValidate validates the spec manifest.
func (h *SpecsHandler) handleValidate(hctx *HandlerContext, opts SpecsOptions) error {
	reporter := hctx.Reporter
	ctx := hctx.Ctx

	PrintBanner(reporter, "Validating specification manifest")

	// Determine spec directory
	specDir := filepath.Join(hctx.Config.OutputDir, "specs")

	reporter.Start("Loading manifest")

	// Load manifest
	manifest, segments, err := h.specRepo.Load(ctx, "default", specDir)
	if err != nil {
		reporter.Fail(err)
		return fmt.Errorf("loading manifest: %w", err)
	}

	reporter.Start("Validating manifest structure")

	// Validate manifest
	if err := manifest.Validate(); err != nil {
		reporter.Fail(err)
		return fmt.Errorf("manifest validation failed: %w", err)
	}

	reporter.Complete("Manifest structure is valid")

	reporter.Start("Validating segments")

	// Validate all segments
	var validationErrors []string
	seenIDs := make(map[string]bool)

	for i, seg := range segments {
		// Validate segment
		if err := seg.Validate(); err != nil {
			validationErrors = append(validationErrors, fmt.Sprintf("Segment %d (%s): %v", i, seg.SegmentID, err))
		}

		// Check for duplicates
		if seenIDs[seg.SegmentID] {
			validationErrors = append(validationErrors, fmt.Sprintf("Duplicate segment ID: %s", seg.SegmentID))
		}
		seenIDs[seg.SegmentID] = true

		// Check order
		if seg.Order < 0 {
			validationErrors = append(validationErrors, fmt.Sprintf("Segment %s has negative order: %d", seg.SegmentID, seg.Order))
		}
	}

	// Report results
	if len(validationErrors) > 0 {
		reporter.Fail(fmt.Errorf("validation failed with %d errors", len(validationErrors)))
		fmt.Println()
		red := color.New(color.FgRed)
		red.Println("Validation Errors:")
		for _, errMsg := range validationErrors {
			fmt.Printf("  - %s\n", errMsg)
		}
		return fmt.Errorf("validation failed")
	}

	reporter.Complete("All segments are valid")

	// Display summary
	fmt.Println()
	green := color.New(color.FgGreen, color.Bold)
	green.Println("Validation Summary:")
	fmt.Printf("  - Manifest: %s\n", "PASS")
	fmt.Printf("  - Segments: %d validated\n", len(segments))
	fmt.Printf("  - Unique IDs: %d\n", len(seenIDs))

	return nil
}


// isValidSegmentID checks if a segment ID follows naming conventions.
func isValidSegmentID(id string) bool {
	if id == "" {
		return false
	}

	for _, ch := range id {
		if !((ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9') || ch == '-' || ch == '_') {
			return false
		}
	}

	return true
}

// truncate truncates a string to maxLen with ellipsis.
func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return s[:maxLen]
	}
	return s[:maxLen-3] + "..."
}
