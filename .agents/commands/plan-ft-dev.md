---
description: Plan feature development by creating a changeset document
---
# Plan Feature Development

## Intent

The User intends to plan the technical implementation of a feature by creating a **changeset document** that describes the delta between current documentation state (State A) and target state (State B).

## Workflow row

This command follows the step contract in `.agents/skills/pr-lifecycle/SKILL.md`. It owns
the **Plan** row: of the infra preset always, and of any other preset when the changeset is planned
here rather than by that preset's row-1 command (the row's command then reads `/plan-ft-dev`). It
writes the changeset's `[wf]` rows from the preset for its `(Type, Behaviour)` pair, closes
**Plan** ✅ with the changeset path — for infra, plus the V3 command's recorded before-output — and
leaves every later row ⬜. It halts **Plan** ⛔ when the affected files or State B cannot be
determined from the code and the interview, or when an in-progress changeset conflicts (§ *Error
Handling*).

Writing the rows, it nests the plan-derived TODOs under the row that does them: milestones (Step 5)
and acceptance-test checkoffs (Step 6.3) under Green (or Implement); under Wrap the wrap
obligations (always `Verification executed — result recorded`) plus the optional `/pr-wrap` steps
this change needs (`/pr-wrap` § *Workflow row*, *Row TODOs*), which `/pr-wrap` may extend if scope grows.

**Row TODOs** (Plan) — seeded when the row starts; a re-run resumes at the first open one:
`Record initial discovery` · `Cross-check docs/todo/ and docs/code-issues/` ·
`State A, State B, Delta` · `Milestones and Testing Plan` · `Verification rung chosen` (infra: and
the V3 before-output recorded) · `Rows and their TODOs written`

## Key Concept: Changeset vs Stable Docs

**Stable docs** (`docs/architecture.md`, `docs/features/*.md`, `README.md`):
- **Read-only** reference for the current state
- Modified ONLY through changeset wrapping

**Changeset** (`docs/1-WIP/YYYY-MM-DD-changeset-name.md`):
- **Write-during-development** delta document
- Describes State A → State B transition
- Updated as implementation progresses
- Wrapped into the stable docs when complete

## Prerequisites

### 1. Feature Context (Optional but Recommended)

Feature or PRD documents may exist ([feature-doc.md](/.agents/skills/planning/references/feature-doc.md)):
- **Feature document**: `docs/features/<feature>.md`
- **PRD document**: `docs/1-WIP/PRD-YYYY-MM-DD-feature-name.md`
- **User-facing API**: `README.md`

If present, the changeset MUST reference these.

### 2. Existing Documentation

Read the current state of the affected parts:
- `docs/architecture.md`
- the relevant `docs/features/*.md`
- Related changesets: `docs/1-WIP/*.md` (check for conflicts)

### 3. Scope Identification

Identify what the change touches:
- Rules and repository rules: `cc/`, `cc/private/`
- Example workspaces: `examples/<name>/`
- Scripts and CI: `tests/run_examples.sh`, `.github/workflows/`

## Goals of this Step

### 1. Create Changeset Document

Start it per the `pr-lifecycle` skill § *Start a changeset* (`.agents/skills/pr-lifecycle/SKILL.md`). Beyond
the skill's list, this command's changeset carries:
- **Affected Files**: ALL files and docs with changes
- **Related Feature Docs**: Links to feature/PRD documents
- **Architecture Doc**: When the delta changes what `docs/architecture.md` describes, the update
  spec (`pr-lifecycle/references/changeset.md` §8) — the doc is never edited during development;
  `/wrap-context-docs` applies it
- **Implementation Milestones**: TODOs nested under the Green (or Implement) row
- **Complexity** stated in the planning summary too, so the developer can pick a model and effort level
- **Verification** at the highest rung it can reach (`pr-lifecycle/references/changeset.md` §9.5); a
  behaviour-preserving change records a **green** before-state — that is normal, not a gap
- **Testing Plan**: the Bazel tests that prove the change, and HOW they assert
- **Acceptance Tests**: Specific target list (WHAT to test)
- **Technical Debt**: Production readiness gaps

### 2. Focus on Technical Delta

**Do describe**:
- What changes in rules, attributes, repository rules
- Why these technical changes are needed
- How State B differs from State A

**Do NOT describe**:
- Development process steps ("first run tests, then...")
- Workflow instructions ("use TDD", "commit often")
- Timeline or deadlines

### 3. Close the Plan Row

Ask **before** writing the changeset — these gather input, they are not a review — only if:
- Unclear which files are affected
- Missing technical details about State A or State B
- Uncertainty about acceptance criteria

Once it is written there is no review: close the **Plan** row, and list in the summary
under **Decided without review** the Type/Behaviour and preset chosen, the Complexity score, the
Verification rung and the acceptance-test list.

