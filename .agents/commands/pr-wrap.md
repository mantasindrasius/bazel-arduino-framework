---
description: PR preparation - validate against the plan, verify, decide each open TODO, wrap the docs, push and open the PR ready; halts the Wrap row instead of asking
---
## PR Wrap - Prepare Changes for Pull Request

Validate the change, verify it, wrap its docs, and open the PR ready.

**Goal**: The PR leaves draft with the code verified, the docs in their final state, and every open
TODO decided.

## Workflow row

Follows the `pr-lifecycle` skill (`.agents/skills/pr-lifecycle/SKILL.md`). Owns **Wrap**. Result:
the wrap commit SHA, `docs wrapped`. The wrap deletes the changeset, so step 5 carries the `[wf]`
rows forward. Halts, beyond the skill's: gaps against the plan (steps 1, 2 — **Result** names the
incomplete implementation row, e.g. *row 3 Green: 2 acceptance criteria unimplemented*); an Outcome
nobody can determine or an unrecorded deferral (3a, 3b, 4); build or tests still red with no fix
(step 2).

**Row TODOs — which steps run is planned in the changeset.** The planner writes the Wrap row's
TODOs from this catalogue. Seeded when missing, after the planner's wrap obligations:

- rebased, leak check passed (0 — stack only)
- changes validated against the plan (1)
- build, tests and format green (2)
- prerequisites reconciled (3 — only with `## Prerequisites`)
- every TODO row decided (4)
- docs wrapped, rows and TODOs carried into the wrap commit and PR body (5)
- stack readiness gate passed (6 — stack only)

Opening the PR ready, or readying the draft (step 6), is the row's closing act, not a TODO. Neither
is anything that runs after it (`pr-lifecycle` skill § *Post-wrap*): never seed or carry a TODO for
the PR, its checks or its review. The row never removes a planned TODO.

## Cursor agent offload (`#cursor-subagent`, `#composer`, `#glm`)

With `#cursor-subagent` (or `#composer`) or `#glm` in the request, this command's work is done by
the Cursor agent (`agent -p`), driven by the smallest allowed subagent — the `cursor-subagent` skill
(`.agents/skills/cursor-subagent/SKILL.md`), stage W, with the skill's **row consent**. `#composer`
uses `COMPOSER_MODEL`; `#glm` uses `glm-5p3-flash`. The Cursor agent runs on this machine only. The
main agent readies the host (guiding the user through a missing Cursor agent CLI or login), runs the
preflight, briefs the driver, reports a halt — the row's ⛔, written, committed and pushed by the
Cursor agent — in its end-of-turn summary, and verifies the result. Every TODO under the row still
runs; only who types changes. Step 4 decides without review here too, and a halt comes back as the
Wrap row's ⛔. Only on request — never chosen on the agent's own initiative. Every modifier this
command honours, `#yolo` included, is defined once in the `behaviour-modifiers` skill
(`.agents/skills/behaviour-modifiers/SKILL.md`).

## Stack Branches — read first

If this branch is part of a PR stack (`gh stack view` succeeds, or its changeset carries a
`## Stack Context` section that lists it), the rules below apply on top of the steps.

- **Step 0 — always run `/pr-stack-rebase` first** (`.agents/commands/pr-stack-rebase.md`, this
  branch only), before any validation that reads a code diff. A ⚠-free `gh stack view` is **not** a
  skip; an already-current branch is verify-and-publish, which still counts. **No code diff may run
  while there is any risk of leaked ancestor commits** — including the nested `/validate-changes`
  in steps 1 and 2, which rebase again (cheap when current); do not skip either.
- The nested `/validate-changes` runs execute in **stack mode**: they commit and push the branch
  and return a verdict; a gap, leak or unplanned deletion halts this row (steps 1, 2).
- **Never `gh stack sync` / `gh stack rebase` from this worktree** — they cascade over the whole
  stack. `/pr-stack-rebase` is the only rebase path from here.
- **Wrapping covers this PR's stack documentation too** — its changeset, its PRD, and the shared stack
  `## Stack Context` section — all of it inside this PR's own changeset. See step 6.
