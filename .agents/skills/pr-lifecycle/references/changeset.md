---
description: Changeset document structure and requirements for tracking development changes
---

# Changeset Documentation

## Purpose

Changeset documents track **delta changes** (State A → State B) to the module and its docs. They
are **living documents** during implementation and get wrapped into stable docs when complete.

**Key Concept**:
- **Stable docs** (`docs/features/`, `docs/architecture.md`, `README.md`) = read-only reference
- **Changeset document** = write-during-development delta tracker

## Changeset vs Stable Docs

| Aspect | Stable docs | Changeset docs |
|--------|-------------|----------------|
| **Location** | `docs/features/<feature>.md`, `docs/architecture.md`, `README.md` | `docs/1-WIP/YYYY-MM-DD-name.md` |
| **State** | Read-only (State B only) | Writable (tracks A → B transition) |
| **Purpose** | Stable reference | Track changes during development |
| **Lifecycle** | Permanent, updated via wrapping | Temporary, deleted after wrapping |
| **Content** | Current state | Delta, milestones, acceptance tests |

## Document Structure

### Required Sections

#### 1. Header Metadata

```markdown
# Changeset: {Feature/Change Name}

**Date**: YYYY-MM-DD
**Status**: 🚧 In Progress | ✅ Complete
**Type**: Feature | Bug Fix | Refactor | Infra | Architecture Change
**Behaviour**: adds | changes | preserves
**Complexity**: 1–5 — <the signals that set it, in one line>
```

**Status progression**:
- `🚧 In Progress` - Active development
- `✅ Complete` - Ready for wrapping

**`Type` is the kind of change, and it decides the shape of the plan** — whether a PRD is warranted,
what the first commit contains, and which command implements it. Settle it **before** writing the
rest of the document; a bug fix planned as a feature gets acceptance tests instead of a
reproduction.

**The `(Type, Behaviour)` pair identifies the kind**, and every dispatch reads the pair:

| `Type` | `Behaviour` | The kind that dispatches | Preset |
|---|---|---|---|
| Feature | adds | Feature | feature |
| Bug Fix | changes | Bug fix | bugfix |
| Refactor | preserves | Refactor | infra |
| Infra | preserves | Infra / toolchain | infra |
| Architecture Change | adds · changes · preserves | route on `Behaviour`; the `Type` is a scope label, not a workflow. **adds / changes** → Feature. **preserves** → Infra | feature / infra |

**`Behaviour` is the field that actually governs:**

| `Behaviour` | `Type` | PRD | Proof, by default |
|---|---|---|---|
| **adds** | Feature | required | failing acceptance tests |
| **changes** | Bug Fix · Architecture Change | only when user-visible | a reproduction test for a **defect**; for an intentional contract change, tests asserting the **new** contract plus tests for the parts that survive — there is no defect to reproduce |
| **preserves** | Refactor · Infra · Architecture Change | none | a recorded baseline that must still hold |

A change whose two halves land in different rows is **two changesets** — the moment a
behaviour-preserving diff alters an output, its baseline stops being a guardrail and becomes
something that has to be edited, which leaves nothing proving the move was safe. Full taxonomy,
including the boundary cases: the `pr-stack` skill § *Node kinds*, which is the same model whether
or not the change is part of a stack.

**`Complexity` is required on every changeset — stacked or standalone, whichever command planned it.**
It is a planning output, written for whoever sizes the implementer: an orchestrator, a subagent
launcher such as `/yolo-pr-stack`, or the developer choosing a model and effort for `/green` or
`/pr-wrap` by hand all read this one line instead of re-deriving the size of the change from the
diff. Score it when the changeset is written and re-score it in the same commit as the red step if
the failing tests showed the node is bigger or smaller than planned. Take the **highest** score any
row reaches, not an average:

| Score | The node, as planned |
|---|---|
| **1** | One file or rule, ≤ 3 changed symbols, one test target |
| **2** | One area under `cc/`, a handful of changed symbols, tests inside the root module |
| **3** | The shared rules under `cc/` **and** one example workspace, or a new compiler archive kind |
| **4** | More than one toolchain or platform, **or** a change to the public rule or module-extension API, **or** a `bazel_dep` change, **or** a Bazel version or bzlmod migration |
| **5** | Several of the row-4 signals at once, or a design the changeset itself records as unsettled |

The line names the signals (`3 — cc/extensions.bzl plus examples/wasi, new archive kind`), never
just the number: a score nobody can audit is a guess. It sizes the *implementer*; it does not
change what the node must prove. A score of 5 is a warning that the boundary may be wrong — say so
in `## Decisions & Trade-offs`.

**The changeset itself is never optional, for any `Type`.** It is what carries the background, State
A, State B and the verification method to whoever picks the work up without this conversation's
context. Only the PRD varies.

