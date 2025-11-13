# Rulify Data Flow Diagrams

**Generated:** 2025-11-13
**Purpose:** Visual representation of data flows through Rulify's system

---

## Overview

This document provides comprehensive data flow diagrams for all Rulify commands, showing how data transforms as it moves through the system from input to output.

---

## 1. Generate Command - Main Flow

```mermaid
graph TD
    A[User Input: repo-path] --> B[Parse Arguments]
    B --> C{Repository Type?}
    C -->|Local Path| D[Run Repomix Local]
    C -->|Remote URL| E[Run Repomix Remote]
    C -->|owner/repo| F[Run Repomix GitHub]
    D --> G[Repository Text]
    E --> G
    F --> G
    G --> H[Read Guidelines]
    H --> I[Token Count with Tiktoken]
    I --> J{Chunks Needed?}
    J -->|Single Chunk| K[Process Single Chunk]
    J -->|Multiple Chunks| L[Chunk Iterator]
    L --> M[For Each Chunk]
    M --> N{First Chunk?}
    N -->|Yes| O[Generate Initial Rules]
    N -->|No| P[Update Existing Rules]
    O --> Q[Extract from cursorrules tags]
    P --> Q
    Q --> R{More Chunks?}
    R -->|Yes| M
    R -->|No| S[Write Final .rules.mdc]
    K --> S
    S --> T[Output: repo-name.rules.mdc]
```

### Generate Command - Detailed Chunk Processing

```mermaid
sequenceDiagram
    participant User
    participant CLI
    participant Chunker
    participant Anthropic
    participant FileSystem

    User->>CLI: rulefy repo-path --chunk-size 100000
    CLI->>FileSystem: Run repomix
    FileSystem-->>CLI: Repository text
    CLI->>Chunker: Calculate tokens
    Chunker-->>CLI: Token count: 250,000
    CLI->>User: Cost estimate: $0.75
    User->>CLI: Confirm (y)

    loop For each chunk (1-3)
        CLI->>Chunker: Get chunk N
        Chunker-->>CLI: Chunk text
        CLI->>Anthropic: Generate/Update prompt
        Anthropic-->>CLI: Response with cursorrules
        CLI->>FileSystem: Save intermediate chunk_N.md
        alt Chunk delay > 0
            CLI->>CLI: Sleep N seconds
        end
    end

    CLI->>CLI: Extract final cursorrules
    CLI->>FileSystem: Write .rules.mdc
    FileSystem-->>User: Generated rules file
```

---

## 2. Categorize Command - Full Pipeline

```mermaid
graph TD
    A[Input: chunks-dir] --> B[Extract Insights]
    B --> C{Chunk Count >= Threshold?}
    C -->|Yes| D[Aggregation Flow]
    C -->|No| E[Direct Categorization]

    D --> F[Cluster Insights]
    F --> G[Compute Jaccard Similarity]
    G --> H[Group by Similarity]
    H --> I[Generate Cluster Labels]
    I --> J[Build Aggregation Prompt]
    J --> K[LLM: Generate Synthesis]
    K --> L[Detect Conflicts]
    L --> M[Preserve Examples]
    M --> N[Write Aggregation Artifacts]
    N --> O[Categorization Flow]

    E --> O
    O --> P[Build Categorization Prompt]
    P --> Q[LLM: Generate Categories]
    Q --> R[Map to Industry Standards]
    R --> S[For Each Category]
    S --> T[Build Rule Synthesis Prompt]
    T --> U[LLM: Generate Rule]
    U --> V[Write category.rules.mdc]
    V --> W{More Categories?}
    W -->|Yes| S
    W -->|No| X[Write Category Manifest]
    X --> Y{Generate Charter?}
    Y -->|Yes| Z[Charter Flow]
    Y -->|No| AA[Write Run Manifest]
    Z --> AA
    AA --> AB[Update Latest Symlink]
    AB --> AC[Output: Run Directory]
```

### Aggregation Subprocess

```mermaid
graph LR
    A[ChunkInsights Array] --> B[Extract Keywords]
    B --> C[Compute Jaccard Matrix]
    C --> D[Cluster by Threshold]
    D --> E[Select Representatives]
    E --> F[Build LLM Prompt]
    F --> G[Anthropic API]
    G --> H[Parse Response]
    H --> I[Extract Conflicts]
    H --> J[Extract Examples]
    H --> K[Generate Summary MD]
    I --> L[AggregatedSummary]
    J --> L
    K --> L
    L --> M[Write Artifacts]
    M --> N[summary.md]
    M --> O[clusters.json]
    M --> P[stats.json]
    M --> Q[sources.json]
```

