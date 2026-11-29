# Planning Phase — Shared Reference

Canonical steps for interviewing the user, analyzing the codebase, and producing PRD + changeset documents. Referenced by planning skills and commands — follow these steps exactly.

Questions belong **before** the plan is written: the Step 1 interview. Once the PRD and changeset
exist nothing waits for a review — what a review would have shown goes into the turn's summary
under **Decided without review**, and what genuinely needs the developer halts the planning row ⛔
(the `pr-lifecycle` skill § *Halts*).

## Step 1: Interview the User

**MANDATORY** — Ask the user these questions before proceeding. Do NOT skip or assume answers.

1. **What** — What is the feature or change? New feature or modification to existing?
2. **Why** — What problem does this solve? What is the motivation?
3. **Where** — Which files, rules or example workspaces are affected?
4. **Constraints** — Any specific requirements, compiler targets, hermeticity or compatibility needs?
5. **API** — What does the consumer's `MODULE.bazel` or `BUILD` file look like after the change?
6. **Scope** — What is explicitly out of scope?

Adapt follow-up questions based on answers. Keep interviewing until requirements are clear enough to write the PRD.

## Step 2: Analyze Existing Code

**MANDATORY** — Read the codebase before writing any documents. The exploration is the
changeset's discovery companion (the `pr-lifecycle` skill § *Start a changeset*, steps 2–3), so pick
the changeset slug now and write the companion before the PRD as well as the changeset.

**How to explore**: use an Explore agent, or run Grep / Glob / Read yourself, with the dump
contract from `initial-discovery.md`.

Record **every** pass: inspected files and code excerpts, grep/glob patterns, and the sequence of
the exploration. Combined conclusions go at the **top** of the discovery file; each pass is a
separate `## Exploration N` section at the **tail**. Further explorations during later steps
append a new pass and rewrite Combined Conclusions — they do not replace earlier passes.

1. Read `AGENTS.md` and `README.md`
2. Read the stable docs the change touches: `docs/architecture.md`, `docs/features/*.md`
3. Read the relevant source: `cc/` rules, `cc/private/` repository rules, the `examples/` workspaces
4. Check `docs/1-WIP/` for conflicting active changesets

If the change alters how the rules work inside, the changeset specifies the update to
`docs/architecture.md` in `## Technical Changes` (`pr-lifecycle/references/changeset.md` §8).
Planning only names the update — the doc itself is never edited here; `/wrap-context-docs`
applies it at wrap time.

Document findings as **State A** (current state) — this becomes the baseline for the changeset.
State A in the changeset is distilled from the discovery file; do not dump grep traces into the
changeset.

## Step 2b: Cross-check the deferred-work records — MANDATORY

Three records inside `deferred-work/` hold work this repo knowingly did not do, or decisions
nobody has reviewed, and some of it will be sitting directly in the path of what you are about to
plan:

| Record | Path |
|---|---|
| Changeset TODOs | `docs/todo/` |
| Code issues | `docs/code-issues/` |
| Deferred answers — `#yolo` decisions awaiting review | `docs/deferred-answers/` (Product and Technical) |

**Follow [`deferred-work/references/planning-cross-check.md`](../../deferred-work/references/planning-cross-check.md)**
— it owns this step: the scan commands, the verdict table (⛔ blocking / ⚠ during / ℹ answered /
— unrelated) and how to right-size each fix.

Scan **after** Step 2's code analysis, when you know which files the change touches, and
**before** the changeset is written. Discovering one of these during `/green` is late: by then the
only choices are to work around it, silently make it worse, or stop.

If **a clean failing test cannot be written against the current shape** at the red step, that is a
finding too — return to this step rather than testing through layers of workarounds.

Carry this into the changeset:

- **Every relevant item gets a verdict in `## Prerequisites`** (`pr-lifecycle/references/changeset.md` §2.5) — including
  the ones you decide not to fix, so a reviewer sees the item was weighed rather than missed. A ⛔
  blocking item also earns a TODO under the row that clears it, because it is work rather than a note.

The bar for *writing* to either record — a changeset's goal is its full planned scope, and deferring
any of it needs a named blocker, refuted alternatives and the developer's recorded consent (their
answer to a ⛔ halt of the row, the `pr-lifecycle` skill § *Halts*) — is in
[`deferred-work/SKILL.md`](../../deferred-work/SKILL.md).

## Step 3: Create PRD Document

**Location**: `docs/1-WIP/PRD-YYYY-MM-DD-feature-name.md`

Follow the PRD template from `.agents/skills/pr-lifecycle/references/prd.md`.

Include:
- Header metadata (date, PRD type)
- Affected features (ALL feature docs impacted)
- Summary and background
- Proposed changes (what's changing, what's staying the same)
- Impact analysis (consumers + toolchains)
- Implementation plan
- Acceptance criteria with checkboxes
- References to affected features

**Do not reference the PRD from `README.md` or any other stable document** — nothing links
into `1-WIP/` (`AGENTS.md` § Docs layout). The PRD lists the feature docs it affects; the feature
docs learn of it only when `/wrap-context-docs` merges its content in.

Go on to the changeset without a PRD review: the PRD's path, its affected features and its
acceptance criteria are listed in the summary under **Decided without review**. A requirement the
interview left open is asked about **before** the PRD is written, not after.

## Step 4: Create Changeset Document