#### 1.5. Workflow

**Required, for every `Type`.** One `- [wf <n>]` line per step: its status, the command that runs
it, the step and one line of evidence. Commands never route to a successor and never parse a
section: they grep the rows, run their own and close it, and the next row says what comes next.
The line format, the grep one-liners, the presets per `(Type, Behaviour)`, the step contract and the
halt rules live in [the `pr-lifecycle` skill](../SKILL.md).

```markdown
## Workflow

- [wf 1] ✅ YYYY-MM-DD `/plan-red` Plan — PRD, changeset, initial discovery · PRD + this file
- [wf 2] ⬜ `/plan-red` Red — acceptance and failing tests, committed ·
- [wf 3] ⬜ `/green` Green — implement until every red test passes ·
  - [ ] Milestone 1: `cc/extensions.bzl` accepts a `wasi` archive
  - [ ] Acceptance: `//examples/zig:hello_test` passes
- [wf 4] ⬜ `/pr-wrap` Wrap — validate, clean up, verification, docs ·
  - [ ] Verification executed — result recorded
  - [ ] `docs/features/toolchains.md` — update the wasi section
- …
```

**Guidelines**:
- **Every checkbox in a changeset is a TODO nested under the row that does it** (`  - [ ] …` /
  `  - [x] …`, two spaces, open or done only); no other section carries one. The planner writes the
  plan-derived TODOs — Scope deliverables, milestones (§9) and acceptance-test checkoffs (§11) under
  Green (or the kind's implementing row), the wrap obligations (§17) under Wrap **plus** the optional
  `/pr-wrap` steps this change needs (`/pr-wrap` § *Row TODOs*; `(optional) … — run if <condition>`
  leaves the call to `/pr-wrap`, which ticks a skip `— skipped: <reason>` and may add steps if scope
  grows) — and a command seeds its own *Row TODOs* under its row when the row starts. A re-run
  resumes at the row's first open TODO
- The planning command writes the rows from the preset and adjusts them to the change. A row that
  cannot apply is ➖ with the reason, never dropped silently
- Keep them under `## Workflow`, directly after the header metadata, for people reading the file
- The developer may edit the rows at any time; commands follow them as written

#### 2. Initial Discovery

**Required.** First content section after `## Workflow`. Points at the companion Explore / Discovery
file in the same WIP directory. Full template and capture rules: `references/initial-discovery.md`.

```markdown
## Initial Discovery

Full codebase exploration that grounded this plan: [initial-discovery.md](./YYYY-MM-DD-feature-name-initial-discovery.md).

State A below is distilled from that file. Do not duplicate grep traces or file dumps here.
```

**Purpose**:
- Make the planning exploration recoverable for later sessions without re-running the search
- Keep the changeset itself a delta document (State A / State B), not a tool-trace dump

**Guidelines**:
- The companion file is `docs/1-WIP/{changeset-slug}-initial-discovery.md`
- It must exist **before** this changeset is written
- Combined conclusions live at the top of that file; each Explore pass is a separate section at the tail
- `/wrap-context-docs` deletes the companion with this changeset — do not merge it into stable docs

#### 2.5. Prerequisites — Deferred TODOs, Code Issues and Open Deferred Answers

**Required when the planning-phase cross-check of the deferred-work records found anything
relevant; omitted entirely when it did not.** An empty heading is noise. Placed directly after
Initial Discovery, because it governs what happens *before* the rest of the changeset can be
executed.

Canonical rules, formats and verdict definitions: the
[`deferred-work` skill](../../deferred-work/SKILL.md).

```markdown
## Prerequisites

### Deferred TODOs

Paths are repo-relative.

| Item | Verdict | Disposition | Outcome |
|---|---|---|---|
| `docs/todo/2026-08-14-sysroot-fallback-deferred.md` | ⛔ Blocking | The fallback this changeset must remove is the one that item records. Fixed here — see Scope | *(filled by `/green`)* |
| `docs/todo/2026-07-02-archive-integrity.md` | ⚠ During | This change adds an archive on the same path. Must keep the `sha256` pin | *(filled by `/green`)* |
| `docs/todo/2026-06-30-bazel-version-bump.md` | ℹ Answered | The Bazel version shipped on 2026-08-01; the workaround this item asks about can go | *(filled by `/green`)* |

### Code Issues

| Issue | Verdict | Disposition | Outcome |
|---|---|---|---|
| `docs/code-issues/oversized-file-toolchain-repo.md` | ⛔ Blocking | 900 lines, and this changeset's implementation lands inside it | *(filled by `/green`)* |
| `docs/code-issues/missing-tests-sysroot-flags.md` | ⚠ During | `_sysroot_flags` is entered by no test. This changeset's acceptance tests cover it | *(filled by `/green`)* |
| `docs/code-issues/duplicate-flag-lists.md` | — Unrelated | Different rule. Recorded as considered; not fixed here | *(filled by `/green`)* |

*(Scanned `docs/code-issues/`.)*

### Open Deferred Answers

Earlier `#yolo` decisions in this change's path that the developer has not reviewed yet
(`deferred-work` skill, `references/deferred-answer-record.md`).