---

## 3. Aggregate Command Flow

```mermaid
graph TD
    A[Input: chunks-dir] --> B[Extract Insights]
    B --> C[Cluster Insights]
    C --> D[Build Aggregation Prompt]
    D --> E[LLM: Generate Synthesis]
    E --> F[Parse Aggregated Summary]
    F --> G[Write Aggregation Artifacts]
    G --> H[Update Run Manifest]
    H --> I[Output: Aggregation Directory]
```

---

## 4. Charter Generation Flow

```mermaid
graph TD
    A[Input: runId or latest] --> B[Resolve Run]
    B --> C[Load Aggregation Artifacts]
    C --> D[Load Category Summaries]
    D --> E[Build Charter Context]
    E --> F{Include Aggregated Summary?}
    F -->|Yes| G[Add Summary MD]
    F -->|No| H[Skip Summary]
    G --> H
    H --> I{Include Clusters?}
    I -->|Yes| J[Add Cluster Highlights]
    I -->|No| K[Skip Clusters]
    J --> K
    K --> L{Include Category Directory?}
    L -->|Yes| M[Add Category List]
    L -->|No| N[Skip Directory]
    M --> N
    N --> O[Build Charter Prompt]
    O --> P[LLM: Generate Charter]
    P --> Q[Write overarching.rules.mdc]
    Q --> R[Update Run Manifest]
    R --> S[Output: Charter File]
```

---

## 5. Install Command Flow

```mermaid
graph TD
    A[Input: runId, filters] --> B[Resolve Run Selection]
    B --> C{Run Approved?}
    C -->|No| D{Force Flag?}
    D -->|No| E[Error: Not Approved]
    D -->|Yes| F[Continue]
    C -->|Yes| F

    F --> G[Collect Rule Artifacts]
    G --> H{Apply Filters}
    H -->|Charter Only| I[Collect Charter]
    H -->|Categories Only| J[Collect Categories]
    H -->|Include IDs| K[Filter by IDs]
    H -->|Groups| L[Filter by Groups]
    H -->|None| M[Collect All]

    I --> N[Create Install Plan]
    J --> N
    K --> N
    L --> N
    M --> N

    N --> O{Dry Run?}
    O -->|Yes| P[Print Plan]
    O -->|No| Q{Backup Enabled?}

    Q -->|Yes| R[Create Backup]
    Q -->|No| S[Apply Plan]
    R --> S

    S --> T[Copy New/Updated Files]
    T --> U{Prune Stale?}
    U -->|Yes| V[Delete Stale Files]
    U -->|No| W[Skip Deletion]
    V --> X[Update Run Manifest]
    W --> X
    X --> Y[Output: Installed Rules]
    P --> Z[Output: Plan Preview]
```

### Install Plan Generation

```mermaid
graph LR
    A[Source Artifacts] --> B[Compute Hashes]
    C[Target Directory] --> D[Scan Existing]
    D --> E[Compute Hashes]
    B --> F[Compare Hashes]
    E --> F
    F --> G{Hash Match?}
    G -->|Yes| H[Action: noop]
    G -->|No| I{File Exists?}
    I -->|Yes| J[Action: update]
    I -->|No| K[Action: add]

    L[Prune Stale Flag] --> M{Enabled?}
    M -->|Yes| N[Find Orphaned Files]
    N --> O[Action: remove]
    M -->|No| P[Skip]

    H --> Q[Install Plan]
    J --> Q
    K --> Q
    O --> Q
    P --> Q
```

---

## 6. Prompt Command - Targeted Generation

```mermaid
graph TD
    A[Input: request, run, options] --> B[Load Run Context]
    B --> C[Build Category Profiles]
    C --> D[Match Request to Profiles]
    D --> E[Score and Rank Matches]

    E --> F{Context Sources}
    F -->|Aggregated| G[Load Aggregated Summary]
    F -->|Categorized| H[Load Category Rules]
    F -->|Chunks| I[Load Chunk Insights]
    F -->|Spec| J[Load Spec Segments]
    F -->|Repo Scan| K[Scan Repository]

    G --> L[Context Segments Array]
    H --> L
    I --> L
    J --> L
    K --> L

    L --> M{Use Embeddings?}
    M -->|Yes| N[Compute Embeddings]
    M -->|No| O[Keyword Scoring]
    N --> P[Rank by Similarity]
    O --> P

    P --> Q[Apply Token Budget]
    Q --> R[Select Top Segments]

    R --> S[Find Existing Rules]
    S --> T[Score Existing Rules]
    T --> U{High Match Found?}
    U -->|Yes| V{Force New?}
    V -->|Yes| W[Mode: Create]
    V -->|No| X[Mode: Update]
    U -->|No| W

    W --> Y[Build Create Prompt]
    X --> Z[Build Update Prompt]

    Y --> AA[LLM: Generate Rule]
    Z --> AA

    AA --> AB{Enable Critique?}
    AB -->|Yes| AC[Build Critique Prompt]
    AB -->|No| AD[Skip Critique]
    AC --> AE[LLM: Critique Rule]
    AE --> AD

    AD --> AF[Validate Rule]
    AF --> AG[Write Artifacts]
    AG --> AH[Update Run Manifest]
    AH --> AI[Output: Generated Rule]
```

