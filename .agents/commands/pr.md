---
description: Produce a ready-for-review PR - open it ready, or turn the branch's draft ready - with the wrap done first; never leaves a draft and never readies an unwrapped changeset
---
User wants this branch's PR **ready for review** on GitHub.

## What `/pr` produces

A PR that GitHub shows as **Ready for review**, by one of two endings:

- **No PR for the branch yet** → it opens one, ready (never `--draft`).
- **A draft PR exists for the branch** → it turns that draft ready (`gh pr ready`); it never opens a
  second PR.

Leaving draft requires the wrap, with no exception (`pr-lifecycle` skill § *Lifecycle*). `/pr` does
not wrap by a procedure of its own: on a planned branch it runs the Wrap row, `/pr-wrap`, whose last
act readies the PR; on an ad-hoc branch there is nothing to wrap. Either way the readiness gate
below runs immediately before the PR goes ready, so no path readies a PR whose `1-WIP/` documents
are unwrapped.

| Command | Leaves the PR | Validation | Wraps the docs |
|---|---|---|---|
| `/pr` | ready — opened ready, or draft → ready | none of its own — on a planned branch the Wrap row (`/pr-wrap`) runs what its changeset plans; on an ad-hoc branch nothing, beyond fixing what a commit or push hook rejects | yes, through `/pr-wrap` — before the PR goes ready |
| `/draft-pr` | draft | none, by design | no — the changeset stays in `1-WIP/` |

## No row

Opening the PR is never a `[wf]` row and never a TODO (`pr-lifecycle` skill § *Post-wrap*). On a
planned branch `/pr` runs the Wrap row and that row's result is the record; on an ad-hoc branch it
runs without a row and says so in the summary (step contract, step 1 *No changeset at all*).

## 1. Working branch selection — every path

Before anything is classified, wrapped or committed, so a wrap never lands on the wrong branch:

1. **If the user is in the main branch**:
   - **CRITICAL**: Create a new local branch from main first
   - Switch to the new branch: `git checkout -b feature-branch-name`
   - Commit changes to this new branch
   - Push to remote with tracking: `git push -u origin feature-branch-name`
   - **Why**: Never push main to a differently-named remote branch — it's error-prone and confusing

2. **If the user is in a different branch but not related to the current change**:
   - Halt ⛔ with the options *a) use this branch* · *b) create a new one*

3. **If the user has manually created the relevant branch**:
   - Just use this branch as-is

## 2. Base and stack currency — before any diff

