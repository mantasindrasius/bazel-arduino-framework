---
description: Plan feature and write failing tests - PRD, changeset, acceptance tests, and red phase
---
## Plan Red - From Requirements to Failing Tests

Combines planning and test-first development into a single flow: gather requirements, create documentation, and write failing Bazel tests.

**Prerequisites**:
- User has described the feature or change they want to implement
- Context about affected code (if modifying existing features)

## Workflow row

Follows the `pr-lifecycle` skill (`.agents/skills/pr-lifecycle/SKILL.md`). It is the
planner: it writes `## Workflow` from the preset Step 0 picks, then owns **Plan** (Steps 0–7,
Result: PRD + changeset paths) and **Red** (Steps 8–9, Result: `<n> failing @ <sha>`). Halts,
beyond the skill's: a broken build or baseline (Step 7), a test that cannot be written cleanly
against the current shape (Step 8), nothing red after Steps 8–9.

Writing the rows, it nests the plan-derived TODOs under the row that does them: milestones, Scope
deliverables and acceptance-test checkoffs under Green; under Wrap the wrap obligations (always
`Verification executed — result recorded`) plus the optional `/pr-wrap` steps this change needs
(`/pr-wrap` § *Workflow row*, *Row TODOs*), which `/pr-wrap` may extend if scope grows.

**Row TODOs** — seeded under each row when it starts; a re-run resumes at the first open one:

- Plan: `Record initial discovery` · `Cross-check docs/todo/ and docs/code-issues/` ·
  `Create/update PRD documentation` · `Create changeset` · `Build and baseline healthy (Step 7)`
- Red: `Failing tests written and failing for the right reason` · `Tests committed with the changeset`

## Execution Flow

### Step 0: Classify the change — the kind decides the preset

Ask one question about the diff this change will produce: **what does it do to observable
behaviour?** The answer is the changeset's `**Behaviour**` field and it decides the shape of the
plan (`pr-lifecycle/references/changeset.md` §1; full taxonomy in the `pr-stack` skill § *Node
kinds*, which applies to standalone changes too).

| Behaviour | `Type` | Preset | This command |
|---|---|---|---|
| **adds** | Feature | feature | **yes — this is the path**: Steps 1–9 |
| **changes** | Bug Fix | bugfix | **yes, with two adjustments**: PRD only when the change is user-visible; Step 8's failing test **reproduces the defect** — red for the defect, not for a missing feature |
| **changes** | contract change (deprecation, removal, renamed attribute) | feature | **yes** — nothing is wrong today, so there is no defect to reproduce. Step 8 writes tests for the **new** contract |
| **preserves** | Infra · toolchain pin · configuration · CI | infra | no — `/plan-ft-dev` for the changeset (no PRD), with `## Verification` at **V3**: the deterministic command and its recorded before-output. There is no red phase: nothing observable changes, so the recorded command *is* the guardrail |

**This table is a recommendation, and the developer overrules it.** If they want a
behaviour-preserving change planned here anyway, say in one line what the routing would have given
them, then **do what they decide** and record it in `## Decisions & Trade-offs`. A reaffirmed
request is a decision, not a disagreement to re-litigate. When the change fits no row, resolve it
with the behaviour question; if it still does not resolve, propose a workflow and ask. What is not
a preference is `## Verification` — the workflow decides *how* the change is proven, never
*whether*.

If the change has **two** families in it — a refactor that also fixes a bug — that is two
changesets and two commits.

**Then state how the change will be proven.** Every changeset carries a `## Verification` section
(`pr-lifecycle/references/changeset.md` §9.5) naming the highest rung it can reach — V1 an
executable test that fails before and passes after, V2 a recorded baseline that must still hold,
V3 a deterministic command with its before-output recorded, V4 a scripted manual procedure with the
developer's recorded consent. For the feature path that is the failing tests of Step 8, and the
section is a one-liner pointing at them. A code change with no stated proof is not an acceptable
PR outcome.

### Planning Phase (Steps 1–6)

Follow the planning phase from `.agents/skills/planning/references/planning-phase.md` — interview →
code analysis → **deferred-work cross-check** → PRD → changeset → handoff summary.

**Step 2b is not optional.** After the code analysis, load the `deferred-work` skill
(`.agents/skills/deferred-work/SKILL.md`) and scan the records for items sitting in this change's
path:

- `docs/todo/` — work earlier changesets deferred;
- `docs/code-issues/` — analyzer findings;
- `docs/deferred-answers/` — `#yolo` decisions not yet reviewed. Each one in the path goes in
  `## Prerequisites` → `### Open Deferred Answers`, and one this change would build further on is
  asked in the interview (`planning-cross-check.md`, scan 4).

Classify each — ⛔ blocking / ⚠ during / ℹ answered / — unrelated — and put everything blocking or
constraining in the changeset's `## Prerequisites`. A **blocking** item also earns a TODO under the
row that clears it, because it is work rather than a note. Discovering it during `/green` is late.

Right-size each fix: small and inside this change's own files → do it here. Small but in shared
code (`cc/`) → a prerequisite PR that lands first. Large → name it in `## Prerequisites` and halt
the Plan row ⛔ for the developer's decision. Never absorb a large restructure into this
changeset's implementation.

Tick the Plan row's first TODOs (`Record initial discovery`, `Cross-check docs/todo/ and
docs/code-issues/`, `Create/update PRD documentation`, and `Create changeset`).

The changeset is started per the `pr-lifecycle` skill § *Start a changeset*
(`.agents/skills/pr-lifecycle/SKILL.md`), with the preset Step 0 picked and **Plan** ⏳. Record a
developer override of the routing (above) as the preset choice, not only in `## Decisions & Trade-offs`.

