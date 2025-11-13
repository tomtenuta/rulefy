# Spec-Driven Targeted Prompting

Rulefy’s targeted prompting workflow now understands registered product specifications. Register a spec once, then reuse it across targeted rule runs to guarantee tone, structure, and validation that matches your source documentation.

## 1. Register a Specification

```bash
rulefy specs register docs/atuin_docs.json \
  --id atuin-desktop \
  --title "Atuin Desktop Spec" \
  --description "Executable runbook authoring guidance" \
  --tags atuin runbooks automation
```

`rulefy specs register` ingests Markdown or [docsearch-style JSON](https://www.algolia.com/doc/tools/crawler/json/) and writes an indexed registry:

```
rulefy_specs/
  atuin-desktop/
    manifest.json
    segments.json
    segments/
      doc-0001.md
      doc-0002.md
```

### Optional Metadata

Add `--metadata key=value` entries to control stricter validation:

| Key                       | Purpose                                                     |
| ------------------------- | ----------------------------------------------------------- |
| `requiredSections`        | Comma-separated headings that must exist in the rule        |
| `requiredKeywords`        | Terms that must appear in the rule body                     |
| `requiredCrossReferences` | Required `mdc:` cross references                            |
| `skipSpecMention`         | Set to `true` to disable the automatic “spec mention” check |

Example:

```bash
rulefy specs register docs/atuin_docs.json \
  --id atuin-desktop \
  --metadata requiredSections="Spec Overview,Collaboration" \
  --metadata requiredKeywords="runbook,block"
```

## 2. Generate a Spec-Aware Rule

Use the new prompt flags to pull spec context into the workflow:

```bash
rulefy prompt \
  --request "Create Atuin runbook development rule" \
  --run latest \
  --spec atuin-desktop \
  --spec-dir rulefy_specs \
  --spec-max-segments 6 \
  --auto-confirm \
  --provider mock
```

### Prompt Flags

| Flag                        | Description                                                    |
| --------------------------- | -------------------------------------------------------------- |
| `--spec <id>`               | Registered spec identifier to load                             |
| `--spec-dir <dir>`          | Override spec registry directory (defaults to `rulefy_specs/`) |
| `--spec-max-segments <num>` | Limit the number of spec segments added to the prompt context  |

## 3. What Changes in the Workflow?

- **Context Builder** – High-score spec segments are injected as `spec-segment` sources alongside run artifacts.
- **Seed Guidance** – Spec metadata informs tone, required sections, and cross references; category seeds merge with spec hints.
- **Plan View** – `rulefy prompt --with-plan` surfaces spec ID, selected segments, and tag metadata.
- **Validation** – Generated rules must mention the spec (unless disabled), include required headings, keywords, and cross references.
- **Critique Loop** – The optional critique step now instructs the reviewer to flag missing spec alignment.
- **Artifact Metadata** – Prompt manifests capture `specId`, spec segment IDs, and applied guidance for traceability.

## 4. Tips

- Store official docs (e.g., product manuals, style guides) as docsearch JSON for accurate segmentation.
- Combine spec metadata with category seed overrides to customize tone per product area.
- Use `--spec-max-segments` to balance spec coverage with run-derived context.
- Mock runs (`--provider mock`) honor spec validation, letting you iterate before spending tokens.

## 5. Troubleshooting

- **Spec not found** – Ensure the spec was registered under the same `--spec-dir`; use `rulefy specs register --force` to refresh.
- **Validation failures** – Review the error list printed after generation; missing sections or keywords are reported explicitly.
- **Large specs** – Register once, then tune `--spec-max-segments` to keep prompts within your context budget.

Specification-aware prompting keeps targeted rules authoritative, consistent, and immediately production-ready. Register your source docs once and reuse them for every future rule update.