### 4. No Code Changes (Yet)

This is **planning only**. No code modifications during changeset creation.

## Changeset Creation Process

### Step 1: Discovery

**MANDATORY** — the discovery companion comes first (§ *Start a changeset* step 3).

Use an Explore agent, or run Grep / Glob / Read yourself, with the dump contract from that
reference. Combined conclusions go at the **top** of the discovery file; each pass is a separate
`## Exploration N` section at the **tail**. Further passes append; they do not replace earlier ones.

```bash
ls docs/1-WIP/        # look for related in-progress changesets that might conflict
```

State A is distilled from the companion — do not paste grep traces into the changeset.

### Step 2: Analyze Current State (State A)

Document:
- Current rule and repository-rule structure (from `docs/architecture.md` and `cc/`)
- Current consumer API (from `README.md` and `docs/features/*.md`)
- Current behavior and limitations
- Which example workspaces exercise it
- Whether `docs/architecture.md` covers this change. If State B alters what it describes, the
  changeset's `## Technical Changes` carries the update spec (`pr-lifecycle/references/changeset.md` §8);
  the doc itself is updated only at wrap time

### Step 2b: Cross-check the Deferred-Work Records — MANDATORY

**Before writing the changeset**, and after State A. Load the `deferred-work` skill
(`.agents/skills/deferred-work/SKILL.md`) and scan the records for items sitting in this change's
path:

```bash
ls docs/deferred-answers/ 2>/dev/null          # #yolo decisions awaiting review
grep -rl -iE '(<rule>|<file>|<feature>)' docs/todo/
grep -rL 'Status:\*\* Resolved' docs/todo/
ls docs/code-issues/ 2>/dev/null
grep -rl '<file-you-will-edit>' docs/code-issues/
```

Give every relevant hit a verdict — ⛔ blocking / ⚠ during / ℹ answered / — unrelated — and write
them into the changeset's `## Prerequisites` (`pr-lifecycle/references/changeset.md` §2.5). A ⛔ blocking item also earns
a TODO under the row that clears it.

Discovering one of these during `/green` is late — by then the only options are to work around it,
silently make it worse, or stop.

### Step 3: Define Target State (State B)

Document:
- Target rule structure (how it will change)
- New/modified attributes, tags, rules
- New behaviors and capabilities
- Updated example workspaces

### Step 4: Map the Delta

```markdown
#### cc/extensions.bzl
- **API**: New tag `toolchain.sysroot` added
- **Implementation**: Archive extraction moved into the repository rule

#### examples/zig
- **Tests**: New `sh_test` checks that the binary names no host path
```

### Step 5: Define Milestones

Break implementation into measurable milestones, nested under the Green (or Implement) row:
```markdown
- [wf 3] ⬜ `/green` Green — implement until every red test passes ·
  - [ ] Milestone 1: Add the `sysroot` tag to `cc/extensions.bzl`
  - [ ] Milestone 2: Wire it through `cc/private/toolchain_repo.bzl`
  - [ ] Milestone 3: Update the `examples/zig` workspace
  - [ ] Milestone 4: Update acceptance tests
```

### Step 6: Plan Testing Strategy

**CRITICAL**: Take extra time to plan the tests. This is where you ensure the change is proven on first push.

#### 6.1: Choose the Test Kind

Tests here are Bazel tests. Pick the smallest that proves the behaviour:

- **`cc_test`** — builds and runs with the toolchain; proves the compiler, headers and libs work
- **`sh_test`** (from `rules_shell`) — inspects a produced binary (`file`, `readelf`, `nm`,
  `strings`); proves hermeticity, target architecture, or that no host path leaked in
- **Example workspace** under `examples/<name>/`, run by `tests/run_examples.sh <name>` — proves a
  consumer can use the module end to end

The PR's tests: `AGENTS.md` § Toolchain.

#### 6.2: Analyze Testing Requirements

- **Scope boundaries**: What changes? (a rule, an attribute, a repository rule, an archive pin)
- **Entry point**: Which target does the test build?
- **Dependencies**: Which compiler archive does it download? Is it pinned?
- **Verifiable outcomes**: Concrete results (exit code, binary format, symbols, embedded paths)

Example:
```
Kind: sh_test

Entry point: //examples/wasi:hello (a cc_binary)
Scope: The produced binary is a wasm module built with wasi-sdk

Outcomes to verify:
  - `file` reports WebAssembly
  - `strings` finds no host path
```

#### 6.3: Define Acceptance Tests

List the specific tests to implement (each is also a TODO under the Green row, ticked when it passes):

