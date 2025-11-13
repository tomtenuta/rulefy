# Request
I need an expert markdown-governance rule: enforce single H1 per document, blank lines before headings, consistent heading numbering, fenced code blocks labeled with language, forbid duplicate titles, flag TODO stubs, and highlight standard glossary cross-links. Generate actionable guidance plus valid/invalid examples tailored to this repo.

# Mode
update

# Selected Context
## Category quality/documentation-standards

Category: Documentation Standards & Markdown
Description: Defines documentation requirements emphasizing Markdown preference and comprehensive example sections. Ensures clear communication of valid and invalid patterns in rule documentation.
Key Concepts: documentation, markdown, examples, valid, invalid, patterns, standards
Related: cursor-rules-format, contributing-guidelines, code-quality
Recommended Globs: **/*.md, **/docs/**/*, **/examples/**/*

## Category quality/code-quality

Category: Code Quality & Linting Standards
Description: Enforces code quality standards including ESLint configuration, TypeScript practices, and style requirements. Maintains consistent code formatting with specific indentation and semicolon rules.
Key Concepts: eslint, linting, quality, standards, indentation, semicolon, typescript
Related: testing-infrastructure, contributing-guidelines, documentation-standards
Recommended Globs: **/.eslintrc*, **/tsconfig.json, **/lint/**/*.ts

## Category quality/contributing-guidelines

Category: Contributing Guidelines & Git Workflow
Description: Establishes contribution standards including Git commit message formats, PR workflows, and development setup procedures. Ensures consistent collaboration practices across contributors.
Key Concepts: contributing, git, commit, pr, workflow, fork, branch, guidelines
Related: code-quality, documentation-standards, license-compliance
Recommended Globs: CONTRIBUTING.md, .github/**/*, **/docs/contributing/**/*

## Category domain/repository-processing

Category: Repository Processing & Analysis
Description: Manages repository analysis workflows including local and remote repository handling, GitHub integration, and content extraction. Forms the input pipeline for rule generation from codebases.
Key Concepts: repository, github, remote, local, extraction, analysis, processing
Related: cli-architecture, repomix-integration, output-management
Recommended Globs: **/repository/**/*.ts, **/github/**/*.ts, **/analyzer/**/*.ts

## Category infrastructure/llm-integration

Category: LLM Integration & Claude API
Description: Manages integration with Anthropic's Claude API including SDK usage, model selection, and API interaction patterns. Handles the core AI functionality that powers rule generation from repository insights.
Key Concepts: anthropic, claude, api, sdk, llm, models, integration
Related: rate-limiting, token-management, cost-optimization
Recommended Globs: **/llm/**/*.ts, **/api/**/*.ts, **/claude/**/*.ts

## Category domain/cursor-rules-format

Category: Cursor Rules Format & MDC Specification
Description: Defines the MDC file format specification for Cursor rules including FrontMatter YAML structure, rule types, and file reference syntax. Establishes the output format standards for generated rules.
Key Concepts: cursor, rules, mdc, frontmatter, yaml, format, specification, types
Related: output-management, documentation-standards
Recommended Globs: **/cursor/**/*.ts, **/rules/**/*.ts, **/mdc/**/*.ts, **/*.mdc

## Category cross_cutting/license-compliance

Category: License & Legal Requirements
Description: Manages MIT License compliance and copyright attribution requirements for contributions. Ensures proper legal framework for open-source collaboration and code usage.
Key Concepts: license, mit, copyright, legal, attribution, compliance, requirements
Related: contributing-guidelines
Recommended Globs: LICENSE*, **/legal/**/*, NOTICE*

## Category infrastructure/memory-optimization

Category: Memory Optimization & Iterator Patterns
Description: Implements memory-efficient processing through iterator patterns and chunk-by-chunk processing. Optimizes resource usage for handling large repositories and extensive rule generation.
Key Concepts: memory, optimization, iterators, chunk, processing, efficient, resources
Related: rate-limiting, token-management, repository-processing
Recommended Globs: **/iterators/**/*.ts, **/stream/**/*.ts, **/memory/**/*.ts

## Category cross_cutting/progress-visualization

Category: Progress Visualization & User Feedback
Description: Implements visual progress indicators including progress bars, countdown timers, and token count displays. Enhances user experience with real-time processing feedback and ETA calculations.
Key Concepts: progress, visualization, bars, countdown, feedback, eta, display
Related: rate-limiting, token-management, cli-architecture
Recommended Globs: **/progress/**/*.ts, **/ui/**/*.ts, **/display/**/*.ts