- **A stacked PR goes up for review only with no WIP of its own left** — own docs wrapped, own boxes
  ticked, own `TODO(pr-<this-k>)` stubs implemented. Inherited stubs owned by another PR are not
  WIP and stay untouched — **do not delete them**.
- **Mark ready per-PR** (`gh pr ready <N>`), never `gh stack submit --open`, which flips every PR in
  the stack — including drafts still being implemented.
- **The worktree stays** — the post-wrap procedures (`/fix-pr`, `/yolo`'s Approve and Land) run
  in it. It is removed only once they are done (by `/yolo-pr-stack`'s own removal step, or by the
  developer), never by the Wrap row, and never the branch (a successor bases on it). See the
  worktree rules in the `pr-stack` skill (`.agents/skills/pr-stack/SKILL.md`).

## Prerequisites

- Current changes committed (never with `--no-verify`, never amended)
- Changeset document in context (if applicable): `docs/1-WIP/YYYY-MM-DD-*.md`
- PRD document in context (if applicable): `docs/1-WIP/PRD-YYYY-MM-DD-*.md`

## Steps (Execute in Order)

### 0. Stack rebase — HARD GATE (stack branches only)

Detect a stack the same way `/validate-changes` does (`gh stack view`, this branch in a changeset,
`Inherited Dependencies`). Ordinary branch → skip to step 1.

Stack branch → **required, not optional**:

1. Load the `pr-stack` skill (`.agents/skills/pr-stack/SKILL.md`).
2. Run `/pr-stack-rebase` (this branch only) — always, before step 1. Tree must be clean
   (prerequisites: current changes committed).
3. Confirm the leak check passed: `git log --oneline origin/<base>..HEAD` is **only this PR's
   commits**. If it is not, **halt the row ⛔** (leak). Do not start `/validate-changes`, do not run
   `git diff`, and do not delete extra files to shrink the diff.
4. Confirm the rebased state is **on the remote** (`git rev-parse HEAD origin/<branch>` match —
   `/pr-stack-rebase` Step 4b pushes it). If it could not be published, **halt the row ⛔**.
5. Do not proceed to step 1 until this gate passes.

### 1. Validate Changes → Fix

Run `/validate-changes` → fix the issues found, Minor included. On a stack branch this nested run
rebases again before it diffs. If it reports a leak, unplanned deletions or gaps against the plan,
**halt the row ⛔** — the repair is restoring predecessor code / rebasing (never deleting extra
files), or finishing the implementation row the gap belongs to. Name it in **Result**.

### 2. Verify

Targeted runs, per `AGENTS.md` § Toolchain:

- **Format**: `buildifier` on the files the change touched.
- **Build**: `bazel build //...`
- **The PR's tests** (`AGENTS.md` § Toolchain — scoped): `bazel test` on the touched packages,
  `tests/run_examples.sh <example>` for each example the change touched, and for shared code
  (`cc/`, `arduino/`) the one or two examples that exercise the changed path. Never the full suite:
  every example and the root module run in CI, and the PR's checks are the gate.

Name the selection in the summary. When a fix here changed code, re-run `/validate-changes` — on a
stack branch it rebases again (verify-and-publish when current). A leak, unplanned deletion or new
gap against the plan **halts the row ⛔** (as in step 1).

A build or test still red, with no fix available, is a **⛔ halt**. The answer is never a
workaround.

### 3. Reconcile the Deferred-Work Prerequisites — before wrapping

The changeset is about to be **deleted**. Its `## Prerequisites` section is the only place the
mapping from *this change* to the records it addressed is written, so this is the last point at which
that knowledge can be moved. Load the `deferred-work` skill (`.agents/skills/deferred-work/SKILL.md`).
Its records live in `docs/todo/` and `docs/code-issues/`.

If the changeset has no `## Prerequisites` section, skip this step.

**3a. Every Outcome cell must be filled.** `/green` fills them; this is the gate.

```bash
# rows whose Outcome cell is still the planning placeholder
grep -n 'filled by `/green`' docs/1-WIP/<changeset>.md
```

A blank or placeholder Outcome is **indistinguishable from work nobody did**, and wrap treats it that
way: determine what actually happened to that item, and fill it. Do not guess from the diff — if you
cannot tell, **halt the row ⛔** and name the item.

**3b. Check each record matches its Outcome.** The two can drift, because `/green` writes them in
separate steps and a later fix may have moved the facts again:

| Outcome says | The record must say | If it does not |
|---|---|---|
| ✅ **Resolved** | the file is **deleted** (`git rm`), its closing line in the commit message | delete it now |
| ◐ **Partly** | still **open**, with a `**Progress:**` line (or a `Measurement history` row for a code issue) and *What is left* / *What would close it* narrowed to the remainder | update it now |
| ➖ **Unchanged** | untouched | nothing to do |
| ⛔ **Deferred** | a TODO file exists with a named blocker and the developer's recorded decision (their answer to a ⛔ halt) | **halt the row ⛔** — an unrecorded deferral is a silent scope cut, not a wrap-time detail |

**A ◐ Partly is a legitimate wrap state and often the honest one.** A partial fix whose record is
deleted as ✅ Resolved is worse than no fix recorded at all: the next planner never sees the
remainder.

**3c. Delete exactly the records this PR resolved.** They live in `docs/todo/` and
`docs/code-issues/`, not in `docs/1-WIP/` (which wrap empties). A ✅ Resolved row means its record
is `git rm`'d in this PR. ◐ Partly and ➖ Unchanged records, and every record the PR did not touch,
stay. A ✅ row whose file is still present, or a deleted file whose row is not ✅, is a failed step.

Report in the step-7 summary: per prerequisite, its Outcome and what happened to its record; every
record file touched; and anything left ◐ Partly or ⛔ Deferred, with a visual indicator.

### 4. Unresolved TODOs this PR added — decided here

**Before wrapping docs or marking ready**, every deferred-work record **this PR introduced or left
open** gets a decision. Nothing waits for the developer: the table and every decision go into the
summary under **Decided without review**, and into the PR body. The developer did not see them
before the PR went up, so they have to be visible after.

Load the `deferred-work` skill (`.agents/skills/deferred-work/SKILL.md`).

```bash
base=$(gh pr view --json baseRefName --jq .baseRefName 2>/dev/null || echo main)
git fetch origin "$base" --quiet
mb=$(git merge-base "origin/$base" HEAD)

# Records this PR added (new files) or edited
git diff --name-only --diff-filter=A "$mb"..HEAD -- 'docs/todo/*.md' 'docs/code-issues/*.md'
git diff --name-only "$mb"..HEAD -- 'docs/todo/*.md' 'docs/code-issues/*.md'
```

Build **one table**:

| Include | How to find it |
|---|---|
| TODO files this PR **created** that are still Open | new paths under `docs/todo/` (a TODO file this PR created and also resolved is never listed — it was deleted) |
| Prerequisite rows left ◐ Partly or ⛔ Deferred | step 3 — even if the file pre-existed, this PR owns the remainder |
| Unchecked changeset boxes with no TODO file | a deferral that was never recorded — **halt the row ⛔**, do not wrap over it |

Decide each row by its recommendation. **Recommend, do not just enumerate**: a small remainder
inside this PR's own files usually belongs in this PR; a remainder that would grow a reviewed diff
late, or that belongs to another stack node, usually belongs in a follow-up.

| Recommendation | Effect on this command |
|---|---|
| **Solve in this PR now** | implement it here, then re-run steps 1–3 over the change. **At most once per run** — a second "solve now" becomes recorded debt |
| **Follow-up PR** | write the plan pointer into the TODO file (`**Progress:**` / a one-line plan pointer — whether it is stacked or off `main` after this lands) and continue |
| **Leave as recorded debt** | continue, and mark the row ⚠️ accepted debt in the summary |

An unrecorded deferral of **planned** scope is not a disposition choice: it is the skill's
planned-scope halt. `/fix-pr-stack` later reads the TODOs this step records.

Lead the summary's **Decided without review** with the table when it is non-empty:

```markdown
### Unresolved TODOs this PR added

| Kind | Path | What remains | Decision |
|---|---|---|---|
| TODO | `docs/todo/YYYY-MM-DD-….md` | … | follow-up PR / ⚠️ recorded debt / solved in this PR |
```

If the table is **empty**, say so in one explicit line — *"This PR added no open TODOs."* — so
silence cannot be mistaken for a skipped step.

### 5. Update & Wrap Documentation

**This is the mandatory step of the draft → ready transition** (`pr-lifecycle` skill
§ *Lifecycle*): the PR goes up for review next, so its documents are wrapped now — never earlier,
never after merge. A PR meant to stay a draft does not run this row; the developer leaves it ⬜.
Reviewers then read the feature and architecture docs the change produced, not a changeset
describing a delta.

Run the `/wrap-context-docs` procedure: transfer State B into the stable docs (layout in
`AGENTS.md` § Docs layout), add the changelog entry and the changeset history entry, delete the
changeset/PRD from `docs/1-WIP/`, and delete `{slug}-initial-discovery.md` (do not merge it into
stable docs). A ⛔ stop it reports (an Outcome still `(filled by /green)`, an open TODO with no TODO
file, an incomplete changeset) halts the Wrap row with its options.

**Capture what the PR body needs first.** The changeset's `## Summary` (what the branch delivers),
the verification that ran, and the step 4 table are read **before** the wrap deletes the changeset.

**Carry the `[wf]` rows with their TODOs.** The wrap deletes the changeset, and its `[wf]` lines
and the TODOs nested under them go with it. Close the Wrap row ✅ in their last copy and carry them
forward verbatim:

- **Into the wrap commit's message**, always — the rows and TODOs under a `Workflow:` line. Git
  keeps it, so whichever row runs next can read it from the commit that deleted the changeset
  (`git log --diff-filter=D -1 --format=%B -- docs/1-WIP/<changeset>.md`).
- **Into the PR body**, when the PR already exists (a stacked draft, or a re-run): the
  `## Workflow` section, synced per the `pr-lifecycle` skill § *PR description* — read from the
  changeset **before** it is deleted, with the Wrap row's TODOs ticked.
- **Deferred answers**, when this branch added any (a `#yolo` run): the PR body's
  `## Deferred answers` table, one row per record
  (`git diff --diff-filter=A --name-only "$mb" -- 'docs/deferred-answers/*.md'`). The wrap never
  deletes a record. Only the developer's review closes one (`deferred-work` skill,
  `references/deferred-answer-record.md`).