### Step 7: Verify Build and Baseline — MANDATORY

Before writing any tests, verify the environment is healthy. Commands: `AGENTS.md` § Toolchain.

**7a. Build:** `bazel build //...`

**7b. Baseline:** run the PR's tests that exist today — the `bazel test` targets of the files this
plan will change, and `tests/run_examples.sh <example>` for the example workspaces it touches.

**If the build fails — STOP. Write no tests.** Halt **Plan** ⛔ with the failing command in
**Result**; the summary's **⛔ Needs you** block carries:

```
⛔ BUILD FAILURE — no tests written.

Command: bazel build //...
Error: <paste error summary>

Run this command to investigate:
  bazel build //...

Options: a) fix the build, then re-invoke /plan-red  b) re-invoke with the failure declared
pre-existing and out of scope (recorded in Result)
```

Record any pre-existing test failures — these are not caused by this changeset and must be listed
separately so they are not confused with new failures during `/green`.

With the build and baseline healthy, close **Plan** ✅ (PRD + changeset paths) and mark **Red** ⏳.

### Step 8: Create Failing Bazel Tests

"Red" here means a failing Bazel test target committed before the implementation. Pick the
smallest kind that proves the behaviour:

- a `cc_test` that builds and runs with the toolchain;
- an `sh_test` (from `rules_shell`) that checks a produced binary — `file`, `readelf`, `nm`,
  `strings`, for example to prove no host path or host libc leaked in;
- an example workspace under `examples/<name>/`, run by `tests/run_examples.sh <name>`.

**If a test cannot be written cleanly against the current structure, stop writing tests.** A test
that needs a hack to reach the code is not a test-writing problem — it is a finding about the
structure, and it is cheapest to act on now. Halt the **Red** row ⛔ with the difficulty in the
summary and the options *a) plan a preparatory change first* · *b) write the test against the
current shape* · *c) re-plan*. The developer's answer on re-invocation is recorded in **Result**
before any test is written.

For each acceptance test defined in the changeset:
1. Write the test so it captures the desired behavior
2. **CRITICAL**: Fully implement the test — not a placeholder
3. The test must fail due to missing functionality
4. Verify it fails for the right reason (the missing rule, attribute or toolchain — not a typo in the `BUILD` file)

Run it: `bazel test <label>` or `tests/run_examples.sh <example>`.

Record for the summary's **Decided without review** — this replaces any acceptance-test review, so
it is never skipped:
- List of all test target labels created
- File paths with line numbers
- What each test validates
- Confirmation all tests are FAILING

### Step 9: Cover Edge Cases

Add failing tests for the edge cases and error scenarios the changeset names — for example a
missing archive hash, an unsupported host platform, a wrong attribute. Fully implement each (not
skeletons). Verify each fails for the right reason (missing implementation, not a bug in the test).

### Step 10: Commit, close the row, summarise

If nothing is red, halt **Red** ⛔ — a red phase with no failing test has proven nothing. Otherwise
commit the tests with the changeset and close **Red** ✅. The summary's **Done** and **Decided
without review** blocks carry:
- PRD location
- Changeset location
- Initial discovery location (`docs/1-WIP/{slug}-initial-discovery.md`)
- **Prerequisites** — every `docs/todo/` and `docs/code-issues/` item with its verdict. State
  plainly if the scan found nothing relevant
- All test labels + file paths
- Confirmation all tests are failing correctly

## Out-of-Scope Ideas

During planning and code analysis, ideas that are relevant but outside this changeset's scope go
into **a new file** in `docs/todo/` — `YYYY-MM-DD-<slug>.md`, `**Category:** Future enhancement`,
`**Source:**` this changeset. Never add a second item to an existing file. Updating an item's own
file is a different thing, and is required.

`docs/todo/` is read as well as written — Step 2b scans it for items this change runs into. Write
entries that state **why** the work was deferred, not only what is left.

**A future enhancement is not the same as deferred scope.** Something the changeset never planned
needs no consent. Cutting something it *did* plan needs a named blocker, refuted alternatives and
the developer's word — asked for by halting the row ⛔, and recorded from their answer on
re-invocation (the `pr-lifecycle` skill § *Halts*; the `deferred-work` skill).

## Rules

- **Classify the change before planning it (Step 0)**; two families in one change is two changesets
- **Every changeset states its `Type` and `Behaviour`, and carries `## Verification`** — the method,
  the command a reviewer re-runs, the before-state and the expected after-state. V4 (a manual
  procedure) needs the developer's recorded consent; a change with no stated proof is not planned
- **A bug fix's red test reproduces the defect**, not a missing symbol. A PRD is written only when
  the change is user-visible
- **Step 2b before the changeset**, recording every relevant item in `## Prerequisites` with a
  verdict, including the ones you decide not to fix
- **Build must pass before writing any tests**
- Each step is discrete and actionable
- Take extra time on testing strategy — don't rush
- Tests must be fully implemented, not placeholders
- No fallbacks to the host toolchain in tests or rules (`AGENTS.md` § Judgment Boundaries)
- Never put "red phase" or "green phase" in code comments or test names
- Quality first — never compromise code quality

**References**: `.agents/skills/pr-lifecycle/references/initial-discovery.md`,
`.agents/skills/pr-lifecycle/references/changeset.md` §2.5
