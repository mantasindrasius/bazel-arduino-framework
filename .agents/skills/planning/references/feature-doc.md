# Feature Documentation Standards

## Purpose

1. Feature docs hold **high-level requirements** with minimal implementation detail
2. They are the meeting point between the developer, the module's consumers and the assistant
3. Each carries **acceptance criteria**, checked (done) and unchecked (remaining)

This module is a **technical product**: its consumers are other Bazel modules. Its "user
interface" is the consumer's `MODULE.bazel` and `BUILD` files. A feature doc describes that
surface and the guarantees behind it, not the implementation.

## Structure

```
README.md                    ← user-facing API: how a consumer uses the module
docs/
├── features/<feature>.md    ← one stable feature doc per capability (e.g. toolchains.md)
├── 1-WIP/                   ← PRDs for requirement changes, only while the PR is a draft
└── changelog/               ← one entry per wrapped PRD
```

### `README.md`
- What the module is, in 2-3 sentences
- The consumer-facing API: module extension tags, rules, attributes — with a minimal example
- Links to every feature doc
- One link to the `docs/changelog/` **directory**, never to an entry in it
- No link to anything in `1-WIP/`

### `docs/features/<feature>.md`
- Requirements and acceptance criteria for one capability
- Flat directory; one file per feature; name it after the capability

### `docs/changelog/`
- One file per wrapped PRD: `YYYY-MM-DD-<slug>.md`, release-note style
- **Terminal — nothing links in.** No stable doc references an individual entry, in any form.
  An existing entry is never rewritten. If a fact still matters, write the fact into the stable doc
- Format: [the PRD guide](/.agents/skills/pr-lifecycle/references/prd.md)

### `docs/1-WIP/`
- PRDs (requirement updates). Nothing stable links in; find them by listing the directory

## Feature Document Template

```markdown
# [Feature Name]

## Overview
What the feature offers a consumer (2-3 sentences).

## Technical Context

### Problem Statement
What a consumer cannot do today, or does badly.

### Target Consumers
- **Consumer type**: e.g. a firmware project cross-compiling with an Arduino/ESP32 gcc
- **Integration point**: where the consumer touches it (`MODULE.bazel`, `BUILD`, `.bazelrc`)

## Requirements

### Core Capabilities
The rules, tags and attributes the feature adds.

### Developer Experience
- Clear attribute names and error messages
- A minimal working example

### Hermeticity
What the feature guarantees about the host (no host compiler, headers or libc).

## API

### Module extension tags / rules
- `toolchain.<tag>(...)`: description

## Integration Example

```starlark
# MODULE.bazel — a minimal consumer
```

## Acceptance Criteria

### Functional
- [ ] Example `examples/<name>/` builds and its tests pass
- [ ] `//examples/<name>:<target>_test` passes

### Hermeticity
- [ ] A built binary names no host path or host libc

## Related Documentation
- [Architecture](../architecture.md)
```

Optional sections: **Risks**, **Dependencies** (compiler archives and their pins).

## Acceptance Criteria Format

```markdown
- ✅ **Completed**: description
- 🚧 **In progress**: description
- ❌ **Blocked**: description (reason)
- [ ] **Pending**: description
```

## Best Practices

### Do
- Keep feature docs on requirements, not implementation
- Update acceptance criteria as work progresses
- Add every new feature doc to the `README.md` list
- Create a PRD for a requirement update ([the PRD guide](/.agents/skills/pr-lifecycle/references/prd.md))

### Don't
- Don't put implementation detail (rule internals) here — it belongs in `docs/architecture.md`
- Don't modify a feature doc directly when requirements change — use a PRD
- Don't skip acceptance criteria

## Related

- [the PRD guide](/.agents/skills/pr-lifecycle/references/prd.md)
- [dev-doc.md](./dev-doc.md) — `docs/architecture.md`, the how
- [the changeset structure](/.agents/skills/pr-lifecycle/references/changeset.md)
- `/plan-ft-dev` — creates a changeset from a feature or PRD
- `/wrap-context-docs` — applies PRDs to feature docs

```
Feature requirement change → PRD → Changeset → Implementation → Wrap → Updated docs
```
