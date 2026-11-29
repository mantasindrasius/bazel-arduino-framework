# Development Documentation

## Purpose

The development doc is `docs/architecture.md`: the **stable, read-only technical reference** for
how the rules work inside. It:

1. Describes the rule and repository-rule structure, the toolchain model, and the hermeticity design
2. Records the technical decisions behind the module
3. Is **NOT modified directly** — changes come through a changeset (see [Changeset Workflow](#changeset-workflow))
4. Complements the **feature docs** ([feature-doc.md](./feature-doc.md)): the "how" to their "what"

## Relationship with Feature Documentation

**Feature docs** (`docs/features/<feature>.md`, `README.md`) define **WHAT** the module offers:
the consumer-facing API, the use cases and the acceptance criteria.

**`docs/architecture.md`** defines **HOW** it works:
- Rule and repository-rule structure under `cc/` and `cc/private/`
- How a compiler archive becomes a registered toolchain
- How hermeticity is kept (no host compiler, headers or libc)
- Integration with `rules_cc` and the example workspaces

Feature docs link to `docs/architecture.md` for the how; `docs/architecture.md` links to feature
docs for the product context. Changesets bridge the two by tracking the technical change a feature
needs.

## Content Guidelines

- Keep it concise; one concern per section
- Describe the design as it stands — never the history (history is `docs/changelog/` and `docs/changesets/`)
- Name the file and rule a statement is about, so a reader can find it
- No process instructions (for example "use TDD")

## Changeset Workflow

**CRITICAL**: Stable docs are **read-only**. Changes come through a **changeset**.

**Changeset** = delta between documentation State A (before the change) and State B (after it).

```
Feature requirement → Create changeset → Implement → Wrap changeset → Update stable docs
```

**Location**: `docs/1-WIP/YYYY-MM-DD-changeset-name.md`

**Full structure, requirements and lifecycle**: [the changeset structure](/.agents/skills/pr-lifecycle/references/changeset.md).

### Changeset Lifecycle

1. **Created** by a planning command (`/plan-red`, `/plan-ft-dev`): the changeset carries `## Workflow` rows from a preset in [the `pr-lifecycle` skill](../../pr-lifecycle/SKILL.md)
2. **In progress**: each `## Workflow` row is closed by the command that runs it; its TODOs are ticked
3. **Complete**: no open TODO under the rows before Wrap
4. **Wrapped** (`/wrap-context-docs`): applied to the stable docs, then **deleted** (not archived). Delete `{slug}-initial-discovery.md` too — do not merge it into the stable docs

## Change History

`/wrap-context-docs` writes a **new file** when it wraps a changeset: `docs/changesets/YYYY-MM-DD-<slug>.md`.
Never append to a shared file.

```markdown
# Pin wasi-sdk archive by integrity

**Date:** 2026-01-22
**Type:** Bug Fix

Fixed the wasi-sdk repository rule accepting an unpinned archive.
```

**Rules**:
- **Filename**: ISO date of the wrap, then a slug that names what landed (not `update` or `fix`)
- **One file per wrapped changeset**; no index file — the date prefix is the chronology
- **An existing history file is never rewritten**
- **Nothing links in.** No stable doc references an individual entry, in any form (link, trailer, or bare path in backticks). If a fact still matters, write the **fact** into the stable doc in State B. Links out of an entry (to PRs, stable docs) are free
- **No file references** to the deleted changeset
- **Past tense** — "Fixed X", "Added Y"
- **Type**: `Feature`, `Bug Fix`, `Refactor`, `Infra`

## Acceptance Tests

Acceptance tests define what "done" looks like for a changeset. Here they are Bazel targets:
a `cc_test`, an `sh_test` that checks a produced binary, or an example workspace run by
`tests/run_examples.sh <example>`. Format and examples:
[the changeset structure](/.agents/skills/pr-lifecycle/references/changeset.md).

## Best Practices

### Do
- Keep `docs/architecture.md` accurate to the code on `main`
- Always create a changeset for a doc update
- Keep changesets timing-agnostic (milestones, not deadlines)
- Update acceptance tests as implementation progresses

### Don't
- Don't edit `docs/architecture.md` directly in a change that has a changeset
- Don't create a changeset without an affected-files list
- Don't skip acceptance criteria in a changeset
- Don't modify a changeset after wrapping
- Don't create nested READMEs — use `README.md` or the docs

## Related

- [feature-doc.md](./feature-doc.md) — what the module offers
- [the PRD guide](/.agents/skills/pr-lifecycle/references/prd.md)
- [the changeset structure](/.agents/skills/pr-lifecycle/references/changeset.md)
- [plan-ft-dev](/.agents/commands/plan-ft-dev.md) — creates the changeset
- `/wrap-context-docs` — applies the changeset to the stable docs
