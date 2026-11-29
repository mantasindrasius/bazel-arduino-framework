# Planning cross-check — the TODO, code-issue and deferred-answer records

Planning reads the three records **after** the code analysis, once you know which files and modules
the change touches, and **before** the changeset is written. Discovering an item during `/green` is
late: by then the only choices are to work around it, silently make it worse, or stop.

Called by `/plan-red`, `/plan-ft-dev`, `/plan-pr-stack` and `/add-to-pr-stack`, via the `planning`
skill.

## Scan

```bash
# 1. The listings are the index
ls docs/todo/ | sort -r | head -30
ls docs/code-issues/ 2>/dev/null
ls docs/deferred-answers/ 2>/dev/null

# 2. Records against the files and subjects this change will edit
grep -rl -F 'cc/extensions.bzl' docs/todo/ docs/code-issues/ docs/deferred-answers/ 2>/dev/null
grep -rl -iE '(wasi|sysroot|<your-module>)' docs/todo/ docs/code-issues/ 2>/dev/null
```

**An open deferred answer is a decision the developer has not seen yet.** Its verdict goes under
`## Prerequisites` → `### Open Deferred Answers` (`pr-lifecycle/references/changeset.md`).
When the new change would build further on its pick, the verdict is ⛔: a requirements question for
the developer, asked in this plan's interview, or, under `#yolo`, recorded as a new deferred answer
that cites the old one. The developer then reviews both together. Building on it silently makes an
override more expensive with every change.

**Enumerate every open record before narrowing.** A per-file grep is a *lens* on the open set, not
the set itself — a missing-tests record in the path of this change is a prerequisite too, and
filtering it out of the scan means it never gets a verdict.

**An empty `docs/code-issues/` is not proof of clean code.** Say in the changeset when the change
lands in code nobody has checked (a large rule file, an untested path, a file you are about to grow).

Read the **body** of every candidate, not the heading. A TODO's *why it could not be done* paragraph
and a code issue's *what would close it* section are what decide the verdict.

## Classify every hit

| Verdict | Meaning | Where it goes |
|---|---|---|
| ⛔ **Blocking** | the change cannot be implemented *correctly* without it | `## Prerequisites`, **and** a TODO under the row that clears it — it is work, not a note |
| ⚠ **During** | the change touches it, would make it worse, or must not re-introduce it | `## Prerequisites`, as a constraint on how the work is done |
| ℹ **Answered** | planning resolved an open question the item asks | `## Prerequisites` with the answer — and close the item at wrap |
| — **Unrelated** | same area, different concern | nothing. Do not pad the changeset |

**Blocking means correctness, not convenience.** The test: name the two or three ways to proceed
without it, and check whether each is *wrong* rather than annoying. A 700-line rule file you would
rather not read is not blocking. A rule whose only extension point is a function no test enters,
where the change must alter that function's behaviour, is.

Record the verdict even when it is "considered, not fixed here". The value is that a reviewer sees the
item was weighed rather than missed.

## Right-size the fix

| Size and location | Shape |
|---|---|
| Small, inside this change's own files | do it here; say so in `## Prerequisites` |
| Small, in shared code | **a separate change that lands first.** On a **single PR** (`/plan-red`) that is a prerequisite PR off `main`. On a **stack** (`/plan-pr-stack`) it is **its own stack node** (typically PR₁) — never a PR outside the stack this command is creating. Name it in `## Prerequisites` so nobody starts the dependent work before it exists |
| Large | its **own changeset** and PR. In a stack, **its own node in that stack** |

⚠ **Never absorb a large restructure into a feature change.** It buries a reviewable diff under a
mechanical one, and no reviewer can then tell the behaviour change from the move.

If the developer declines a fix you proposed, **record the observation; do not let it evaporate**:
a measurable finding becomes a code-issue record, anything else a TODO with
`**Category:** Future enhancement` (no consent needed — it was never in scope). Note in the
changeset's `## Decisions & Trade-offs` that it was proposed and declined, and what the change does
instead.

## Carry the verdicts into the changeset

The `## Prerequisites` tables have four columns and two authors. **Planning fills `Item`, `Verdict`
and `Disposition`** — what the item is and what this changeset intends to do about it — and leaves
**`Outcome`** as `*(filled by /green)*`. `/green` fills it with what actually happened, `/pr-wrap`
refuses to wrap while any cell is still a placeholder, and `/wrap-context-docs` acts on the column to
close, narrow or confirm each record **before the changeset is deleted**.

So write a `Disposition` that a later phase can be held to: "fixed here — see the Green row's TODOs"
is checkable, "consider addressing" is not.

Every relevant item ends up in `## Prerequisites` with a verdict, and a ⛔ blocking one also earns a
TODO under the row that clears it. Reference each record **by path in backticks, not a Markdown
link** — a code issue is renamed when the symbol it names moves, and the link rots silently.