| Record | Verdict | Disposition | Outcome |
|---|---|---|---|
| `docs/deferred-answers/2026-10-20-sysroot-layout.md` | ⛔ Blocking | This change adds a second sysroot on top of the layout that record picked. Asked in this plan's interview: the developer confirmed it | *(filled by `/green`: confirmed → record deleted)* |
```

**Purpose**: make the debt this change runs into visible at planning time, when the answer can still
be *sequence the work differently* — rather than at `/green`, where the only options left are to work
around it, silently make it worse, or stop.

**The section has two halves and two authors.** `Verdict` and `Disposition` are **planning** output:
what the item is and what this changeset intends to do about it. `Outcome` is **`/green`** output
(step 3.5a): what it actually did, with the commit or `file:line` where the work landed.

That column is not bookkeeping. **This changeset is deleted at wrap**, so the Outcome column is the
only place the mapping from *this change* to *that record* is ever written — and it is what
`/pr-wrap` gates on and what `/wrap-context-docs` reads to decide which records to close, which to
update, and which to leave. An Outcome cell still blank at wrap is indistinguishable from work
nobody did, and wrap treats it that way.

Outcome vocabulary, one of four per row:

| Outcome | Means | What happens to the record |
|---|---|---|
| ✅ **Resolved** | the item is fully dealt with | **deleted** (`git rm`) in the fixing commit; git keeps the history |
| ◐ **Partly** | measurably better, not closed | record **stays open**, updated with the new numbers and a narrowed remainder |
| ➖ **Unchanged** | a ⚠ during / — unrelated verdict honoured; nothing to change | record untouched |
| ⛔ **Deferred** | intended here, not delivered | a new TODO file, with a named blocker and recorded consent |

**Guidelines**:
- **Reference a record by its path in backticks, never a Markdown link.** A code issue is *renamed*
  when the symbol it names moves, and a resolved record is deleted. A link rots silently through
  either; a backticked repo-relative path reads as the identifier it is.
- A ⛔ **Blocking** item also earns a line in `## Scope`. It is work, not a note.
- Record — **Unrelated** verdicts sparingly, only where a reader would otherwise assume the item was
  missed. Do not pad the table.
- Say which directories you scanned. An empty `docs/code-issues/` means nobody analyzed the code,
  not that it is clean.
- **`/green` fills every Outcome cell; `/pr-wrap` refuses to wrap while one is blank.** A ◐ Partly is
  a legitimate outcome and often the honest one — a partial fix whose record is deleted as ✅ Resolved is
  worse than no fix recorded at all, because the next planner's cross-check skips the item.
- In a **PR stack**, work that spans more than one node is not this section's business — it becomes
  its own node or a prerequisite PR. See the `pr-stack` and `deferred-work` skills.

#### 3. Affected Files and Docs

**CRITICAL**: List ALL rules, examples and docs the change touches.

```markdown
## Affected Files and Docs

**CRITICAL**: List ALL rules, examples and docs the change touches:

- **Rules**: `cc/extensions.bzl` — new `wasi` archive kind
  - `cc/private/toolchain_repo.bzl` — writes the wasm sysroot flags
- **Examples**: `examples/wasi/` — new example workspace
- **Docs**: [toolchains.md](../features/toolchains.md) — wasi section; `README.md` — API table
```

**Purpose**:
- Identifies which stable docs the wrap will update
- Used by `/wrap-context-docs` to know what to update

#### 4. Related Feature Documentation

**Optional but recommended**: Link to feature documents or PRDs that drive these technical changes.

```markdown
## Related Feature Documentation

References to feature docs (if applicable):
- [Feature Document](../features/toolchains.md)
- [PRD Document](./PRD-YYYY-MM-DD-*.md)
```

**Purpose**: Bidirectional linking between user requirements and technical implementation.

#### 5. Summary

```markdown
## Summary

Brief description of what is changing in the technical implementation.
```

**Guidelines**:
- 2-3 sentences
- High-level overview
- Focus on WHAT is changing, not WHY

#### 6. Background

```markdown
## Background

Why these technical changes are needed.
```

**Guidelines**:
- Explain motivation and context
- Reference architectural decisions
- Explain technical debt or limitations being addressed

#### 7. Scope

**CRITICAL**: High-level deliverables of the change — what it delivers, not where it stands.

```markdown
## Scope

- **Rules**: Code changes under `cc/`
- **Examples**: Example workspaces updated or added
- **Testing**: All acceptance tests passing
- **Docs**: Feature docs and `docs/architecture.md` updated at wrap
```