**A re-run after the wrap** (the developer added commits to a wrapped PR) resolves the rows from the
PR body (step contract, step 1 *After the wrap*) — there is no changeset left to delete. It sets the
Wrap row ⏳, unticks the TODOs the new commits invalidate, runs steps 1–2 over the commits since the
wrap commit, and in this step runs `/wrap-context-docs` in its *Post-wrap Mode* — the new commits'
diff is the State B source, the already-wrapped docs are the targets, and the re-wrap writes its own
history file — in a commit declared as a wrap (`Docs-Wrap: /wrap-context-docs`). Then it closes the
row ✅ in the PR body. Step 6 finds the PR already ready and only pushes.

Wrap is the last row, so this copy is final: every row ✅ or ➖, every TODO ticked. Nothing after
the wrap adds to it.

In a stack, ready and wrap **bottom-up**, so each predecessor's docs leave `1-WIP` before its
successors' — that is what the forward-only linking rule depends on.

**Before wrapping**: execute every open TODO under the Wrap row — the planner's wrap-time
obligations (see `.agents/skills/pr-lifecycle/references/changeset.md`). This includes feature-doc
updates, `README.md` updates, architecture-diagram updates (the `### Architecture Diagram` spec in
`## Technical Changes`, applied to `docs/architecture.md`), and the
`docs/changesets/YYYY-MM-DD-<slug>.md` file. Only once none of them is open: update changeset
progress and wrap.

