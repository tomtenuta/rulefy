# CI/CD Integration Examples

This example demonstrates how to integrate Rulefy into CI/CD pipelines for automated rule generation and validation.

## Overview

Integrate Rulefy into your CI/CD pipeline to:
- **Automatically generate** rules on code changes
- **Track rule evolution** over time
- **Validate** rules before deployment
- **Update Cursor rules** for team members

## Prerequisites

- CI/CD platform (GitHub Actions, GitLab CI, etc.)
- Anthropic API key (stored as secret)
- Repository access

---

## GitHub Actions

### Basic Workflow

Create `.github/workflows/rulefy.yml`:

```yaml
name: Generate Cursor Rules

on:
  push:
    branches: [main]
  pull_request:
    branches: [main]
  workflow_dispatch:  # Manual trigger

jobs:
  generate-rules:
    runs-on: ubuntu-latest

    steps:
      - name: Checkout code
        uses: actions/checkout@v4

      - name: Setup Go
        uses: actions/setup-go@v5
        with:
          go-version: '1.21'

      - name: Install Rulefy
        run: go install github.com/niklub/rulefy/cmd/rulefy@latest

      - name: Generate rules
        env:
          ANTHROPIC_API_KEY: ${{ secrets.ANTHROPIC_API_KEY }}
        run: |
          rulefy generate . \
            --description "Auto-generated from CI - ${{ github.sha }}" \
            --output rulefy_rules

      - name: Review rules
        run: |
          rulefy review --output review-report.md

      - name: Upload artifacts
        uses: actions/upload-artifact@v4
        with:
          name: cursor-rules
          path: |
            rulefy_rules/latest/**/*.rules.mdc
            review-report.md

      - name: Comment on PR
        if: github.event_name == 'pull_request'
        uses: actions/github-script@v7
        with:
          script: |
            const fs = require('fs');
            const review = fs.readFileSync('review-report.md', 'utf8');
            github.rest.issues.createComment({
              issue_number: context.issue.number,
              owner: context.repo.owner,
              repo: context.repo.repo,
              body: `## Cursor Rules Generated\n\n${review}`
            });
```

### Advanced Workflow with Caching

```yaml
name: Generate and Cache Rules

on:
  push:
    branches: [main, develop]

jobs:
  generate:
    runs-on: ubuntu-latest

    steps:
      - uses: actions/checkout@v4

      - uses: actions/setup-go@v5
        with:
          go-version: '1.21'
          cache: true

      - name: Cache Rulefy binary
        uses: actions/cache@v4
        with:
          path: ~/go/bin/rulefy
          key: ${{ runner.os }}-rulefy-${{ hashFiles('**/go.sum') }}

      - name: Install Rulefy
        run: |
          if [ ! -f ~/go/bin/rulefy ]; then
            go install github.com/niklub/rulefy/cmd/rulefy@latest
          fi

      - name: Cache previous runs
        uses: actions/cache@v4
        with:
          path: rulefy_rules
          key: rulefy-${{ github.sha }}
          restore-keys: |
            rulefy-${{ github.ref }}-
            rulefy-

      - name: Generate rules
        env:
          ANTHROPIC_API_KEY: ${{ secrets.ANTHROPIC_API_KEY }}
        run: |
          rulefy generate . \
            --chunk-size 50000 \
            --synthesis-level 8 \
            --max-categories 12

      - name: Quality gate
        run: |
          score=$(rulefy review --output review.json | jq '.overall_score')
          if [ "$score" -lt 75 ]; then
            echo "Quality score too low: $score"
            exit 1
          fi

      - name: Upload to artifact storage
        uses: actions/upload-artifact@v4
        with:
          name: cursor-rules-${{ github.sha }}
          path: rulefy_rules/latest
          retention-days: 30
```

### Scheduled Rule Generation

```yaml
name: Weekly Rule Update

on:
  schedule:
    - cron: '0 0 * * 0'  # Every Sunday at midnight
  workflow_dispatch:

jobs:
  update-rules:
    runs-on: ubuntu-latest

    steps:
      - uses: actions/checkout@v4

      - uses: actions/setup-go@v5
        with:
          go-version: '1.21'

      - run: go install github.com/niklub/rulefy/cmd/rulefy@latest

      - name: Generate rules
        env:
          ANTHROPIC_API_KEY: ${{ secrets.ANTHROPIC_API_KEY }}
        run: |
          rulefy generate . \
            --description "Weekly update $(date +%Y-%m-%d)"

      - name: Create PR with updated rules
        uses: peter-evans/create-pull-request@v6
        with:
          token: ${{ secrets.GITHUB_TOKEN }}
          commit-message: "chore: update Cursor rules"
          title: "Update Cursor AI Rules"
          body: |
            Automated weekly update of Cursor rules.

            Generated from latest codebase analysis.

            Review the changes and merge if quality meets standards.
          branch: update-cursor-rules
          base: main