**Purpose**:
- Names the deliverables; their progress is the TODOs the planner nests under the row that
  delivers each (§1.5) — implementation under Green, documentation under Wrap — never a checkbox here

**Update Responsibility**: See `.agents/commands/update-context-docs.md`.

#### 8. Technical Changes

```markdown
## Technical Changes

### State A (Current)

Describe current implementation state:
- Current architecture
- Current APIs
- Current behaviors

### State B (Target)

Describe target implementation state:
- New architecture
- New APIs
- New behaviors

### Delta (What's Changing)

Specific changes per file or rule:

#### `cc/extensions.bzl`
- **API**: New archive kind
- **Implementation**: Core change

#### `examples/wasi/`
- **Integration**: How the example consumes it
```

**Purpose**:
- **State A**: Document current implementation (before changes)
- **State B**: Document target implementation (after changes)
- **Delta**: Per-file technical changes

**Guidelines**:
- State A and State B should be clear and specific
- Delta should map to the affected files
- Focus on technical details, not process

**Architecture doc updates — when the delta changes how the rules work inside.**
`docs/architecture.md` is a stable doc like any other, so it is never edited during development:
the changeset *indicates* the architecture is changing and *specifies* the update. When State B
alters it — a rule added, removed or split, a repository rule changing what it generates — add:

```markdown
### Architecture Update

- **Doc:** `docs/architecture.md` — the toolchain-repo section
- **Update:** the toolchain repo gains a sysroot target; no other section changes
```

The block names the doc and the section and states what changes — specific enough that
`/wrap-context-docs` can apply it without re-reading the rest of the changeset. The wrap writes the
doc in State B (as it now is), never as a delta. An architecture update also earns a Wrap-row TODO
(§17) so it cannot be forgotten between green and wrap. Omit the block when the delta changes
nothing the doc describes.

#### 9. Implementation Milestones

