# Custom Rules with Specifications Example

This example demonstrates how to create targeted, specification-driven rules using Rulefy's `prompt` and `specs` commands.

## Overview

While `generate` creates rules from codebase analysis, `prompt` creates specific rules based on:
- Natural language requests
- Product specifications
- API documentation
- Design guidelines

## Prerequisites

- Rulefy installed
- Anthropic API key configured
- Existing run (from `rulefy generate`) or specs

## Use Cases

### 1. Generate Rule from Natural Language

Create a specific rule without needing full repository analysis:

```bash
# Simple prompt
rulefy prompt "Add comprehensive error handling for all database operations"

# With context from existing analysis
rulefy prompt "Add retry logic with exponential backoff for API calls" \
  --include "error-*" \
  --include "api-*"

# With critique for quality assurance
rulefy prompt "Add logging standards for microservices" \
  --enable-critique
```

**Expected output:**
```
✓ Context assembled (3 relevant segments)
✓ Plan generated

Context Plan:
  1. error-handling category (1,234 tokens)
  2. api-design category (987 tokens)
  3. aggregation summary (2,345 tokens)
  Total context: 4,566 tokens

Generate rule? [Y/n]: y

✓ Rule generated
✓ Critique passed (Score: 88/100)
✓ Saved: rulefy_rules/latest/prompted/retry-logic.rules.mdc
```

### 2. Specification-Driven Rules

Create rules based on external documentation or requirements.

#### Step 1: Create Specification Document

```bash
# Create API design spec
cat > docs/api-design-spec.md <<'EOF'
# API Design Guidelines

## REST Endpoint Conventions

### Naming
- Use plural nouns: `/users`, `/orders`, `/products`
- Use kebab-case for multi-word resources: `/user-profiles`
- Version in path: `/v1/users`, `/v2/orders`

### HTTP Methods
- GET: Retrieve resource(s)
- POST: Create new resource
- PUT: Replace entire resource
- PATCH: Partial update
- DELETE: Remove resource

### Response Format
- Always return JSON
- Use consistent envelope: `{"data": ..., "meta": {...}}`
- Include pagination metadata for collections

### Error Handling
- Use standard HTTP status codes
- Return error details: `{"error": {"code": "...", "message": "..."}}`
- Include request ID for traceability

### Authentication
- Use Bearer tokens in Authorization header
- Include token expiration in response
- Provide refresh token mechanism

## Example Endpoints

```typescript
// List users with pagination
GET /v1/users?page=1&limit=20
Response: 200 OK
{
  "data": [...],
  "meta": {
    "page": 1,
    "limit": 20,
    "total": 150
  }
}

// Create user
POST /v1/users
Request: {"name": "...", "email": "..."}
Response: 201 Created
{
  "data": {"id": "...", "name": "...", "email": "..."}
}

// Error response
Response: 400 Bad Request
{
  "error": {
    "code": "INVALID_EMAIL",
    "message": "Email format is invalid",
    "request_id": "req_12345"
  }
}
```
EOF
```

#### Step 2: Register Specification

```bash
# Add to specs
rulefy specs add \
  --id api-design \
  --title "API Design Guidelines" \
  --file docs/api-design-spec.md \
  --tags "api,rest,design,http"

# Verify
rulefy specs list
```

**Output:**
```
Specifications:
  ID: api-design
  Title: API Design Guidelines
  Tags: api, rest, design, http
  Segments: 1
  Content: 1,234 tokens
```

#### Step 3: Generate Rule from Spec

```bash
# Generate rule using spec
rulefy prompt "Create comprehensive REST API design rules for our microservices" \
  --spec api-design \
  --spec-max-segments 5 \
  --with-plan

# With multiple specs
rulefy prompt "Create user management API rules" \
  --spec api-design \
  --spec security \
  --spec data-validation
```

**Expected output:**
```
✓ Context assembled

Context Plan:
  Specifications:
    1. api-design: API Design Guidelines (1,234 tokens)
    2. security: Security Requirements (987 tokens)
    3. data-validation: Validation Rules (654 tokens)

  Categories (from existing analysis):
    4. api-design category (1,100 tokens)
    5. error-handling category (890 tokens)

  Total: 4,865 tokens

Proceed with generation? [Y/n]: y

✓ Rule generated
✓ Saved: rulefy_rules/latest/prompted/user-management-api.rules.mdc

Rule Summary:
  - REST endpoint conventions
  - Authentication and authorization
  - Input validation patterns
  - Error response formatting
  - Examples and anti-patterns
```

### 3. Update Existing Rule

Improve or expand an existing rule:

```bash
# Update with improvements
rulefy prompt "Expand the authentication rule with OAuth2 and JWT details" \
  --include-existing-rule \
  --force-update

# Add missing content
rulefy prompt "Add API versioning strategies to existing API design rule" \
  --include-existing-rule
```

**Expected output:**
```
✓ Loaded existing rule: api-design.rules.mdc (2,345 tokens)
✓ Context assembled (4,567 tokens total)
✓ Updated rule generated
✓ Saved: rulefy_rules/latest/prompted/api-design-updated.rules.mdc

Changes:
  + Added: OAuth2 flow details
  + Added: JWT structure and validation
  + Enhanced: Token refresh mechanism
  - Preserved: All existing conventions
```