### Context Selection Algorithm

```mermaid
sequenceDiagram
    participant Request
    participant Profiler
    participant Scorer
    participant Budget
    participant Result

    Request->>Profiler: User request text
    Profiler->>Profiler: Extract keywords
    Profiler->>Profiler: Tokenize

    loop For each category
        Profiler->>Scorer: Match keywords
        Scorer-->>Profiler: Score
    end

    Profiler->>Scorer: Rank categories

    loop For each context type
        Scorer->>Budget: Add segment
        Budget->>Budget: Check token limit
        alt Within budget
            Budget-->>Scorer: Accept
        else Over budget
            Budget-->>Scorer: Reject
        end
    end

    Scorer->>Result: Selected segments
    Result->>Result: Sort by score
    Result-->>Request: Context array
```

---

## 7. Specs Registration Flow

```mermaid
graph TD
    A[Input: specPath, metadata] --> B{Document Type?}
    B -->|JSON| C[Parse Docsearch JSON]
    B -->|Markdown| D[Parse Markdown]
    B -->|Auto| E[Infer from Extension]

    E --> C
    E --> D

    C --> F[Extract Structure]
    D --> F

    F --> G[Chunk Document]
    G --> H[Generate Segment IDs]
    H --> I[Extract Metadata]
    I --> J[Build Manifest]
    J --> K[Write Manifest]
    K --> L[Write Segments]
    L --> M[Generate Guidance]
    M --> N[Map to Categories]
    N --> O[Write Guidance File]
    O --> P[Output: Spec Registry]
```

---

## 8. Review Command Flow

```mermaid
graph TD
    A[Input: runId, options] --> B[Load Runs Manifest]
    B --> C{List Flag?}
    C -->|Yes| D[Display All Runs]
    C -->|No| E[Resolve Run]

    E --> F{Show Flag?}
    F -->|Yes| G[Read Aggregation Summary]
    G --> H[Display Summary]
    F -->|No| I[Skip Display]

    H --> I
    I --> J{Note Provided?}
    J -->|Yes| K[Append Note to Manifest]
    J -->|No| L[Skip Note]

    K --> L
    L --> M{Status Provided?}
    M -->|Yes| N[Update Status]
    M -->|No| O[Skip Status]

    N --> O
    O --> P{Changes Made?}
    P -->|Yes| Q[Write Manifest]
    P -->|No| R[No Changes]

    Q --> S[Output: Updated Manifest]
    D --> T[Output: Run List]
    R --> U[Output: Run Info]
```

---

## Cross-Command Data Dependencies

```mermaid
graph LR
    A[Generate] -->|Creates| B[Chunks Directory]
    B -->|Input to| C[Categorize]
    C -->|Creates| D[Run Directory]
    D -->|Contains| E[Aggregation]
    D -->|Contains| F[Categorized Rules]
    D -->|Contains| G[Charter]

    C -->|Updates| H[Runs Manifest]

    I[Aggregate] -->|Creates| E
    I -->|Updates| H

    J[Charter] -->|Reads| E
    J -->|Reads| F
    J -->|Creates| G
    J -->|Updates| H

    K[Install] -->|Reads| H
    K -->|Reads| D
    K -->|Writes to| L[.cursor/rules]
    K -->|Updates| H

    M[Prompt] -->|Reads| E
    M -->|Reads| F
    M -->|Reads| N[Spec Registry]
    M -->|Creates| O[Prompted Rules]
    M -->|Updates| H

    P[Specs] -->|Creates| N

    Q[Review] -->|Reads| H
    Q -->|Reads| E
    Q -->|Updates| H
```

---

## Data Transformation Pipeline

### From Repository to Rules