```markdown
## Acceptance Tests

- **sh_test**: Wasm binary is hermetic (`//examples/wasi:hello_test`, examples/wasi/BUILD.bazel)
- **cc_test**: Hello world builds and runs with the zig toolchain (`//examples/zig:hello_test`)
```

**Key principles**:
1. **Descriptive names**: the target name explains the behavior tested
2. **Reference the Testing Plan**: tests implement the strategy in it
3. **Strong assertions**: specify what is verified (not just "works")
4. **Labels and file paths**: include for traceability

#### 6.4: Validate Testing Approach

Before finalizing, check:
- [ ] Is the test the smallest kind that proves the change?
- [ ] Does it cover the full scope of the change?
- [ ] Does it verify actual outcomes (binary contents, exit codes), not just that the build ran?
- [ ] Are assertions deterministic?
- [ ] Is every downloaded archive pinned, so the test is reproducible?

**If the answer to any question is unsatisfactory, refine the Testing Plan.**

### Step 7: Link to Feature Docs

If feature/PRD docs exist, reference them:
```markdown
## Related Feature Documentation

- [Feature: Toolchains](../features/toolchains.md)
```

## Changeset Document Structure

The full template is [the changeset structure](/.agents/skills/pr-lifecycle/references/changeset.md);
its row 1 reads `/plan-ft-dev` when this command plans it.

## After Changeset is Created

### 1. Output Critical Info

Output this in chat (NOT in the document):

```
**CRITICAL FOR CONTEXT & SUMMARY**
Changeset created: docs/1-WIP/YYYY-MM-DD-changeset-name.md
Initial discovery: docs/1-WIP/YYYY-MM-DD-changeset-name-initial-discovery.md

Affected files:
- cc/extensions.bzl

Related feature docs:
- docs/features/toolchains.md

Workflow: <preset> — row 1 Plan ✅
```

### 2. Track During Implementation

The changeset is a **living document** during implementation:
- Tick the Green row's milestone TODOs as they are completed
- Tick its acceptance-test TODOs as they pass
- Add technical debt items discovered during implementation
- Document decisions and trade-offs made
- Update status from 🚧 to ✅ when complete

## Changeset Lifecycle

Created → in progress (each row's command closes its row) → `✅ Complete` → wrapped and deleted with
its companion — `pr-lifecycle/references/changeset.md` § *Changeset Lifecycle*.

## Best Practices

### Do
- List ALL affected files (even for minor changes)
- Describe State A and State B clearly
- Make milestones specific and measurable
- **Take extra time to plan testing** — it is critical
- Define acceptance tests with descriptive names
- Reference feature docs if they exist
- Use relative markdown links for cross-references
- Keep the changeset timing-agnostic (milestones, not dates)

### Don't
- Don't modify stable docs directly (use the changeset)
- Don't include process instructions in the changeset
- Don't skip the affected-files section
- Don't create a changeset without reading State A docs
- Don't forget to link to feature/PRD docs
- Don't guess at scope (read the code/docs first; persist that exploration in the discovery companion)
- **Don't define weak acceptance tests** — avoid vague assertions like "works correctly"
- **Don't plan tests that only check that the build ran** — verify the produced result

## Error Handling

The unclear-scope and conflicting-changeset cases halt the **Plan** row ⛔ — the block below goes
in the summary's **⛔ Needs you**, its recommendations as the options. A missing State A doc is a
warning, not a halt.

**If affected files are unclear**:
```
❌ Cannot create changeset: unclear which files are affected

Recommendation:
1. Review feature requirements
2. Search the codebase for relevant rules
3. Identify all files that need changes
4. Re-run `/plan-ft-dev` with the file list
```

**If State A documentation is missing**:
```
⚠️  Warning: No stable doc covers cc/extensions.bzl

Recommendation:
1. Check README.md and docs/architecture.md
2. If truly missing, document State A as "undocumented"
3. Plan to create the doc when wrapping
```

**If conflicting changesets exist**:
```
⚠️  Warning: Existing changesets may conflict

Found: docs/1-WIP/2025-01-05-related-change.md
Status: 🚧 In Progress
Affects: cc/extensions.bzl (same file)

Recommendation:
1. Review the existing changeset
2. Coordinate the changes or merge into one changeset
3. Or wait until the existing changeset is wrapped
```

## Related Rules and Commands

**Related Rules**:
- [the changeset structure](/.agents/skills/pr-lifecycle/references/changeset.md)
- [initial-discovery.md](/.agents/skills/pr-lifecycle/references/initial-discovery.md)
- [dev-doc.md](/.agents/skills/planning/references/dev-doc.md)
- [feature-doc.md](/.agents/skills/planning/references/feature-doc.md)

**Related Commands**:
- `/wrap-context-docs` - Apply the changeset to the stable docs when complete
