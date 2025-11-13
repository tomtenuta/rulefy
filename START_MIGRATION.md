# 🚀 Starting the Rulefy Go Migration

## Quick Start with Claude Code

### 1. Activate the Go Expert Mode
Copy and paste this into your first Claude Code message:

```
I'm working on the Rulefy Go migration. Please adopt the Go expert persona defined in .claude/go-expert-prompt.md and use the migration plan in docs/go-migration-plan.md as your guide.

Before we start coding, please:
1. Read docs/go-migration-plan.md to understand the full strategy
2. Read .claude/go-expert-prompt.md to understand the coding standards
3. Analyze the current TypeScript codebase structure using the MCP tools
4. Confirm which phase we should start with

After that, we'll proceed methodically through each phase.
```

### 2. Initial Analysis Commands (for Claude)
Once Claude has the context, it can use these MCP tools:

```bash
# Read the migration plan
read_file path="docs/go-migration-plan.md"

# Read the Go expert guidelines
read_file path=".claude/go-expert-prompt.md"

# Understand current structure
list_directory path="src" recursive=true max_depth=2
search_files pattern="**/*.ts" base_dir="src"

# Analyze TypeScript types
read_file path="src/types.ts"

# Check current dependencies
read_file path="package.json"
```

### 3. Phase-by-Phase Workflow

#### Phase 0 - Discovery (Current)
```
Claude, let's start Phase 0: Discovery & Alignment.

Using the MCP tools:
1. Extract the main sequence from rulesGenerate.ts
2. Document the current CLI flags and their purposes
3. Map out the data flow from types.ts
4. Identify compatibility requirements

Create ADR documents for each major decision.
```

#### Phase 1 - Domain Modeling
```
Claude, let's begin Phase 1: Domain Modeling & Contracts.

1. Create the Go module structure following the layout in the migration plan
2. Port types.ts to Go domain models with proper JSON tags
3. Define the interfaces for pipeline stages
4. Ensure all models follow the Go expert guidelines

Use the MCP tools to:
- Create directory structure with execute_script
- Write initial Go files with write_file
- Validate the build with build_project
```

#### Phase 2-7 - Continue Similarly
Follow the same pattern for each phase:
1. Reference the phase goals from the migration plan
2. Use MCP tools to analyze, create, and validate
3. Adhere to the Go expert guidelines
4. Test thoroughly before moving to the next phase

### 4. Useful MCP Commands Throughout

**Check Progress:**
```bash
git_status path="/Users/tomtenuta/Code/rulefy"
git_diff path="/Users/tomtenuta/Code/rulefy"
```

**Build and Test:**
```bash
build_project path="/Users/tomtenuta/Code/rulefy"
run_tests path="/Users/tomtenuta/Code/rulefy" pattern="./..."
```

**Code Analysis:**
```bash
extract_symbols path="internal/analysis/chunker/chunker.go"
find_references symbol="ChunkPlanner" scope="internal/"
parse_syntax path="cmd/rulefy/main.go"
```

**Search and Navigate:**
```bash
search_files pattern="**/*.go" base_dir="internal"
grep_code pattern="interface.*Repository" paths=["internal/"]
```

## Tips for Working with Claude Code + MCP

### 1. **Start Each Session with Context**
Always begin by asking Claude to:
- Read the go-expert-prompt.md
- Review the current phase in go-migration-plan.md
- Check git status to see what's in progress

### 2. **Let Claude Use MCP Tools**
Don't paste code manually - let Claude:
- Use `read_file` to examine existing code
- Use `write_file` to create new files
- Use `build_project` and `run_tests` to validate

### 3. **Phase-Gate Approach**
Don't rush through phases:
- Complete all deliverables for a phase
- Run the validation steps
- Get Claude to create a phase completion report
- Only then move to the next phase

### 4. **Leverage the Health Check**
Periodically ask Claude to:
```
Use the health_check tool to verify the MCP server is working correctly
```

### 5. **Code Review with MCP**
Ask Claude to:
```
Use find_references to check where this interface is used
Use parse_syntax to validate the AST structure
Use grep_code to find similar patterns in the codebase
```

## Example Session Flow

```
You: I'm starting the Rulefy Go migration. Please read .claude/go-expert-prompt.md
     and docs/go-migration-plan.md, then analyze our current codebase.

Claude: [Uses read_file for both documents, then uses list_directory,
         search_files, and read_file to understand the TypeScript structure]

        Based on the migration plan, we're currently in Phase 0: Discovery.
        Here's what I found in the codebase...

        Shall we start by creating the ADRs?

You: Yes, let's create the first ADR for module boundaries.

Claude: [Uses write_file to create docs/adr/001-module-boundaries.md]

        I've created the ADR. Let me validate it builds...
        [Uses read_file to check it was written correctly]

You: Great! Now let's analyze the sequence in rulesGenerate.ts

Claude: [Uses read_file on src/rulesGenerate.ts, then creates a sequence diagram]

... and so on
```

## Emergency Commands

If something goes wrong:

```bash
# Check server status
/Users/tomtenuta/Code/mcp-coding-server/mcp-server -version

# Restart with debug logging
MCP_LOG_LEVEL=debug /Users/tomtenuta/Code/mcp-coding-server/mcp-server

# Check what files exist
ls -la /Users/tomtenuta/Code/rulefy/
```

## Success Metrics

Track these as you progress:
- ✅ Phase deliverables completed (from migration plan)
- ✅ All Go code follows expert guidelines (verified by review)
- ✅ Tests pass with >80% coverage
- ✅ Binary builds successfully
- ✅ Output matches TypeScript baseline (golden tests)

---

**Ready to start?** Copy the activation prompt above into Claude Code and begin your migration! 🚀