### 4. Multi-Spec Workflow

Complex feature requiring multiple specifications:

```bash
# Step 1: Create multiple specs
rulefy specs add --id api-design --title "API Design" --file docs/api-spec.md
rulefy specs add --id security --title "Security Policy" --file docs/security.md
rulefy specs add --id data-model --title "Data Models" --file docs/models.md

# Step 2: Generate comprehensive rule
rulefy prompt "Create complete user authentication and authorization system rules" \
  --spec api-design \
  --spec security \
  --spec data-model \
  --max-context-tokens 60000 \
  --with-plan
```

## Advanced Techniques

### Technique 1: Iterative Refinement

```bash
# 1. Generate initial rule
rulefy prompt "Add error handling patterns" \
  --output draft

# 2. Review
cat rulefy_rules/draft/prompted/*.rules.mdc

# 3. Refine with critique
rulefy prompt "Improve error handling with specific examples and edge cases" \
  --include-existing-rule \
  --enable-critique

# 4. Install when satisfied
cp rulefy_rules/latest/prompted/*.rules.mdc .cursor/rules/
```

### Technique 2: Category-Focused Rules

```bash
# Focus on specific categories from analysis
rulefy prompt "Add comprehensive testing patterns" \
  --include "testing-*" \
  --include "quality-*" \
  --max-segments-per-type 5

# Combine with specs
rulefy prompt "Implement testing strategy from spec" \
  --spec testing-policy \
  --include "testing-*"
```

### Technique 3: Plan-First Approach

```bash
# Preview context without generating
rulefy prompt "Add security hardening rules" \
  --plan-only

# Review plan, adjust if needed
rulefy prompt "Add security hardening rules" \
  --include "security-*" \
  --spec security-policy \
  --max-context-tokens 40000 \
  --with-plan
```

## Spec Management

### Organizing Specs

```
docs/
├── specs/
│   ├── api-design.md
│   ├── security-policy.md
│   ├── data-models.md
│   ├── ui-patterns.md
│   └── deployment.md
```

### Batch Registration

```bash
# Register all specs
for spec in docs/specs/*.md; do
  id=$(basename "$spec" .md)
  rulefy specs add \
    --id "$id" \
    --title "$(head -n1 $spec | sed 's/# //')" \
    --file "$spec" \
    --tags "$(echo $id | tr '-' ',')"
done

# List all
rulefy specs list
```

### Spec Validation

```bash
# Validate spec manifest
rulefy specs validate

# Show specific spec
rulefy specs show --id api-design
```

## Real-World Examples

### Example 1: Microservices Communication

```bash
# Spec: gRPC service design
cat > docs/grpc-spec.md <<'EOF'
# gRPC Service Design

## Service Definition
- Use proto3 syntax
- Define clear service contracts
- Use standard RPC patterns

## Error Handling
- Use gRPC status codes
- Include detailed error messages
- Implement retry logic

## Streaming
- Use server streaming for large responses
- Client streaming for bulk uploads
- Bidirectional for real-time features
EOF

# Register and generate
rulefy specs add --id grpc --title "gRPC Patterns" --file docs/grpc-spec.md
rulefy prompt "Create gRPC service design rules for microservices" \
  --spec grpc \
  --include "api-*"
```

### Example 2: Database Patterns

```bash
# Spec: Database best practices
cat > docs/database-spec.md <<'EOF'
# Database Design Guidelines

## Schema Design
- Normalize to 3NF
- Use appropriate indexes
- Define foreign key constraints

## Query Optimization
- Use prepared statements
- Implement connection pooling
- Add query timeouts

## Transactions
- Keep transactions short
- Use appropriate isolation levels
- Handle deadlocks gracefully
EOF

# Generate rule
rulefy specs add --id database --title "Database Patterns" --file docs/database-spec.md
rulefy prompt "Create database access and optimization rules" \
  --spec database \
  --include "data-*" \
  --enable-critique
```

## Troubleshooting

### Issue: Context too large

**Solution:**
```bash
# Reduce context
rulefy prompt "..." \
  --max-context-tokens 40000 \
  --max-segments-per-type 2

# Or focus on specific categories
rulefy prompt "..." \
  --include "specific-category" \
  --no-aggregated
```

### Issue: Spec not found

**Solution:**
```bash
# List available specs
rulefy specs list

# Verify spec ID
rulefy specs show --id <spec-id>
```

### Issue: Generated rule too generic

**Solution:**
```bash
# Add more specific context
rulefy prompt "..." \
  --spec <spec-id> \
  --include <category-pattern> \
  --max-context-tokens 60000

# Enable critique for quality check
rulefy prompt "..." --enable-critique
```

## Best Practices

1. **Maintain specs as living documents**: Update specs as requirements evolve
2. **Use semantic tags**: Tag specs for easy filtering
3. **Review generated rules**: Always review before installing
4. **Version control specs**: Keep specs in git alongside code
5. **Combine approaches**: Use both analysis and specs for comprehensive rules

## Next Steps

- **CI/CD Integration**: See [ci-cd-integration](../ci-cd-integration/) example
- **Read documentation**: [User Guide](../../docs/user-guide.md)
- **Explore API**: [API Reference](../../docs/api-reference.md)
