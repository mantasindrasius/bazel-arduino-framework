---
description: PRD (Product Requirements Document) structure, workflow, and requirements for tracking feature requirement changes
---
# PRD (Product Requirements Document) Standards

## Purpose

PRD documents track requirement changes to existing features without modifying the stable feature
docs first. They provide:

1. **Historical context** - Shows how requirements evolved over time
2. **Audit trail** - Clear record of what changed, when, and why
3. **Multi-feature tracking** - Can affect several feature docs in one PRD
4. **Traceability** - Links all affected features and their specific changes

## When to Create a PRD Document

Create a PRD document when:
- Requirements change for an existing feature
- New capabilities are added to an existing feature
- Scope is reduced or expanded
- Technical approach changes significantly
- Multiple features are affected by related changes

**CRITICAL**: Never modify stable feature docs when requirements change. Always create a PRD document.

## PRD Document Location

**Directory**: `docs/1-WIP/`

**Naming Convention**: `PRD-YYYY-MM-DD-feature-name.md`

**Examples**:
- `docs/1-WIP/PRD-2026-01-05-wasi-toolchain.md`
- `docs/1-WIP/PRD-2026-02-15-sysroot-overrides.md`

## PRD Document Template

```
# [Feature Name] - PRD

**Date**: YYYY-MM-DD
**PRD Type**: Enhancement | Bug Fix | Requirement Update | Technical Improvement

## Affected Features

**CRITICAL**: List ALL feature documents affected by this PRD:

- **Primary Feature**: [Toolchains](../features/toolchains.md) - Description of primary changes
- **Related Feature**: [Feature Name](../features/related-feature.md) - Description of secondary impact

## Summary
Brief description of what is changing across the affected features.

## Background
Why this PRD is needed.

## Proposed Changes

### What's Changing
- List specific changes to requirements for each affected feature
- Include new capabilities or removed capabilities
- Note any change to the user-facing API (`README.md`)
- Cross-reference affected feature documents

### What's Staying the Same
- List what remains unchanged in affected features
- Provide context for stability

## Impact Analysis

### Technical Impact
- Code changes required (per affected feature)
- Dependencies affected (`bazel_dep`, compiler archives)
- Integration points affected (consumer modules, example workspaces)

### User Impact
- Changes to the rules or module extension a consumer calls
- Breaking changes
- Migration steps for consumers

## Implementation Plan
1. Step-by-step plan referencing affected features
2. Testing approach for each affected feature
3. Rollout (release, consumer migration) if applicable

## Acceptance Criteria
- [ ] Updated requirement 1 ([Toolchains](../features/toolchains.md))
- [ ] Updated requirement 2 ([Related Feature](../features/related-feature.md))
- [ ] Tests passing for all affected features

## References

### Affected Features (Complete List)
- [Feature 1](../features/feature-1.md) - Specific changes
- [Feature 2](../features/feature-2.md) - Specific changes

### Related Documentation
- Related issues: [links]
```

## Change History for Feature Documents

### Purpose

Track the history of changes applied to a feature document in release note style. This provides
traceability without cluttering the feature doc or linking to deleted source files.

The traceability runs **one way**. Entries point outward at PRs and stable docs; stable docs never
point back at entries — see **Rules** below.

### When Added

`/wrap-context-docs` writes a **new file** under `docs/changelog/` when a PRD is applied. Do not
append to a shared changelog.

### Location

**Directory**: `docs/changelog/`

Each wrapped PRD is its own file, named `YYYY-MM-DD-short-description.md`. Do **not** append to a
shared `changelog.md` — that file conflicts on every parallel wrap.

### Format

```markdown
# Wasi Toolchain

**Date:** 2026-01-05
**Feature:** Toolchains

Added a wasi-sdk toolchain with a wasm sysroot and a `wasi` example workspace.
```

### Guidelines

**Filename**: `YYYY-MM-DD-kebab-case-slug.md` — ISO date of the wrap, then a slug that names the
change (what landed, not `update` or `fix`). Unique in that directory.

**Rules**:
- **One file per wrapped PRD** — never append to a shared changelog
- **No index file** that lists every entry — directory order by the date prefix is the chronology
- **An existing history file is never rewritten.**
- **Nothing links in.** An entry is terminal: no stable document — a feature doc, `AGENTS.md`,
  `README.md`, `docs/architecture.md` — may reference an individual entry, in any form (`See
  [changelog/…](…)`, a parenthetical, a "Change History" list, or a **bare path in backticks** —
  the test is what it points at, not how it is spelled). A single link to the `changelog/`
  **directory** is the only permitted mention. An entry records one dated delta, so a document
  stating current behaviour that links to one goes stale as soon as a later entry supersedes it;
  if the fact still matters, write the fact into the stable doc in State B. The entry itself may
  cite PRs, stable docs and other entries freely
