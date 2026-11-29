# The code-issue record — `docs/code-issues/`

One verified finding against one symbol or file that a change did not fix. One file per finding.
This repo has no analyzer command: a finding comes from the developer, a review, or a command that
checked it by hand (an oversized file, dead code, a rule with no test, a hardcoded path, a
host-compiler fallback risk).

## Layout and filename

```
docs/code-issues/
├── oversized-file-toolchain-repo.md
├── missing-tests-wasi-sysroot.md
└── dead-code-legacy-flags.md
```

Filename `<category>-<file-slug>[-<symbol>].md`. Categories: `oversized-file`, `missing-tests`,
`dead-code`, `duplicate-code`, `hardcoded-path`, `hermeticity-risk`.

**No date prefix, deliberately — unlike a TODO.** A code issue is a **standing property of the
code**, not an event: re-checking must find and update the file that already names that symbol
rather than deposit a second copy of the same finding. The identity is `(category, file, symbol)`,
and the filename encodes it.

**No index.** The listing is the index.

## Template

```markdown
# <category>: <symbol or file>

**Location:** `cc/private/toolchain_repo.bzl:412` — `_impl`
**Category:** oversized-file
**Detected:** YYYY-MM-DD by <the developer | the command | the review>
**Measure:** 780 lines · 6 responsibilities · no test enters `_impl` directly
**Status:** Open (a record exists only while the issue is open — fixing it deletes the file)
<!-- only when they apply -->
**Moved:** was `<old path>` — relocated by <what moved it>
**Supersedes:** `<old-filename>` — <what changed about the category>

## Measurement history

| Date | Measure | Note |
|---|---|---|
| 2026-06-14 | 610 lines | first detection |
| 2026-08-01 | 780 lines | growing under active change |

## What was found

<The measurement, and how it was taken. "Not measured" is not "clean".>

## Why it matters here

<What breaks, or breaks silently, while this stands. A number is not a finding on its own; the
finding is that this code is where behaviour changes go and nothing catches a mistake.>

## What would close it

<Concretely: add tests for X (missing-tests — never delete), delete Y after a reference search
(dead-code), split at the seam between A and B (oversized).>

## Verified by hand

<MANDATORY before the file is trusted as a prerequisite. Say what you checked and what the first
look got wrong — Starlark macros and `load` chains hide callers from a plain grep. An unverified
finding is a lead, not an issue.

APPEND on a re-check, dated; never delete an earlier verification. If a later check contradicts it,
add the contradiction and say which is right.>
```

`Verified by hand` is **mandatory before the file is written**. An unverified finding is a lead, not
an issue, and must not be filed as one.

**`Measurement history`** is what makes an updated file worth more than a fresh one: a number
climbing across three checks says the code is being actively made worse, and no single measurement
can say that. Append a row per check — including checks where nothing changed.

## Re-checking reconciles; it never duplicates

Match every finding against this directory **before** writing. Duplicate issue files are the failure
mode that reconciliation exists to prevent: two files describing the same function, with different
numbers, only one carrying the hand-verification note, and no way to tell which is current.

| Situation | Rule |
|---|---|
| The identity **moved** (file or symbol renamed) | match by **symbol and file stem independently**, not by filename — a filename lookup calls every moved issue "new". A hit means `git mv` plus a `**Moved:**` line |
| The code no longer shows it | not automatically fixed. Confirm the *code* changed, then delete the file in that commit |
| A finding matches an issue a **deleted** record once held (`git log --diff-filter=D -- <path>`) | **new file** with `**Regressed:** <commit that deleted the record> (<date>)`. That it was fixed once and came back *is* the finding |
| The symbol changed **category** | new file with `**Supersedes:** <old-filename>`, and the old file **deleted**. Exactly one file per symbol exists |

## Partial resolution — the state that gets mis-recorded

A changeset that improves an issue without closing it leaves the record **open**, updated:

- a `Measurement history` row with the improved numbers and the PR that moved them;
- *What would close it* rewritten to name **only the remainder**;
- the file **kept** — deleting it would hide the remainder.

```markdown
| 2026-09-20 | 310 lines | PR #2401 split the repo rule; `_impl` still has no test |
```

**A partial fix whose file is deleted is worse than no fix recorded at all.** The file leaves the
directory, so the next planner never sees the remainder. Equally, leaving *What would close it*
describing the original gap makes them re-plan work already done: the history goes in
`Measurement history`, the remainder goes in the prose.

`/green` writes this, `/pr-wrap` verifies it against the changeset's **Outcome** column
(`◐ Partly`), and `/wrap-context-docs` is the last chance to get it right — after that the changeset
is deleted and the mapping is gone.

**An update overwrites measurements and appends judgment.** `Location`, `Measure` and *What was
found* are overwritten. `Measurement history` gains a row and is never pruned. *Verified by hand*
and anything a developer wrote are appended to, never replaced.

## Querying

```bash
ls docs/code-issues/                                  # everything open
grep -rl 'toolchain_repo' docs/code-issues/           # findings against a file you will edit
grep -rl '_impl' docs/code-issues/                    # by symbol, wherever it now lives
```

**There is no closed state.** A fully resolved issue's file is deleted in the fix commit, so every
file listed is open. Closed history is `git log --diff-filter=D -- docs/code-issues/`.

**An empty or missing directory is not proof of clean code** — it means nobody recorded a finding.
Say so in the changeset when the change lands in code you did not read closely.

## Referencing a code issue from a changeset

Use the path in backticks, **not** a Markdown link — same reason as for a TODO
([`todo-record.md`](todo-record.md)): a code issue is renamed whenever the symbol it names moves.

```markdown
| `docs/code-issues/oversized-file-toolchain-repo.md` | ⛔ Blocking | Split first — see Scope |
```