## Category infrastructure/repomix-integration

Category: Repomix Tool Integration
Description: Integrates with Repomix for repository content packaging including dynamic command building, glob pattern management, and output directory handling. Bridges external tool capabilities with internal processing.
Key Concepts: repomix, command, building, glob, patterns, integration, dynamic
Related: repository-processing, output-management
Recommended Globs: **/repomix/**/*.ts, **/external/**/*.ts, **/integrations/**/*.ts

## Category core/cli-architecture

Category: CLI Architecture & Command Structure
Description: Defines the command-line interface architecture including command patterns, subcommands, and argument handling. Establishes the foundation for user interaction with the Rulefy tool through various command workflows.
Key Concepts: cli, commands, rulefy, aggregate, categorize, charter, review, workflow
Related: repository-processing, output-management
Recommended Globs: **/cli/**/*.ts, **/commands/**/*.ts, **/bin/**/*

## Category quality/testing-infrastructure

Category: Testing Infrastructure & Mock Systems
Description: Provides comprehensive testing infrastructure including mock API responses, test mode operations, and file system preservation during tests. Ensures reliable testing without external dependencies.
Key Concepts: testing, mock, test, mode, responses, infrastructure, preservation
Related: code-quality, output-management, llm-integration
Recommended Globs: **/*.test.ts, **/*.spec.ts, **/test/**/*.ts, **/mocks/**/*.ts

## Category domain/token-management

Category: Token Management & Cost Calculation
Description: Handles token counting, chunk sizing, and cost estimation for LLM operations. Provides user-facing cost calculations and confirmation dialogs to manage API usage expenses.
Key Concepts: tokens, chunk, size, cost, calculation, estimation, confirmation
Related: llm-integration, rate-limiting, progress-visualization
Recommended Globs: **/token/**/*.ts, **/cost/**/*.ts, **/billing/**/*.ts

## Category infrastructure/output-management

Category: Output Management & File Organization
Description: Handles output directory structure, file generation patterns, and temporary file management. Includes gitignore patterns and private cursor rules organization for clean project structure.
Key Concepts: output, directory, files, gitignore, temporary, management, organization
Related: cursor-rules-format, repository-processing, testing-infrastructure
Recommended Globs: **/output/**/*.ts, **/io/**/*.ts, **/file-manager/**/*.ts

## Category infrastructure/rate-limiting

Category: Rate Limiting & API Throttling
Description: Implements sophisticated rate limiting strategies for API interactions including configurable delays, chunk processing, and visual feedback. Ensures compliance with API limits while maintaining optimal processing speed.
Key Concepts: rate, limit, throttling, delay, chunk, api, seconds
Related: llm-integration, progress-visualization, token-management
Recommended Globs: **/rate-limit/**/*.ts, **/throttle/**/*.ts, **/api/middleware/**/*.ts

## Existing Rule: Code Quality & Linting Standards

---
description: |
  Enforces comprehensive code quality standards, including:

  - ESLint configuration
  - TypeScript strict mode practices
  - Consistent formatting with 2-space indentation
  - Mandatory semicolons

  Ensures a uniform, maintainable, and professional codebase across all JavaScript
  and TypeScript files.
globs:
  - "**/.eslintrc*"
  - "**/tsconfig.json"
  - "**/lint/**/*.ts"
  - "**/*.ts"
  - "**/*.tsx"
  - "**/*.js"
  - "**/*.jsx"
  - ".prettierrc*"
  - "**/.editorconfig"
alwaysApply: false
---


# Code Quality & Linting Standards

## Core Principles

This codebase enforces strict code quality standards through automated tooling and consistent conventions. Every line of code must pass through multiple quality gates before integration, ensuring maintainability, readability, and type safety across the entire project.

The quality enforcement strategy operates on three levels: static analysis through ESLint, type checking via TypeScript's strict mode, and formatting consistency through explicit style rules. These layers work in concert to catch issues early in the development cycle, reducing cognitive load during code reviews and preventing entire classes of bugs from reaching production.

## TypeScript Configuration

Configure TypeScript for maximum type safety and modern JavaScript features:

```typescript
// tsconfig.json
{
  "compilerOptions": {
    "target": "ES2022",
    "module": "NodeNext",
    "moduleResolution": "NodeNext",
    "strict": true,
    "strictNullChecks": true,
    "strictFunctionTypes": true,
    "strictBindCallApply": true,
    "strictPropertyInitialization": true,
    "noImplicitAny": true,
    "noImplicitThis": true,
    "noImplicitReturns": true,
    "noFallthroughCasesInSwitch": true,
    "noUnusedLocals": true,
    "noUnusedParameters": true,
    "declaration": true,
    "declarationMap": true,
    "sourceMap": true,
    "esModuleInterop": true,
    "skipLibCheck": true,
    "forceConsistentCasingInFileNames": true
  }
}
```

The ES2022 target ensures access to modern language features while maintaining broad compatibility. The NodeNext module system provides optimal Node.js integration with proper ESM/CommonJS interoperability. Every strict mode flag is enabled to catch type-related issues at compile time rather than runtime.

## ESLint Configuration

Implement comprehensive linting rules that enforce both code quality and stylistic consistency:

```javascript
// .eslintrc.js
module.exports = {
  parser: '@typescript-eslint/parser',
  extends: [
    'eslint:recommended',
    'plugin:@typescript-eslint/recommended',
    'plugin:@typescript-eslint/recommended-requiring-type-checking'
  ],
  parserOptions: {
    ecmaVersion: 2022,
    sourceType: 'module',
    project: './tsconfig.json'
  },
  rules: {
    // Formatting Rules - Non-negotiable
    'indent': ['error', 2, { 'SwitchCase': 1 }],
    'semi': ['error', 'always'],
    'quotes': ['error', 'single', { 'avoidEscape': true }],
    'comma-dangle': ['error', 'always-multiline'],
    'object-curly-spacing': ['error', 'always'],
    'array-bracket-spacing': ['error', 'never'],
    
    // TypeScript-specific Rules
    '@typescript-eslint/explicit-function-return-type': ['error', {
      allowExpressions: true,
      allowTypedFunctionExpressions: true
    }],
    '@typescript-eslint/no-explicit-any': 'error',
    '@typescript-eslint/no-unused-vars': ['error', {
      argsIgnorePattern: '^_',
      varsIgnorePattern: '^_'
    }],
    '@typescript-eslint/consistent-type-imports': ['error', {
      prefer: 'type-imports'
    }],
    
    // Code Quality Rules
    'no-console': ['warn', { allow: ['warn', 'error'] }],
    'no-debugger': 'error',
    'no-alert': 'error',
    'prefer-const': 'error',
    'no-var': 'error',
    'eqeqeq': ['error', 'always'],
    'curly': ['error', 'all']
  }
};
```

## Formatting Standards

### Indentation & Spacing

All code uses 2-space indentation without exception. This standard applies to JavaScript, TypeScript, JSON, YAML, and Markdown code blocks:

```typescript
// ✅ VALID: 2-space indentation with proper nesting
export class QualityChecker {
  private readonly rules: Rule[];
  
  constructor(rules: Rule[]) {
    this.rules = rules;
  }
  
  public validate(code: string): ValidationResult {
    const errors: Error[] = [];
    
    for (const rule of this.rules) {
      if (!rule.test(code)) {
        errors.push(new Error(rule.message));
      }
    }
    
    return {
      valid: errors.length === 0,
      errors,
    };
  }
}

// ❌ INVALID: 4-space or tab indentation
export class QualityChecker {
    private readonly rules: Rule[];  // Wrong indentation
    
    constructor(rules: Rule[]) {
        this.rules = rules;  // Wrong indentation
    }
}
```

### Semicolon Usage

Semicolons are mandatory at the end of all statements. This explicit approach prevents ASI (Automatic Semicolon Insertion) pitfalls and maintains consistency:

```typescript
// ✅ VALID: All statements properly terminated
import type { Config } from './types';
import { validateConfig } from './validators';

const config: Config = loadConfig();
const result = validateConfig(config);

if (!result.valid) {
  throw new Error('Invalid configuration');
}

// ❌ INVALID: Missing semicolons
import type { Config } from './types'  // Missing semicolon
import { validateConfig } from './validators'  // Missing semicolon

const config: Config = loadConfig()  // Missing semicolon
const result = validateConfig(config)  // Missing semicolon
```

## Pre-commit Quality Gates