Start the changeset per the `pr-lifecycle` skill § *Start a changeset*
(`.agents/skills/pr-lifecycle/SKILL.md`): the calling command closes its own planning row with
evidence and every later row starts ⬜; the discovery companion already exists from Step 2, and
`## Prerequisites` carries Step 2b's verdicts (`pr-lifecycle/references/changeset.md` §2.5) —
omitted entirely when the scan found nothing relevant. Beyond the skill's list, the planning flow fills:

- Affected files and rules (with links to the docs)
- Related feature documentation (link to PRD from Step 3)
- Summary and background
- Scope (high-level deliverables; their progress is TODOs under the rows, never checkboxes here)
- Technical changes — **State A** distilled from the Step 2 analysis
- Implementation milestones (specific, measurable — TODOs nested under the Green row)
- Testing plan, in Bazel terms (see below)
- Acceptance tests (target labels and file paths)
- Technical debt & production readiness (empty, populated during development)
- Decisions & trade-offs (document choices made during planning)
- Refactoring needed (empty sections per validation phase)
- Validation results (empty sections per validation command)

**Testing plan.** Tests here are Bazel tests. A rule or toolchain change is proven by a `cc_test`
that builds and runs with the toolchain, or by an `sh_test` (from `rules_shell`) that inspects the
produced binary (`file`, `readelf`, `nm`, `strings` — for example to prove no host path or host
libc leaked in). A change in how a whole workspace consumes the module is proven by an example
under `examples/<name>/`, run by `tests/run_examples.sh <name>`. Pick the smallest of these that
proves the behaviour. The command to run them is in `AGENTS.md` § Toolchain ("The PR's tests").

**CRITICAL**: Take extra time on the testing strategy. This directly feeds the red phase — every acceptance test defined here becomes a real target. Define:
- Descriptive target names that read as behavior specifications
- Exact labels and file paths where each test will live (for example `//examples/zig:hello_test`)
- What each test validates and why it matters

**MANDATORY**: Nest the plan-derived TODOs under the `## Workflow` rows that do them — the only
checkboxes in the changeset (`  - [ ]` / `  - [x]`). The planning row's are ticked by this phase;
each later command seeds its own *Row TODOs* when its row starts, after the planner's. Under Wrap
go the wrap obligations (always `Verification executed — result recorded`) plus the optional `/pr-wrap`
steps this change needs (`/pr-wrap` § *Workflow row*, *Row TODOs*) — plainly, or `(optional) … — run
if <condition>` for `/pr-wrap` to decide; it may add more if scope grows. None of them is a review gate.

```markdown
## Workflow

- [wf 1] ✅ YYYY-MM-DD `/plan-red` Plan — PRD, changeset, initial discovery · PRD + this file
  - [x] Record initial discovery (`YYYY-MM-DD-feature-name-initial-discovery.md`)
  - [x] Cross-check the deferred-work records — TODOs, code issues and deferred answers (Step 2b)
  - [x] Create/update PRD documentation
  - [x] Create changeset (this document)
- [wf 2] ⬜ `/plan-red` Red — failing Bazel tests, committed ·
- [wf 3] ⬜ `/green` Green — implement until every red test passes ·
  - [ ] Milestone 1: {specific, measurable}
  - [ ] Acceptance: `//examples/zig:hello_test` passes
- [wf 4] ⬜ `/pr-wrap` Wrap — validate, clean up, verification, docs ·
  - [ ] Verification executed — result recorded
  - [ ] Close resolved `docs/todo/` and `docs/code-issues/` records; file a TODO for anything deferred
- …
```

## Step 5: Handoff

Present complete summary:

```
**CRITICAL FOR CONTEXT & SUMMARY**

PRD created: docs/1-WIP/PRD-YYYY-MM-DD-feature-name.md
Changeset created: docs/1-WIP/YYYY-MM-DD-feature-name.md
Initial discovery: docs/1-WIP/YYYY-MM-DD-feature-name-initial-discovery.md
Workflow: <preset> — <k> rows; planning row ✅

Affected files:
- cc/extensions.bzl
- cc/private/toolchain_repo.bzl

Acceptance tests planned:
- //examples/zig:hello_test (examples/zig/BUILD.bazel)
```

## Rules

- Never skip the user interview — requirements come from the user, not assumptions
- Never skip code analysis — State A must reflect actual current implementation
- Never skip Step 2b — cross-check `docs/todo/`, `docs/code-issues/` and `docs/deferred-answers/`
  before writing the changeset, and give every relevant item a verdict in `## Prerequisites`,
  including the ones you decide not to fix. The rules live in `.agents/skills/deferred-work/`; the
  records do not
- A changeset's goal is the **full planned scope**. Deferring planned scope needs a named blocker,
  refuted alternatives and the developer's recorded consent — asked for by a ⛔ halt of the row,
  never mid-turn; see the `deferred-work` skill
- The initial-discovery companion is a full Explore dump, not a summary; append later passes,
  wrap deletes the file
- Always read existing docs/code before writing State A
- List the PRD in the summary under **Decided without review** — no PRD review gate
- Take extra time on testing strategy — don't rush
- Make milestones specific and measurable
- Define acceptance tests with descriptive names and file paths
- Don't edit stable docs under `docs/` directly — use the changeset workflow
- Don't reference a PRD, changeset or discovery companion from any stable document — `README.md`,
  a feature doc, `docs/architecture.md`. Nothing links into `1-WIP/` (`AGENTS.md` § Docs layout)
- Don't create changeset without reading State A docs
- Don't include process instructions in changeset content
- Quality first — never compromise document quality