### 6. Open the PR Ready — Stack Docs and Readiness Gate First on a Stack

**Every branch** ends the wrap here: the title is corrected (below), the branch pushed, and the PR
opened ready — or the existing draft marked ready. An ordinary branch skips straight to *Correct
the title*; the stack docs and the readiness gate are a stack branch's.

**Stack branch — required, not optional.** `/wrap-context-docs` runs in **Stack Mode**: it wraps only
the docs this PR owns, never touches a predecessor's or successor's documents, and keeps forward links
to successors as PR numbers rather than `1-WIP` paths.

**Nothing hands off.** This PR's stack context is a `## Stack Context` section of its own changeset,
so it is wrapped and deleted with it. There is no shared manifest, no cross-branch push, and no
"action required" notice — a wrap touches only the branch it runs on.

If this branch still carries a `docs/1-WIP/STACK-*.md`, it predates this model: fold each row into
the matching PR's changeset `## Stack Context` and delete the file rather than pushing it anywhere.

Then enforce the **readiness gate — no WIP of this PR's own may remain**:

| Check | Passes when |
|---|---|
| Own changeset wrapped out of `docs/1-WIP/` | content transferred into stable docs, source deleted |
| Own `{slug}-initial-discovery.md` deleted from `docs/1-WIP/` | deleted, not merged into stable docs |
| Own PRD wrapped out of `docs/1-WIP/` | same, or deferred with a written reason |
| `scripts/check-unwrapped-wip.sh --base origin/main` | exits 0 |
| No open TODO under any row before Wrap | every TODO `[x]`, or annotated **and** backed by a `docs/todo/` file |
| Every `## Prerequisites` **Outcome** cell filled | ✅ resolved / ◐ partly / ➖ unchanged / ⛔ deferred — no `(filled by /green)` placeholders left (step 3a) |
| Every record matches its Outcome | resolved records deleted, partly-addressed updated and left open, deferred backed by a TODO file (step 3b) |
| Unresolved TODOs this PR added | step 4: **every TODO row has a decision**, listed in the summary and PR body; empty table stated explicitly |
| Deferred answers this PR added are surfaced | every added `docs/deferred-answers/` record has its row in the changeset's `## Deferred Answers` section, the PR body's `## Deferred answers` section and the summary, and is carried into the history entries (`/wrap-context-docs` step 7c); none deleted by the wrap |
| `git grep -n "TODO(pr-<this-k>)"` | no hits — this PR's own stubs are implemented |
| No `wip:` / `fixup!` commit left | unless the PR lands squashed |
| `/pr-stack-rebase` ran and leak check passed | `origin/<base>..HEAD` is this PR's commits only |
| No unplanned deletions | `/validate-changes` passed — predecessor-owned files/stubs still present; deleted paths map to the changeset |