```

---

## GitLab CI

Create `.gitlab-ci.yml`:

### Basic Pipeline

```yaml
image: golang:1.21

stages:
  - generate
  - review
  - deploy

variables:
  RULEFY_OUTPUT_DIR: "rulefy_rules"

before_script:
  - go install github.com/niklub/rulefy/cmd/rulefy@latest
  - export PATH=$PATH:$(go env GOPATH)/bin

generate_rules:
  stage: generate
  script:
    - rulefy generate . --description "CI Run ${CI_COMMIT_SHA}"
  artifacts:
    paths:
      - rulefy_rules/
    expire_in: 30 days
  only:
    - main
    - merge_requests

review_rules:
  stage: review
  script:
    - rulefy review --output review-report.md
    - cat review-report.md
  dependencies:
    - generate_rules
  only:
    - main
    - merge_requests

deploy_rules:
  stage: deploy
  script:
    - rulefy install --dry-run  # Preview
    - rulefy install --backup --cursor-dir .cursor/rules
  artifacts:
    paths:
      - .cursor/rules/
  only:
    - main
  when: manual
```

### Advanced with Quality Gates

```yaml
image: golang:1.21

.rulefy_template:
  before_script:
    - go install github.com/niklub/rulefy/cmd/rulefy@latest
    - export PATH=$PATH:$(go env GOPATH)/bin

generate:
  extends: .rulefy_template
  stage: generate
  script:
    - |
      rulefy generate . \
        --chunk-size 50000 \
        --synthesis-level 9 \
        --max-categories 15
  artifacts:
    paths:
      - rulefy_rules/
    reports:
      dotenv: rulefy.env

quality_check:
  extends: .rulefy_template
  stage: review
  script:
    - rulefy review --output review.json
    - |
      SCORE=$(jq '.overall_score' review.json)
      echo "Quality Score: $SCORE"
      if [ "$SCORE" -lt 80 ]; then
        echo "Quality threshold not met"
        exit 1
      fi
  dependencies:
    - generate

deploy_staging:
  extends: .rulefy_template
  stage: deploy
  script:
    - rulefy install --cursor-dir .cursor/rules
  environment:
    name: staging
  only:
    - develop

deploy_production:
  extends: .rulefy_template
  stage: deploy
  script:
    - rulefy review --note "Production deployment $(date)"
    - rulefy install --backup --cursor-dir .cursor/rules
  environment:
    name: production
  only:
    - main
  when: manual
```

---

## Jenkins

Create `Jenkinsfile`:

```groovy
pipeline {
    agent any

    environment {
        ANTHROPIC_API_KEY = credentials('anthropic-api-key')
        GOPATH = "${WORKSPACE}/go"
        PATH = "${GOPATH}/bin:${env.PATH}"
    }

    stages {
        stage('Setup') {
            steps {
                sh 'go install github.com/niklub/rulefy/cmd/rulefy@latest'
            }
        }

        stage('Generate Rules') {
            steps {
                sh '''
                    rulefy generate . \
                      --description "Jenkins build ${BUILD_NUMBER}" \
                      --output rulefy_rules
                '''
            }
        }

        stage('Review') {
            steps {
                sh 'rulefy review --output review-report.md'
                archiveArtifacts artifacts: 'review-report.md'

                script {
                    def review = readFile('review-report.md')
                    def score = review.find(/Overall Score: (\d+)\/100/)[1].toInteger()

                    if (score < 75) {
                        error("Quality score too low: ${score}")
                    }
                }
            }
        }

        stage('Deploy') {
            when {
                branch 'main'
            }
            steps {
                input message: 'Deploy rules to Cursor?', ok: 'Deploy'

                sh '''
                    rulefy install \
                      --backup \
                      --cursor-dir .cursor/rules \
                      --note "Jenkins deployment ${BUILD_NUMBER}"
                '''

                archiveArtifacts artifacts: 'rulefy_rules/latest/**/*.rules.mdc'
            }
        }
    }

    post {
        always {
            cleanWs()
        }
    }
}
```

---

## CircleCI

Create `.circleci/config.yml`:

```yaml
version: 2.1

orbs:
  go: circleci/go@1.9

jobs:
  generate-rules:
    docker:
      - image: cimg/go:1.21
    steps:
      - checkout

      - restore_cache:
          keys:
            - go-mod-v1-{{ checksum "go.sum" }}

      - run:
          name: Install Rulefy
          command: go install github.com/niklub/rulefy/cmd/rulefy@latest

      - save_cache:
          key: go-mod-v1-{{ checksum "go.sum" }}
          paths:
            - ~/go/pkg/mod

      - run:
          name: Generate Rules
          command: |
            rulefy generate . \
              --description "CircleCI build ${CIRCLE_BUILD_NUM}"

      - run:
          name: Review Quality
          command: rulefy review --output review-report.md

      - store_artifacts:
          path: rulefy_rules/latest
          destination: cursor-rules

      - store_artifacts:
          path: review-report.md