Every commit must pass through quality validation before integration. The workflow enforces both testing and linting as atomic operations:

```bash
# Required pre-commit validation
npm test && npm run lint

# This command must succeed before any commit
# Tests run first to catch functional issues
# Linting follows to ensure code quality standards
```

Configure Git hooks to automate this process:

```json
// package.json
{
  "scripts": {
    "precommit": "npm test && npm run lint",
    "lint": "eslint . --ext .ts,.tsx,.js,.jsx",
    "lint:fix": "eslint . --ext .ts,.tsx,.js,.jsx --fix",
    "type-check": "tsc --noEmit"
  },
  "husky": {
    "hooks": {
      "pre-commit": "npm run precommit"
    }
  }
}
```

## Import Organization

Maintain consistent import ordering and grouping:

```typescript
// 1. Node built-ins
import fs from 'node:fs';
import path from 'node:path';

// 2. External dependencies
import express from 'express';
import { z } from 'zod';

// 3. Internal modules (absolute paths)
import { Database } from '@/core/database';
import { Logger } from '@/utils/logger';

// 4. Relative imports
import { localHelper } from './helpers';
import type { LocalType } from './types';

// 5. Type imports should use explicit 'type' keyword
import type { Request, Response } from 'express';
```

## Error Handling Patterns

Implement consistent error handling with proper type narrowing:

```typescript
// Define error types with discriminated unions
type Result<T> = 
  | { success: true; data: T }
  | { success: false; error: Error };

function processData(input: unknown): Result<ProcessedData> {
  try {
    // Validate input with type guards
    if (!isValidInput(input)) {
      return {
        success: false,
        error: new Error('Invalid input format'),
      };
    }
    
    const processed = transform(input);
    return {
      success: true,
      data: processed,
    };
  } catch (error) {
    // Proper error type narrowing
    if (error instanceof Error) {
      return {
        success: false,
        error,
      };
    }
    
    // Handle unknown errors
    return {
      success: false,
      error: new Error('An unknown error occurred'),
    };
  }
}
```

## Documentation Requirements

Every exported function, class, and interface requires JSDoc documentation:

```typescript
/**
 * Validates configuration against schema and business rules.
 * 
 * @param config - The configuration object to validate
 * @param options - Optional validation parameters
 * @returns Validation result with errors if any
 * @throws {TypeError} If config is null or undefined
 * 
 * @example
 * ```typescript
 * const result = validateConfig(config, { strict: true });
 * if (!result.valid) {
 *   console.error('Validation errors:', result.errors);
 * }
 * ```
 */
export function validateConfig(
  config: Config,
  options: ValidationOptions = {},
): ValidationResult {
  // Implementation
}
```

## Anti-patterns to Avoid

### Avoid Any Type

Never use `any` type as it defeats TypeScript's type safety:

```typescript
// ❌ WRONG: Using any type
function processData(data: any): any {
  return data.someProperty;  // No type checking
}

// ✅ CORRECT: Use proper types or generics
function processData<T extends { someProperty: string }>(
  data: T,
): string {
  return data.someProperty;  // Type-safe access
}
```

### Avoid Nested Ternaries

Complex conditional logic should use explicit if-else blocks:

```typescript
// ❌ WRONG: Nested ternary operators
const status = user.isActive 
  ? user.isPremium 
    ? 'premium-active' 
    : 'basic-active'
  : 'inactive';

// ✅ CORRECT: Clear conditional blocks
let status: string;
if (!user.isActive) {
  status = 'inactive';
} else if (user.isPremium) {
  status = 'premium-active';
} else {
  status = 'basic-active';
}
```

## Integration with Related Standards

This code quality framework integrates with [Testing Infrastructure](mdc:testing-infrastructure) through shared TypeScript configurations and linting rules for test files. The [Contributing Guidelines](mdc:contributing-guidelines) build upon these standards by defining the workflow for maintaining quality through the development lifecycle. [Documentation Standards](mdc:documentation-standards) extend the JSDoc requirements defined here with comprehensive Markdown documentation practices.

## Continuous Improvement

Code quality standards evolve with the codebase. Regular audits of linting rules, TypeScript configurations, and formatting standards ensure they remain aligned with project needs while preventing configuration drift. New rules should be introduced gradually with auto-fix capabilities where possible to minimize disruption to ongoing development.

# Missing Artifacts
- aggregation/summary.md
- aggregation/clusters.json