Written as TODOs nested under the Green row (or the kind's implementing row), not as a section:

```markdown
- [wf 3] ⬜ `/green` Green — implement until every red test passes ·
  - [ ] Milestone 1: Description
  - [ ] Milestone 2: Description
```

**Purpose**: Break implementation into measurable milestones.

**Guidelines**:
- Milestones should be specific and verifiable
- Each milestone represents substantial progress
- Ticked `[x]` as completed during implementation, by the row's command or `/update-context-docs`

#### 9.5. Verification — how this change is proven

**Required in every changeset, for every `Type`.** A code change with no way to tell whether it
worked is not an acceptable PR outcome, and "the reviewer reads the diff" is how a method is
*checked*, not a method. This section names the proof; `## Testing Plan` and `## Acceptance Tests`
below are its usual instantiation, not a substitute for declaring it.

```markdown
## Verification

**Method:** V<n><, and for V1 the shape: fail→pass or characterisation> — <one line naming the proof>
**Command:** `<the exact command a reviewer re-runs>`
**Before:** <the recorded state before the change. A **failing** test for V1-fail→pass; for
V1-characterisation a **green** result plus what would have broken it; baseline counts for V2;
the command's output for V3>
**After:** <what the same command must produce for this change to be correct — for a
characterisation test that is *still green*, which is the whole claim>

<For V1-characterisation, say what the test would have caught, since "green → green" is not
self-evidently a guardrail. For V2, the evidence that the baseline covers the code that changes. For
V3, the recorded before-output in full. For V4, the numbered steps, the evidence captured, and the
consent line.>
```

**A green before-state is valid, and for a behaviour-preserving change it is the normal one.** Do
not write a failing test into `**Before:**` to satisfy the placeholder — a false red-before claim is
worse than an honest `green (would fail if <X> changed)`, because a reviewer who re-runs it finds
the section already untrue.

**The ladder — pick the highest rung this change can actually reach:**

| Rung | Method | Fits |
|---|---|---|
| **V1** | **An executable test, in one of the two shapes below** — an acceptance test (adds), a reproduction test (changes), a characterisation test written *before* the change (preserves) | the default for every `Type` |
| **V2** | **A recorded baseline that must still hold** — the existing test targets or example workspaces, named and counted before the change and re-run after, **where they demonstrably cover the code that changes** | Refactor |
| **V3** | **A deterministic command whose before- and after-output are recorded here** — `bazel build //...`, a `bazel query`, a generated-file diff, a lockfile diff | Infra · toolchain |
| **V4** | **A scripted manual procedure with recorded evidence** — numbered steps anyone can repeat, plus what was observed (log line, output file, screenshot) | behaviour no test in this repo can reach |
| **V5** | nothing | **never acceptable** |

**V1 has two shapes, and only one of them fails first:**

| Shape | The transition | Fits |
|---|---|---|
| **V1-fail→pass** | red before the change, green after | an acceptance test for new behaviour · a reproduction test for a defect · a new-contract test |
| **V1-characterisation** | green before, green after — its value is that it **would have failed** had the change altered behaviour | a test written before a refactor or an infra change |

**Say which shape it is, and never claim a transition the test cannot make.** A characterisation
test never fails, so describing it as "fails before, passes after" makes the section uncheckable.

**Guidelines**:
- **Tests are the default, not the fallback.** Where a lower rung is chosen, name **what blocks the
  higher one**. "This code had no tests" is not a blocker — it is the reason to write one.
- **V2 is a claim about coverage, so prove the claim.** A baseline guards the change only if it
  executes the code that changes; name the targets and what they cover. A green baseline over an
  untested rule is a coincidence, not a guardrail — so a V2 change that finds a gap writes the
  missing test (V1) for that gap **first**, before the change
- **V4 needs the developer's recorded consent** — `**Approved:** <who>, <date>` in the section.
  Choosing an unautomated guardrail is a judgment call about what the repo is willing to carry, and
  that is the developer's to make. Present what blocks V1–V3 and ask.
- **One method per behaviour, not one per changeset.** A change that adds a toolchain and upgrades
  Bazel records V1 for the toolchain and V3 for the upgrade; a single line covering both proves
  neither.
- **It must be executed, not only declared.** The Wrap row carries the TODO
  `Verification executed — result recorded`, and `/pr-wrap` reads the recorded result before the PR
  leaves draft. A `## Verification` nobody ran is V5 with extra words.
- Never delete the section because the tests below already say it. The tests say *what runs*; this
  says *what would have caught the change being wrong*, which is the question a reviewer of a
  behaviour-preserving diff has no other way to answer.

#### 10. Testing Plan

```markdown
## Testing Plan

### Testing Strategy

**The PR's tests** (`AGENTS.md` § Toolchain): the `bazel test` targets and example workspaces
(`tests/run_examples.sh <example>`) the change touches; for shared code (`cc/`, `arduino/`), also
the one or two examples that exercise the changed path — name them here. The full suite runs in CI.

**Test level:**
- **Example workspace** when: the change alters what a real compiler archive builds or links
- **Root-module test** (`bazel test` on a target) when: the change alters a rule's behaviour in isolation
- **Analysis test** when: the change alters generated files or providers only

**Primary test approach:**
[Describe the most appropriate test level for this changeset and why]

### Testing Options Analysis

#### Option 1: [Primary Testing Approach]
**Test level**: Example workspace | Root-module test | Analysis test
**Description**: [Detailed description of the approach]

**Scope**: What this test covers
- Success and error scenarios
- Edge cases (missing archive, wrong platform, a host compiler on `PATH`)

**Assertions**:
- **Strong assertion 1**: Specific, deterministic (e.g., "the linked binary is a wasm module")
- **Strong assertion 2**: Content verification (e.g., "the generated `BUILD` lists the sysroot target")

**Implementation location**: `examples/zig/BUILD.bazel` (`//examples/zig:hello_test`)

#### Option 2: [Alternative/Complementary Approach]
**Description**: [Alternative strategy]

**Trade-offs**:
- **Pros**: [Benefits]
- **Cons**: [Limitations compared to Option 1]

### Testing Principles Applied

- **Appropriate level**: the lowest level that proves the claim without unnecessary cost
- **Strong assertions**: verify actual outputs (the file produced, the flag passed), not only exit codes
- **Deterministic**: hermetic builds only; a test never depends on the host compiler, host headers or host libc
- **Complete scope**: verify the entire scope of the change, not just partial results
- **Anti-patterns**: asserting only "build succeeded" · over-mocking · testing less than the full scope
```

**Purpose**: Plan the testing approach before implementation.

**Guidelines**:
- **Analyze thoroughly**: identify testing options and challenges
- **Strong assertions**: verify actual outcomes and contents
- **Deterministic**: tests must be reliable and repeatable
- **Created during planning**: completed before implementation begins

#### 11. Acceptance Tests

```markdown
## Acceptance Tests

- **Example**: `//examples/wasi:hello_test` builds and runs a wasm binary with no host fallback
- **Root-module test**: `//cc/tests:sysroot_flags_test` asserts the generated flags
```

**Purpose**: Define the specific tests that verify State B is achieved.

**Guidelines**:
- **Choose the test level** with the Testing Plan analysis
- **Descriptive test names** that explain what behavior/scenario is being tested
- **Include target labels** for traceability
- **Each test is also a TODO under the Green row** (or the kind's implementing row), ticked when it
  passes

**Relationship to Testing Plan**:
- Testing Plan (§10): the appropriate test level and HOW to test
- Acceptance Tests (§11): WHAT specific tests to implement at that level

#### 12. Technical Debt & Production Readiness

```markdown
## Technical Debt & Production Readiness

Track gaps and technical debt introduced:
- A flag list duplicated in X
- Error handling incomplete in Y
- Documentation update needed for Z
```

**Purpose**: Track gaps discovered during implementation.

**Guidelines**:
- Add items as discovered during development; each one to address is also a TODO under the row
  that addresses it, ticked when done
- **A TODO still open when the PR is wrapped is a deferral**, and a deferral of planned scope
  needs a `docs/todo/` file with a named blocker, refuted alternatives and the developer's
  recorded consent. Link the file from the TODO. Leaving it open with no record is a
  silent scope cut — see the [`deferred-work` skill](../../deferred-work/SKILL.md)

#### 13. Decisions & Trade-offs

```markdown
## Decisions & Trade-offs

Document technical decisions made during implementation:
- **Decision 1**: Why and what trade-offs
- **Decision 2**: Alternatives considered
```

**Purpose**: Document architectural decisions and rationale.

**Guidelines**:
- Explain key technical decisions
- Document trade-offs and alternatives
- Provide context for future maintainers
- **Record a workflow the developer chose over the one this change's `Type` implies** — a feature
  planned without a PRD, a verification rung below the one available. Name what was traded and
  that it was their call. This is what turns a missing artifact into a **choice**: without the
  line, `/validate-changes` reports it as a defect and the next reader re-opens a settled question

#### 13.5. Deferred Answers — the questions this change decided under `#yolo`

**Required when a run on this change wrote a deferred-answer record. Omitted entirely otherwise.**
Each command that writes a record (`behaviour-modifiers` skill, `references/yolo.md`) adds its row
here in the same commit as the record. A supervisor's review updates the row when the asker pastes
it in.

```markdown
## Deferred Answers

| Record | Kind | Question | Asker's pick | Supervisor | Decision | Built on it |
|---|---|---|---|---|---|---|
| `docs/deferred-answers/2026-10-23-sysroot-layout.md` | Technical | Where does the wasm sysroot live? | b) in the toolchain repo | Refined → c) separate repo rule | c) | `cc/private/toolchain_repo.bzl`, commit `abc1234` |
| `docs/deferred-answers/2026-10-23-missing-archive.md` | Product | What does a missing archive print? | a) the attribute name | — | a) | `cc/extensions.bzl`, acceptance test `//cc/tests:missing_archive_test` |
```

**Purpose**: the record files outlive the changeset, which wrap deletes. This section is what ties
them to *this* change while it is in flight, and it is what the wrap carries into the history
entries (§17, `/wrap-context-docs` step 7c). It is also the source of the PR body's
`## Deferred answers` section.

**Guidelines**:
- One row per record, and never the record's content. The question is a few words, and the record
  holds the options and the reasoning
- Paths in backticks, never links. A record is deleted when the developer reviews it
- Not a substitute for **Decisions & Trade-offs**. A choice made with the developer, or one no one
  would have asked about, goes there. A row here is a question the developer *would* have been asked

#### 14. Refactoring Needed

```markdown
## Refactoring Needed

Track code quality issues and refactoring opportunities discovered during development:

### From the Red step
- Issue: Description

### From /validate-changes
- Issue: Description

### Completed refactorings
- Refactoring: Description — done
```

**Purpose**: Central tracking of refactoring needs discovered during development.

**Guidelines**:
- Add issues as discovered, organized by source for traceability
- Each issue a refactor will address is also a TODO under the row that does it (usually Wrap);
  the bullet here keeps its detail

#### 15. Validation Results

```markdown
## Validation Results

### Change Validation (/validate-changes)

**Last Run**: YYYY-MM-DD
**Status**: ✅ Passed | ⚠️ Warnings | ❌ Issues Found

**Summary**:
- Files changed: X
- Test impact: Y targets affected
- Risk assessment: Low/Medium/High

**Critical Issues**:
- Issue 1: Description

**Recommendations**:
- Recommendation 1
```

**Purpose**: Document findings from validation to track quality and readiness.

**Guidelines**:
- Update after each validation run
- Keep latest results at top
- Preserve historical results for audit trail
- Link to refactoring items when applicable
- Updated by: `/validate-changes`

#### 16. References

```markdown
## References

- Related changesets: [link]
- Design documents: [link]
- Feature requirements: [link]
```

**Purpose**: Link to related documentation.

#### 17. Wrap TODOs (formerly the Final Checklist)

**Required for the verification item (§9.5); otherwise include whenever there are tasks that must
run at wrap time.**

Concrete, self-contained tasks that `/wrap-context-docs` must execute before the changeset is
archived, written as TODOs nested under the Wrap row — no `## Final Checklist` section. Items can
be anything — documentation updates, changelog entries, file edits. Tick each `[x]` only after it
has been completed and verified.

```markdown
- [wf 4] ⬜ `/pr-wrap` Wrap — validate, clean up, verification, docs ·
  - [ ] Verification executed — result recorded
  - [ ] {Concrete task — specific enough to execute without re-reading the changeset}
```

**Examples of typical items:**

```markdown
- [wf 4] ⬜ `/pr-wrap` Wrap — validate, clean up, verification, docs ·
  - [ ] Verification executed — result recorded
  - [ ] `docs/features/toolchains.md` — update the wasi section
  - [ ] `docs/changesets/YYYY-MM-DD-short-description.md` — write the history entry
  - [ ] `docs/architecture.md` — apply the `### Architecture Update`
  - [ ] `README.md` — API table: new archive kind
```

**When to add them:**
- **Always, for the one item every changeset owes**: `Verification executed — result recorded` (see
  §9.5). It is the item most easily lost between implementation and wrap, and the one that decides
  whether the PR proved anything
- Whenever there are tasks that can be forgotten between implementation and wrap
- The optional `/pr-wrap` steps this change needs (`/pr-wrap` § *Row TODOs*); `/pr-wrap` seeds its
  always-run steps itself and may add optional ones if the scope grows during the run. A step
  marked `(optional) … — run if <condition>` is decided by `/pr-wrap` at run time
- A changeset with a `## Deferred Answers` section (§13.5) always carries
  `Deferred answers carried into the history entries`, which is `/wrap-context-docs` step 7c
- A `Type: Refactor` changeset always carries the dev-doc statements the move made false: a
  behaviour-preserving change wraps to a history entry plus only those statements, and that list
  is derived at plan time
- Any changeset can use them for any wrap-time obligation

**Guidelines**:
- Each item must be checkable without reading any other part of the changeset
- Be specific: name the exact file, field, or system to update
- Ticked `[x]` by `/wrap-context-docs` as each item is completed

## Changeset Lifecycle

**Nothing links to a changeset.** No stable document — a feature doc, a changelog entry,
`README.md`, `AGENTS.md`, `docs/architecture.md` — references a changeset or its initial-discovery
companion in `1-WIP/`, by link or by path (`AGENTS.md` § Docs layout). Both are deleted at wrap;
where a stable doc must name in-flight work, it names the PR number.

### 1. Created (planning)

**State**: New changeset document created
**Status**: `🚧 In Progress`
**Rows**: all ⬜ but the planning rows; every TODO `[ ]`

**Actions**:
- Companion `YYYY-MM-DD-feature-name-initial-discovery.md` already written
- `docs/todo/` and `docs/code-issues/` cross-checked, with a verdict per relevant item in
  `## Prerequisites`
- Document created with full template, including `## Initial Discovery` linking to that companion
- Affected files and docs listed
- State A, State B, Delta defined
- Implementation milestones and acceptance tests planned as TODOs under the Green row, wrap
  obligations under the Wrap row

### 2. In Progress

**State**: Active development
**Status**: `🚧 In Progress`
**Rows**: ⬜ → ⏳ → ✅; each row's TODOs go `[ ]` → `[x]` (open or done, nothing between)

**Actions**:
- Milestone and acceptance-test TODOs ticked as completed / as they pass
- Each command seeds its *Row TODOs* under its row when the row starts and ticks them
- Technical debt items added as discovered
- Decisions documented as made
- Under `#yolo`, each deferred-answer record listed in `## Deferred Answers` in the same commit
  that writes it (§13.5)
- **Refactoring issues tracked** as discovered
- **Validation results** added after each validation run

**Updated by**:
- `/green` - Fills each `## Prerequisites` row's **Outcome** cell (step 3.5a) and reconciles the
  deferred-work records to match (3.5b)
- `/update-context-docs` - Ticks the rows' TODOs the implementation completed
- Every step command - Marks its own `[wf <n>]` row ⏳ on start and ✅ / ⛔ / ➖ with evidence on
  finish ([the `pr-lifecycle` skill](../SKILL.md) § *Step contract*)
- The Red step (`/plan-red`) - Creates acceptance tests, ticks its rows' TODOs, adds refactoring issues

### 3. Complete

**State**: All work finished
**Status**: `✅ Complete`
**Rows**: every row before Wrap ✅ or ➖, with no open TODO

**Prerequisites**:
- Every TODO under the rows before Wrap ticked `[x]` — milestones, Scope deliverables, acceptance tests passing
- Technical debt addressed or documented
- Every `## Prerequisites` row's **Outcome** cell filled (✅ resolved / ◐ partly / ➖ unchanged /
  ⛔ deferred), each record matching its Outcome — resolved records deleted, partly-addressed
  updated and left open with its remainder narrowed — and anything deferred carrying a TODO file
  with a named blocker and recorded consent