Resolve the base the way the `pr-stack` skill tracks it (`gh stack view`, the PR's `baseRefName`,
the changeset's `## Stack Context`): `main` for an ordinary branch, the predecessor's branch for
a stack member. **A stack member runs `/pr-stack-rebase` in single mode now** — the same hard gate
as `/pr-wrap` step 0 — because a stale merge-base makes a predecessor's `1-WIP/` documents and
commits look like this branch's own. Only then:

```bash
base=<resolved base>   # main, or the predecessor's branch
mb=$(git merge-base HEAD "origin/$base")
```

## 3. What the branch carries

Resolve the changeset per the step contract, step 1 (`pr-lifecycle` skill § *Step contract*), list
this branch's own planning documents, and, once a wrap ran, what came after it:

```bash
git diff --name-only --diff-filter=AM "$mb" -- 'docs/1-WIP/*'
# the latest wrap: the newest commit whose subject is `docs[(<scope>)]: wrap…` (any case), or that
# carries a `Docs-Wrap: /wrap-context-docs` trailer line (exact case) — since a re-wrap in Post-wrap
# Mode deletes no 1-WIP/ file; else the commit that deleted the changeset
wrap=
for c in $(git rev-list "$mb"..HEAD); do
  if git log -1 --format=%s "$c" | grep -qiE '^docs(\([^)]+\))?: wrap([^[:alnum:]]|$)' ||
     git log -1 --format=%B "$c" | grep -qE '^Docs-Wrap: /wrap-context-docs[[:space:]]*$'; then
    wrap=$c; break
  fi
done
[ -n "$wrap" ] || wrap=$(git log --diff-filter=D -1 --format=%H "$mb"..HEAD -- 'docs/1-WIP/*')
[ -n "$wrap" ] && git rev-list --count "$wrap"..HEAD     # commits after the latest wrap
git status --short                                        # uncommitted work
```

| The branch carries | `/pr` does |
|---|---|
| A `1-WIP/` changeset, or carried `[wf]` rows whose Wrap row is not ✅ | **Runs the Wrap row: `/pr-wrap`, end to end**, under this invocation's tags. Its step 9 opens the PR ready, or readies the draft, through § *Open ready* below. When Wrap is not eligible — a row above it is not ✅ or ➖ — `/pr` does none of the wrap and readies nothing: **⛔ Needs you** names the first open row, with *a) run it (`/next`)* · *b) `/draft-pr` to share the work as a draft* |
| Carried `[wf]` rows with Wrap ✅, but commits after the latest wrap commit, or uncommitted work of this change | **The wrap is stale: runs `/pr-wrap` again** — its re-run after the wrap (step 8, *Post-wrap Mode*), with uncommitted work of this change committed first (§ 4). Uncommitted work that does not belong to the change halts ⛔ |
| Carried `[wf]` rows with Wrap ✅, the latest wrap commit is the last commit, and the tree is clean | § *Open ready* only — the rows already sit in the wrap commit's message for the body |
| `1-WIP/` documents but no changeset (a PRD or a discovery companion alone) | **⛔ Needs you**: the documents cannot be wrapped without a changeset — *a) plan the changeset* · *b) `/draft-pr`* |
| Nothing — no `1-WIP/` document and no carried rows | The ad-hoc path: § 4, then § *Open ready* |

## 4. Commit

1. Analyze the current changes and compose the commit. It includes only work relevant to this
   change; irrelevant functional changes halt ⛔, listed — the developer decides whether they are
   included.
2. Add relevant files that are not added to git yet.
3. Check `git status`: everything relevant staged, nothing else.
4. Commit with a Markdown summary of the changes, and push to the branch's remote
   (`git push -u origin <branch>` when it has none).

`/pr` runs **no validation of its own** — no build, test or format run; CI's checks on the PR are
the verification, and `/fix-pr` works them. The one exception is a commit or push that a hook
rejects: fix the cause the hook names (a formatting error — `buildifier` on the changed files only,
never the whole repo), then commit or push again. Never `--no-verify`, never
amend. A hook failure with no fix halts ⛔.

## Open ready — create, or ready the draft

The one procedure that takes a PR to ready. `/pr-wrap` step 6 runs it as the wrap's last act; the
ad-hoc and already-wrapped paths above run it directly.

1. **Readiness gate — always, immediately before the PR goes ready.** None of this branch's
   `1-WIP/` documents may remain, the same rule `.github/workflows/docs-wip-wrap-check.yml`
   enforces on a ready PR (`AGENTS.md` § Toolchain, WIP gate):
   ```bash
   scripts/check-unwrapped-wip.sh --base origin/$base
   ```
   A failure readies nothing. **⛔ Needs you** lists the leftovers, with *a) run the Wrap row
   (`/pr-wrap`)* · *b) `/draft-pr`*. Never delete or move a `1-WIP/` file to pass it — only the
   wrap removes them.
2. **The title** follows `/pr-wrap`'s title rules (§ *Correct the title before marking ready*): what
   the branch delivers, no process artifact, subject ≤ 100 characters.