**Inherited `TODO(pr-<other-k>)` stubs are NOT this PR's WIP** — they belong to the PR that owns them
and must stay untouched. Only this PR's own `k` counts.

### Correct the title before marking ready — MANDATORY

**This is the last moment the title can be fixed.** A squash merge turns it into the commit message
on `main` permanently; retitling a merged PR changes the PR page and leaves the commit untouched.

Re-read this PR's title and check every line:

- **It states what the branch delivers, in its finished state.** The title was written at planning,
  before the implementation existed, and green phases move scope. The changeset's `## Summary` is
  usually the corrected wording.
- **No process artifact**: `red`, `green`, `stubs`, `failing tests`, `WIP`, `phase N`.
- **Not a branch slug** — `pr 4 production wiring` is what a tool leaves behind when nobody replaces
  it.
- **Format** (stack PRs): `<type>(<scope>): <what it delivers> (#<stack-slug> K/N)`, with `K/N`
  matching the stack's current shape.

  **Read the slug from the PR's own current title**, not from the changeset. Wrapping *deletes* the
  changeset, so by the time this step runs its `## Stack Context` may already be gone — and the same
  is true for any later `/add-to-pr-stack` or `/split-pr-to-stack` on a stack whose lower PRs have
  wrapped. The title was set with the slug at planning, which makes it the one source that survives:

  ```bash
  slug=$(gh pr view <N> --json title --jq '.title' | grep -oE '\(#[a-z0-9-]+ [0-9]+/[0-9]+\)$' \
         | grep -oE '#[a-z0-9-]+' | tr -d '#')
  ```

  If that yields nothing (the title was never set in the format), read it from this branch's
  changeset **before** the wrap step deletes it, and say so in the report.