- **All validation results** show passing status
- **All refactoring issues** addressed or documented

**Actions**:
- Status changed to `✅ Complete`
- Ready for wrapping

### 4. Wrapped (`/wrap-context-docs`)

**State**: Applied to stable docs, deleted
**Status**: Deleted

**Actions**:
- Changeset applied to `docs/features/`, `docs/architecture.md` and `README.md`
- State B content merged into stable docs
- Delta, milestones, Scope sections removed from final docs
- **Refactoring Needed** section removed (issues should be resolved)
- **Validation Results** section removed (not preserved)
- Changeset **deleted**: `YYYY-MM-DD-changeset-name.md` (not archived)
- Companion **deleted**: `YYYY-MM-DD-changeset-name-initial-discovery.md` (not archived, not merged
  into stable docs)
- Release note-style file written to `docs/changesets/YYYY-MM-DD-short-description.md`
- **An existing history file is never rewritten.**
- **Nothing links to that file.** A history entry is terminal: no stable document — `AGENTS.md`,
  `README.md`, a feature doc — may reference an individual entry under `docs/changesets/` or
  `docs/changelog/`, in any form (a `See [changesets/…](…)` trailer, an `**Implementation**: see …`
  line, a parenthetical, a "Change History" list, or a **bare path in backticks** — the test is
  what it points at, not how it is spelled). An entry records one dated delta, so a document
  stating current behaviour that links to one goes stale as soon as a later entry supersedes it. If
  the fact still matters, write the **fact** into the stable doc in State B. A single pointer at
  the `docs/changesets/` **directory** is the permitted exception; links out of an entry — to PRs,
  stable docs, other entries — are free