```mermaid
graph TD
    A[Raw Repository Files] -->|repomix| B[Repository Text]
    B -->|chunking| C[Text Chunks]
    C -->|LLM analysis| D[ChunkInsights]
    D -->|clustering| E[Clusters]
    E -->|LLM aggregation| F[AggregatedSummary]
    F -->|LLM categorization| G[CategoryDefinitions]
    G -->|LLM synthesis| H[.rules.mdc Files]
    F -->|LLM charter| I[overarching.rules.mdc]
    H -->|installation| J[.cursor/rules Directory]
    I -->|installation| J
```

### Metadata Flow

```mermaid
graph LR
    A[User Input] --> B[Command Options]
    B --> C[Run Creation]
    C --> D[RunManifestEntry]
    D --> E[runs.json]

    F[Processing Stats] --> D
    G[Cost Data] --> D
    H[Timestamps] --> D

    D --> I[Review Updates]
    I --> E

    D --> J[Installation Notes]
    J --> E

    D --> K[Prompted Rules]
    K --> E
```

---

## Storage Structure Evolution

```mermaid
graph TD
    A[Initial State] --> B[After Generate]
    B[repo-output/repo.rules.mdc]

    A --> C[After Categorize]
    C --> D[rulefy_rules/]
    D --> E[run-YYYYMMDD-HHMMSS/]
    E --> F[aggregation/]
    E --> G[categorized/]
    E --> H[charter/]
    D --> I[manifests/runs.json]
    D --> J[latest -> run-YYYYMMDD-HHMMSS]

    E --> K[After Prompt]
    K --> L[prompted/]
    L --> M[timestamp-slug/]

    A --> N[After Specs Register]
    N --> O[rulefy_specs/]
    O --> P[spec-id/]
    P --> Q[manifest.json]
    P --> R[segments/]
    P --> S[guidance.json]

    A --> T[After Install]
    T --> U[.cursor/rules/]
    U --> V[project-name/]
    V --> W[overarching.rules.mdc]
    V --> X[category-*.rules.mdc]
```

---

## Token Budget Management

```mermaid
graph TD
    A[Total Budget] --> B[Context Selection]
    B --> C{Aggregated Summary}
    C -->|Available| D[Allocate Tokens]
    C -->|Unavailable| E[Skip]

    D --> F{Budget Remaining?}
    E --> F

    F -->|Yes| G{Categorized Rules}
    F -->|No| H[Truncate Lower Priority]

    G -->|Available| I[Allocate Tokens]
    G -->|Unavailable| J[Skip]

    I --> K{Budget Remaining?}
    J --> K

    K -->|Yes| L{Chunk Insights}
    K -->|No| H

    L -->|Available| M[Allocate Tokens]
    L -->|Unavailable| N[Skip]

    M --> O{Budget Remaining?}
    N --> O

    O -->|Yes| P{Spec Segments}
    O -->|No| H

    P -->|Available| Q[Allocate Tokens]
    P -->|Unavailable| R[Skip]

    Q --> S[Final Context]
    R --> S
    H --> S
```

---

## Concurrency Opportunities for Go Migration

### Current Sequential Processing

```mermaid
graph LR
    A[Chunk 1] --> B[LLM Call 1]
    B --> C[Chunk 2]
    C --> D[LLM Call 2]
    D --> E[Chunk 3]
    E --> F[LLM Call 3]
```

### Proposed Parallel Processing

```mermaid
graph TD
    A[Chunk Queue] --> B[Worker 1]
    A --> C[Worker 2]
    A --> D[Worker 3]

    B --> E[LLM Pool]
    C --> E
    D --> E

    E --> F[Results Channel]
    F --> G[Ordered Results]
```

### Pipeline Architecture

```mermaid
graph LR
    A[Input Stage] -->|Channel| B[Chunk Stage]
    B -->|Channel| C[Analysis Stage]
    C -->|Channel| D[Aggregation Stage]
    D -->|Channel| E[Output Stage]

    F[Error Channel] --> G[Error Handler]
    B -.->|Errors| F
    C -.->|Errors| F
    D -.->|Errors| F
```

---

## Summary

These data flow diagrams provide comprehensive visualizations of:

1. **Command Flows:** How each command processes input to output
2. **Data Transformations:** How data evolves through the pipeline
3. **Dependencies:** How commands interact and share data
4. **Storage Evolution:** How the file system state changes
5. **Concurrency Patterns:** Opportunities for parallel processing in Go

These diagrams serve as blueprints for the Go implementation, ensuring that all data paths are preserved and optimized during migration.