- **Feature name in the `**Feature:**` field**, not as an H2 grouping header
- **No file references** — source PRDs are deleted after wrapping. The one exception is the
  **Deferred answers** block (`/wrap-context-docs` step 7c): the Product deferred-answer records
  this change left open, by backticked path, each with its question and decision, so the release
  note says which of its behaviours the developer has not reviewed yet
- **Past tense** — "Added X", "Enhanced Y", "Removed Z"

## PRD Lifecycle

### 1. Created

**When**: Requirements change for existing features

**Command**: `/plan-red` (creates the PRD document)

**Content**:
- List all affected features
- Describe what's changing and what's staying the same
- Impact analysis (technical and user)
- Implementation plan
- Acceptance criteria

### 2. In Progress

**Status**: 🚧 In Progress

**Activities**:
- Implementation based on updated requirements
- Update acceptance criteria checkboxes as work progresses
- Track testing for each affected feature
- Document any discovered issues or additional impacts

### 3. Complete

**Status**: ✅ Complete

**Criteria**:
- All acceptance criteria checked
- All affected features implemented
- Tests passing for all affected features
- Documentation updated

### 4. Wrapped

**Command**: `/wrap-context-docs` (applies the PRD to feature docs)

**Actions**:
1. Applies changes to all affected feature documents
2. Writes `docs/changelog/YYYY-MM-DD-short-description.md` for this PRD
3. **Deletes** the PRD document (not archived)
4. Updates any related changeset documents

**Result**: PRD document deleted, feature documents updated, changelog file written

## Preserving History

**CRITICAL PRINCIPLE**: Never modify stable feature docs directly when requirements change.

**How?**
1. Create the PRD document in `docs/1-WIP/`
2. List all affected features
3. Describe changes without modifying the stable docs
4. Implement changes based on the PRD
5. Use `/wrap-context-docs` to apply the PRD and delete it

**Nothing links to a PRD.** No stable document — a feature doc, a changelog entry, `README.md`,
`AGENTS.md`, `docs/architecture.md` — references a PRD in `1-WIP/`, by link or by path
(`AGENTS.md` § Docs layout). The PRD points out at the features it affects; the reverse link would
die at wrap.

## Multi-Feature PRDs

### When to Use

Use a single PRD document when:
- Changes affect multiple related features
- A technical approach change impacts multiple features
- Refactoring affects feature boundaries

### Structure for Multi-Feature PRDs

```
## Affected Features

**CRITICAL**: List ALL feature documents affected by this PRD:

### Primary Features
- **[Toolchains](../features/toolchains.md)** - Major changes to core functionality
- **[Platforms](../features/platforms.md)** - New constraint values

### Secondary Features
- **[Examples](../features/examples.md)** - New example workspace documented

### Dependencies
- **[Sysroots](../features/sysroots.md)** - No code changes, but updated usage examples
```

### Impact Analysis for Multi-Feature PRDs

```
Break down impact by feature:
## Impact Analysis

### Toolchains Impact
- **Technical**: Code changes to `cc/private/toolchain_repo.bzl`
- **User**: New `wasi` archive kind in the module extension

### Platforms Impact
- **Technical**: New constraint values
- **User**: Consumers can target wasm in `--platforms`
```

## Best Practices

### Do's ✅
- Always list ALL affected features
- Create the PRD before implementing changes
- Cross-reference all affected feature documents
- Include impact analysis for each affected feature
- Preserve stable feature docs unchanged until the wrap
- Use clear PRD types (Enhancement, Bug Fix, etc.)
- Update acceptance criteria as work progresses

### Don'ts ❌
- Don't modify stable feature docs when requirements change
- Don't create a PRD without listing affected features
- Don't skip impact analysis
- Don't forget the User Impact section
- Don't create PRDs for brand-new features with no existing doc; write the feature doc at wrap
- Don't mix unrelated changes in one PRD

## Related

- `references/changeset.md` — the changeset the PRD drives
- `.agents/commands/wrap-context-docs.md` — applies the PRD to feature docs and deletes it
- `.agents/skills/planning/SKILL.md` — planning flow

```
Requirements change → Create PRD → Implement → Wrap → Updated feature docs
```

## Examples

### Example 1: Single Feature PRD

**File**: `docs/1-WIP/PRD-2026-01-05-wasi-toolchain.md`

**Affected**: `docs/features/toolchains.md`

**Type**: Enhancement

**Changes**: Added a wasi-sdk toolchain and wasm sysroot

**Impact**: Changes to `cc/extensions.bzl` and `cc/private/toolchain_repo.bzl`; new `examples/wasi/`

### Example 2: Multi-Feature PRD

**File**: `docs/1-WIP/PRD-2026-02-10-sysroot-overrides.md`

**Affected**: Multiple features
- `docs/features/toolchains.md` (primary)
- `docs/features/sysroots.md` (secondary)

**Type**: Technical Improvement

**Changes**: Consumers can override the sysroot archive

**Impact**: New attribute on the module extension tag; no breaking change