- **Subject ≤ 100 characters** after `: `, including the trailing group — and remember GitHub
  appends ` (#<pr>)` on squash merge, so budget ~8 more characters than the title shows.

```bash
title="<type>(<scope>): <what it delivers> (#<slug> <K>/<N>)"
subject="${title#*: }"
# Must ABORT, not warn: `[ … ] || echo …` succeeds, so a bare warning would fall straight through
# to the edit and apply the overlong title anyway.
if [ ${#subject} -gt 100 ]; then
  echo "Subject is ${#subject} chars (max 100 before GitHub appends ' (#PR)'). Shorten it." >&2
  exit 1
fi
gh pr edit <N> --title "$title"
```

Then push and take **this PR** to ready with `/pr`'s *Open ready* procedure
(`.agents/commands/pr.md`): the `scripts/check-unwrapped-wip.sh --base origin/main` readiness gate,
the push, and either `gh pr create` without `--draft` or `gh pr ready <N>` on the existing draft —
per PR, never `gh stack submit --open`. Its body carries the `## Workflow` section exactly as step 5
left it. On a stack, confirm afterwards:

```bash
gh stack view              # expect ○ open, no ⚠ on this branch, base still the predecessor
```

`gh stack submit --open` would mark every PR in the stack ready, publishing drafts still being
implemented. Wrapping adds no commit to any other branch, so no successor is left `⚠` by this step.
Leave the worktree in place — `/fix-pr` runs in it.

### 6.5. Declare the wrap — not the wrap's job to wait

Wrap does not dispatch review and does not wait for CI. What the wrap owes later steps is the
declaration: a wrap commit declares itself with a `docs(<scope>): wrap ...` subject or a
`Docs-Wrap: /wrap-context-docs` trailer, and ordinary fix commits must not hand-edit stable docs
after a wrap.

### 7. Summary

The skill's summary, in the format below: the step 4 table leading **Decided without review**, the
PR it opened or readied (`#<N>`), and on a stack branch the readiness-gate result. **Next row** is
the next-row grep over the carried `[wf]` lines — none after Wrap, so it names the post-wrap step,
`/fix-pr`.

## Output Format

```markdown
## /pr-wrap — <changeset basename>

**Row <k> Wrap**: ✅ wrapped @ <sha> | ⛔ <reason>

### Done
| Step | Action | Status |
|------|--------|--------|
| 0 | /pr-stack-rebase (stack: always, before any diff) | ✅ / n/a |
| 1 | /validate-changes → fixes | ✅ |
| 2 | buildifier + `bazel build //...` + the PR's tests | ✅ |
| 3 | reconcile deferred-work prerequisites | ✅ / ➖ no `## Prerequisites` |
| 4 | TODO rows decided | ✅ empty / ⚠️ N open (decisions below) |
| 5 | /wrap-context-docs + `[wf]` rows carried | ✅ |
| 6 | stack: readiness gate → title corrected → PR opened ready / `gh pr ready` | ✅ #<N> |

- **Tests**: <selection> — all passing ✅
- **Documentation**: ✅ Wrapped

### Decided without review
- Unresolved TODOs this PR added — the step 4 table with its decisions
  *(If empty: "This PR added no open TODOs.")*
- Fixes applied (steps 1–2), Minor included
```

## Rules
- Follow the row's TODOs in order; wait for each to complete; never skip a planned or always-run step
- Don't wrap incomplete changesets
- Don't proceed with failing tests
- **Never delete predecessor-owned files or inherited stubs** to shrink a stacked diff. Extra files
  mean leaked ancestor commits; rebase, do not `git rm`.