3. **The body is rewritten whole, so it says where the branch stands now.** It is written from the
   branch at its pushed head, never patched onto what the body said before: a draft's body was
   written at planning or by `/draft-pr`, and describes intent, a WIP state and skipped checks. In
   order:
   - **What the branch delivers**, in its finished state — on a planned branch the changeset's
     `## Summary`, captured before the wrap, corrected to what the commits actually do.
   - **What changed**, per file or directory, when more than one is touched.
   - **Verification** — each check that ran with its result (✅ / ❌ / ⚠️ not run, and why), and on a
     planned branch the `## Verification` method's executed result. On the ad-hoc path `/pr` ran
     none: say so, and that the PR's CI checks are the verification.
   - On a planned branch: the `/pr-wrap` table of open TODOs and code issues with its decisions;
     `## Deferred answers`, when the branch added any; and
     the `## Workflow` section — rows with their TODOs (`pr-lifecycle` skill § *PR description*),
     every row ✅ or ➖, every TODO ticked, ending at the ✅ Wrap row, with no row or TODO for the PR
     itself. An ad-hoc branch has no `## Workflow` section.
   - Anything still open, marked ❌ / ⚠️ (`AGENTS.md` § *ALWAYS*) — never dropped to make the body
     read clean.
   - On a stack node: the `## Stack` block (`/plan-pr-stack` § the PR body), kept near the top and
     brought up to date — node, `K/N`, base, **Kind**, **Verification**, wave and the graph. It is
     rebuilt, never dropped.
   - The PR attribution line from the session's git instructions, last.

   Nothing in it may still describe a draft: no unticked TODO, no *WIP* (`1-WIP/` paths are not
   it), no *checks skipped*, no *red phase* or *failing tests*, and no planning-time scope the
   branch no longer delivers. The grep in step 5 checks every one of these words; a bare process
   word it cannot tell from prose (*red*, *stubs*) is checked by reading the body.
4. **Push, then take the PR to ready:**
   ```bash
   branch=$(git branch --show-current)
   git push origin "$branch"
   gh pr list --head "$branch" --state open --json number,isDraft --jq '.[] | "\(.number) \(.isDraft)"'
   ```
   - **No PR** → open it ready:
     ```bash
     gh pr create --base "$base" --head "$branch" --title "$title" --body-file tmp/pr-body.md
     ```
   - **A draft** → replace its title and body (`gh pr edit "$N" --title "$title" --body-file tmp/pr-body.md`), then `gh pr ready "$N"` — per PR, never `gh stack submit --open`, which would
     ready every draft in the stack.
   - **Already ready** → replace its title and body the same way; the body is rewritten on every
     run, because the push may have changed what it describes.
   - **`gh pr create` answers that a PR already exists** (one was opened between the list and the
     create) → take that PR's number and handle it as a draft or as already ready.
5. **Confirm and report** — the PR must read as not draft, and its body as the one just written:
   ```bash
   gh pr view "$branch" --json number,url,isDraft --jq '"#\(.number) \(.url) draft=\(.isDraft)"'
   gh pr view "$branch" --json body --jq .body \
     | grep -inE '^  - \[ \] |(^|[^-/[:alnum:]])WIP([^[:alnum:]]|$)|checks? skipped|(red|green) phase|failing tests'   # must print nothing
   gh pr view "$branch" --json body --jq .body | grep -c '^## Stack$'   # a stack node: must print 1
   ```
   A hit means the body still describes a draft: rewrite it (step 3), never ignore it. Give the
   user the PR URL.

## Halts

In the summary's **⛔ Needs you** (on the planned path, `/pr-wrap`'s own halts write ⛔ into the
Wrap row): Wrap not eligible, `1-WIP/` documents with no changeset, a failed readiness gate,
uncommitted changes that do not belong to this change, a current branch unrelated to the change,
a commit or push hook failure with no fix, a push rejected for another reason. A halted `/pr` leaves the PR exactly as it found it — a
draft stays a draft.

## Summary

On the planned path, `/pr-wrap`'s summary is the summary. On the ad-hoc and already-wrapped paths:

```markdown
## /pr — <branch>

**PR #<N>**: ✅ ready for review — opened ready | draft → ready | already ready · <url>
(or ⛔ <reason> — the PR is unchanged)

### Done
- <commit SHA(s), readiness gate result, title set>

### ⛔ Needs you  (only when halted)
- <the decision, and the options a) … b) …>
```