workflows:
  version: 2
  generate-and-deploy:
    jobs:
      - generate-rules:
          context: rulefy-secrets
          filters:
            branches:
              only:
                - main
                - develop
```

---

## Pre-commit Hook

Integrate Rulefy into git pre-commit hooks for local validation:

Create `.git/hooks/pre-commit`:

```bash
#!/bin/bash

# Pre-commit hook to validate Cursor rules

set -e

echo "Validating Cursor rules..."

# Check if rules have changed
if git diff --cached --name-only | grep -q "\.rules\.mdc$"; then
    echo "Cursor rules modified, running validation..."

    # Install rulefy if not present
    if ! command -v rulefy &> /dev/null; then
        echo "Installing rulefy..."
        go install github.com/niklub/rulefy/cmd/rulefy@latest
    fi

    # Validate rules (if validation command exists)
    rulefy review --run-id latest || {
        echo "Rule validation failed"
        exit 1
    }

    echo "✓ Rules validated successfully"
fi
```

Make executable:
```bash
chmod +x .git/hooks/pre-commit
```

---

## Docker Integration

### Dockerfile for Rulefy

Create `Dockerfile.rulefy`:

```dockerfile
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Install Rulefy
RUN go install github.com/niklub/rulefy/cmd/rulefy@latest

# Runtime stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates

COPY --from=builder /go/bin/rulefy /usr/local/bin/rulefy

WORKDIR /workspace

ENTRYPOINT ["rulefy"]
```

Build and use:
```bash
# Build image
docker build -f Dockerfile.rulefy -t rulefy:latest .

# Use in CI
docker run --rm \
  -v $(pwd):/workspace \
  -e ANTHROPIC_API_KEY \
  rulefy:latest generate .
```

### Docker Compose for Development

Create `docker-compose.yml`:

```yaml
version: '3.8'

services:
  rulefy:
    build:
      context: .
      dockerfile: Dockerfile.rulefy
    volumes:
      - .:/workspace
    environment:
      - ANTHROPIC_API_KEY=${ANTHROPIC_API_KEY}
    command: generate . --output /workspace/rulefy_rules
```

Use:
```bash
docker-compose run rulefy
```

---

## Best Practices

### 1. Secret Management

**GitHub Actions:**
```yaml
- name: Generate rules
  env:
    ANTHROPIC_API_KEY: ${{ secrets.ANTHROPIC_API_KEY }}
```

**GitLab CI:**
```yaml
variables:
  ANTHROPIC_API_KEY: $CI_ANTHROPIC_API_KEY
```

**Jenkins:**
```groovy
environment {
    ANTHROPIC_API_KEY = credentials('anthropic-api-key')
}
```

### 2. Caching

Cache to speed up builds:

```yaml
- uses: actions/cache@v4
  with:
    path: |
      ~/go/bin/rulefy
      rulefy_rules
    key: ${{ runner.os }}-rulefy-${{ hashFiles('**/*.go') }}
```

### 3. Quality Gates

Enforce quality thresholds:

```bash
score=$(rulefy review --output review.json | jq '.overall_score')
if [ "$score" -lt 80 ]; then
    echo "Quality score $score below threshold 80"
    exit 1
fi
```

### 4. Artifact Management

Store generated rules:

```yaml
- uses: actions/upload-artifact@v4
  with:
    name: cursor-rules-${{ github.sha }}
    path: rulefy_rules/latest
    retention-days: 90
```

### 5. Notification

Notify team of updates:

```yaml
- name: Notify Slack
  if: success()
  uses: slackapi/slack-github-action@v1
  with:
    payload: |
      {
        "text": "Cursor rules updated successfully",
        "blocks": [
          {
            "type": "section",
            "text": {
              "type": "mrkdwn",
              "text": "New Cursor rules generated from commit ${{ github.sha }}"
            }
          }
        ]
      }
```

---

## Troubleshooting

### Issue: API rate limiting

**Solution:**
```bash
# Add delay between chunks
rulefy generate . --chunk-delay 2000
```

### Issue: Out of memory in CI

**Solution:**
```yaml
# Reduce chunk size
- run: rulefy generate . --chunk-size 30000
```

### Issue: Long build times

**Solution:**
```yaml
# Cache Rulefy binary and previous runs
- uses: actions/cache@v4
  with:
    path: |
      ~/go/bin/rulefy
      rulefy_rules
```

---

## Next Steps

- **Explore other examples**: [basic-workflow](../basic-workflow/), [custom-rules](../custom-rules/)
- **Read full documentation**: [User Guide](../../docs/user-guide.md)
- **Set up monitoring**: Track rule quality over time
