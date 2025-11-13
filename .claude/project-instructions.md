# Rulefy Go Migration Project Instructions

## Project Context
This is a TypeScript to Go migration following the detailed plan in `docs/go-migration-plan.md`.

## Available Tools
You have access to an MCP server with these tools:
- **File Operations**: read_file, write_file, search_files, grep_code, list_directory
- **Code Analysis**: parse_syntax, extract_symbols, analyze_dependencies, find_references
- **Execution**: run_tests, build_project, execute_script
- **Git**: git_status, git_diff

## Migration Strategy Reference
The complete migration strategy is documented in:
- **Primary Spec**: `docs/go-migration-plan.md`

## Key Commands for This Project

### Initial Setup
```bash
# Read the migration plan
read_file: docs/go-migration-plan.md

# Understand current TypeScript structure
search_files: **/*.ts
list_directory: src/

# Analyze dependencies
analyze_dependencies: .
```

### During Migration
```bash
# Create Go module structure
execute_script: go mod init github.com/yourusername/rulefy

# Build and test
build_project: .
run_tests: ./...

# Check progress
git_status: .
git_diff: .
```

## Workflow
1. Always start by reading `docs/go-migration-plan.md` to understand the current phase
2. Use MCP tools to analyze the TypeScript codebase before writing Go
3. Follow the phase breakdown strictly
4. Test each phase thoroughly before moving to the next