## Best Practices

### Do's ✅

- **Write the initial-discovery companion first** (`{slug}-initial-discovery.md`) and open the changeset with `## Initial Discovery`
- **List ALL affected files and docs** (even minor changes)
- **Describe State A and State B clearly** with technical specifics
- **Make milestones specific and measurable** (verifiable deliverables)
- **Define acceptance tests** with target labels
- **Tick each row's TODOs** as work progresses
- **Document decisions and trade-offs** as they're made
- **Keep changeset timing-agnostic** (milestones, not dates)
- **Use relative markdown links** for cross-references

### Don'ts ❌

- **Don't modify stable docs directly** (use the changeset workflow)
- **Don't include process instructions** in changeset (focus on technical outcomes)
- **Don't skip "Affected Files and Docs"** (required)
- **Don't create a changeset without reading State A** (know the current state)
- **Don't forget to link to feature/PRD docs** (maintain traceability)
- **Don't guess at scope** (read code/docs first; persist that exploration in the discovery companion)
- **Don't skip Scope section** (required for tracking)
- **Don't skip Initial Discovery** (required; the companion file must exist)
- **Don't leave `Type` / `Behaviour` at a guess** (they decide whether a PRD is warranted and what
  the first commit contains — settle them before writing the body)
- **Don't skip `## Verification`** (required for every `Type`; a change with no stated proof is not
  planned, and a reviewer reading the diff is not a method)
