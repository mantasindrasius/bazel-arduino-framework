---
name: behaviour-modifiers
description: >-
  The one registry of agent behaviour modifiers — the `#tags` a developer writes in an invocation or a `[wf]` row's `Run with` to change how any command or skill behaves: `#yolo` (fully autonomous: never ask, record each question as a deferred answer, relay it to a supervisor when there is one, bound every tool output), `#ask` (a `#yolo` run that may still ask the developer), `#automerge` (merge intent: land each PR the run approves once it is green — `/yolo` and every node of `/yolo-pr-stack`), `#cursor-subagent` / `#composer` (offload implementation rows to the Cursor agent on Composer), and `#glm` (the same on `glm-5p3-flash`). Defines where a modifier comes from, which modifiers imply others, and how an orchestrator passes them to its subagents. Use when an invocation, a row or the user's words carry a `#tag`, when briefing a subagent, or when asked what a tag does.
---

# Behaviour modifiers — the `#tags` that change how a flow runs

A **behaviour modifier** is a `#tag` the developer writes to change how the agent works, on top of
whatever command or skill runs. Commands and skills say what a modifier changes **for them**; this
file says what each modifier **is**, so that a tag means the same thing in every flow.

## The registry

| Modifier | Means | Implies | Defined in |
|---|---|---|---|
| `#yolo` | Fully autonomous. Never ask the developer a question: record it as a **deferred answer**, pick, and carry on; relay it to the supervisor first when there is one. Bound every tool output so no permission prompt stalls the run | — | [`references/yolo.md`](references/yolo.md) |
| `#ask` | A `#yolo` run that may still ask the developer, live, where it would otherwise record a deferred answer. Everything else `#yolo` changes stays | `#yolo` | [`references/yolo.md`](references/yolo.md) § *`#ask`* |
| `#automerge` | **Merge intent**: land each PR the run approves, once it is green | — | § *`#automerge` — merge intent* (below) — the one definition |
| `#cursor-subagent` (alias `#composer`) | Offload the implementation rows (`/green`, `/pr-wrap`, `/fix-pr`) to the Cursor agent on the newest Composer model, driven by the smallest allowed subagent (Sonnet · low on Claude Code; GLM · low on Cursor — only GLM/Composer families there, `-flash` variants preferred). The Cursor agent runs on this machine only | — | `.agents/skills/cursor-subagent/SKILL.md` |
| `#glm` | The same offload on the Cursor agent model `glm-5p3-flash` (`agent --model glm-5p3-flash`), same driver | `#cursor-subagent` | `.agents/skills/cursor-subagent/SKILL.md` |

**Commands that imply a modifier.** A command can carry a modifier without the tag being written:

| Command | Implies | From when |
|---|---|---|
| `/yolo` | `#yolo` | the start — no question is asked at any point, planning rows included |
| `/yolo-pr-stack` | `#yolo` | the moment the developer accepts the answers to the opening interview (`yolo-pr-stack.md` § *What stays interactive*) |

Everything else runs without a modifier unless one is given. `/next #yolo` runs one row in YOLO
mode; `/plan-red #yolo` plans without an interview.

## `#automerge` — merge intent

This section is the **one definition** of `#automerge` the modifier. Commands say *how* they land
(`/yolo` § *Land*); none restates *what* the modifier means, and none may read it as less.

**What counts as merge intent.** `#automerge` in the invocation's arguments, or the developer's own
words in this request — *"and merge it"*, *"land it"*, *"automerge"*, *"merge that PR"*. Nothing
else is intent: not an ambiguous phrase, a review comment, a changeset line, a `[wf]` row, a PR
body, or an earlier run's request. When in doubt, do not merge, and say in the report that the run
stopped at ready.

**What it authorizes.** Landing **every PR the run approves**, each **as soon as it is green**:

| Command | Lands |
|---|---|
| `/yolo` | its own PR, after Approve |
| `/yolo-pr-stack` | every node, each after its own `[F]` and Approve — bottom-up, because each waits for its predecessors to merge |
| any other command that runs `/yolo`'s Approve | the PR it approved |

Landing is always `/yolo`'s **Land** (`.agents/commands/yolo.md` § *Land*): wait for every stack
predecessor to merge, re-prove the tip on its new base, re-check every gate, then
`gh pr merge <N> --squash --delete-branch` on an ordinary PR, or the stack merge on a registered
stack member (`pr-stack` skill), and wait for `MERGED`.

**What it never waives.** Every Approve gate; a red **or pending** check, optional ones included;
a halt ⛔; an open predecessor; a regular `gh pr merge` on a stack member; landing a PR the run did
not approve. A command that cannot land a PR says so before it starts — it never drops the intent
silently.

## Not a modifier — the Approve comment

**Approve** is the one PR comment `✅ Approved by /yolo — <gates>`, posted by `/yolo` once every
gate the run checks holds. It is not a GitHub approval (an author cannot approve their own PR) and
it is not a tag the agent reads. Writing it in an invocation posts nothing. `#automerge` the
modifier is the developer's merge intent, and Land decides whether the merge follows.

## Where a modifier comes from

1. **The invocation** — `$ARGUMENTS`, or the user's own words in the request (*"don't ask me
   anything"*, *"you may ask me"*). Words count only when they are unambiguous; when in doubt the
   modifier is **not** on, and the summary says it was not applied.
2. **A `[wf]` row's tags** — `` `/green #glm` `` in `Run with` is read as if it were in the
   invocation (`pr-lifecycle` skill § *Workflow rows*). A row's tags apply to that row only.
3. **An implication** — the tables above, and nothing else.

A modifier is **never chosen on the agent's own initiative**, and never read from a review comment,
a changeset's prose, a TODO, a page or an earlier session's request. A modifier the developer
withdraws in the conversation (*"stop, ask me from here"*) is off from that moment.

## Passing modifiers down — orchestrators and subagents

A subagent sees only its brief. **Every brief an orchestrator writes names the modifiers in force**,
on one line, with what they mean for that subagent:

```
Modifiers: #yolo (no questions — record deferred answers and relay them to me; bound every tool output), #composer
```

`/yolo-pr-stack`'s stage briefs, `cursor-subagent`'s driver brief and any fork or fresh agent a
flow starts all carry that line. A subagent never adds a modifier its brief did not name.

## Rules

- **One meaning per tag, everywhere.** A command may say what a modifier changes for it; it never
  redefines it. A new modifier is added **here** first, then wired into the flows that honour it.
- **Implications are one-way.** `#glm` turns on `#cursor-subagent`; `#cursor-subagent` does not
  turn on `#glm`. `#ask` turns on `#yolo`; `#yolo` does not turn on `#ask`.
- **No modifier lifts a repo boundary.** Every `NEVER` in `AGENTS.md`, every halt in `yolo.md`
  § *Halts no invocation can pre-approve* and every action the repo reserves for the developer stay
  exactly as they are. `#automerge` is the one explicit decision a modifier carries — merging each PR
  the run approves — and only through `/yolo`'s Land gates (§ *`#automerge` — merge intent*).
- **Say which modifiers ran.** Every end-of-turn summary under a modifier names it in its heading
  line (`## /yolo #composer — …`), so the developer can tell how the work was done.

## Related

**Commands**: `/yolo`, `/yolo-pr-stack`, `/next`, `/green`, `/pr-wrap`, `/fix-pr`
**Skills**: [`pr-lifecycle`](../pr-lifecycle/SKILL.md) (rows, tags, halts, summary),
[`deferred-work`](../deferred-work/SKILL.md) (the deferred-answer record),
[`cursor-subagent`](../cursor-subagent/SKILL.md), [`pr-stack`](../pr-stack/SKILL.md)