- **Don't declare a verification method and never run it** (§9.5 is executed and its result recorded
  — that is the Wrap-row TODO every changeset owes)
- **Don't merge discovery dumps into stable docs** (wrap deletes the companion)

## Validation Checklist

**Before wrapping** (`/wrap-context-docs`):
- [ ] `{slug}-initial-discovery.md` exists next to the changeset (wrap deletes it; do not merge into stable docs)
- [ ] Every row before Wrap ✅ or ➖, with no open TODO under it — milestones, Scope deliverables,
      acceptance tests passing — or each open one carrying its deferred-work record
- [ ] **`## Verification` executed and its result recorded** — the `Command` re-run, the `After`
      state observed and written down (for V4, the evidence attached and the consent line present)
- [ ] Technical debt addressed or documented
- [ ] Status changed to `✅ Complete`
- [ ] All affected files and docs listed
- [ ] State B clearly defined
- [ ] **Validation results show passing status** (`/validate-changes`: ✅ Passed)
- [ ] **All refactoring issues** resolved or documented as acceptable technical debt

## Related

**Related References**:
- `references/prd.md` - PRD documents that link to changesets
- `references/initial-discovery.md` - Explore / Discovery companion file next to the changeset

**Related Commands**:
- `.agents/commands/update-context-docs.md` - Update changeset during development
- `.agents/commands/wrap-context-docs.md` - Apply changeset to stable docs when complete

**Related Skills**:
- `planning` - Create and maintain planning docs
- `deferred-work` - Deferred TODOs, code issues, deferred answers

**Workflow Integration**: the order of steps is this changeset's own `[wf <n>]` rows (§1.5),
not a fixed chain. [the `pr-lifecycle` skill](../SKILL.md) § *Presets* holds the starting table for
each kind of change.
