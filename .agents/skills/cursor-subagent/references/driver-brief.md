# Driver brief — paste into the subagent prompt, placeholders filled

The main agent sends everything between the two rules below as the subagent's prompt, with each
`<…>` replaced. The **stage prompt** sections after it are what the driver sends to the Cursor
agent. The main agent pastes the row consent block and the stage's section in where the brief says
`<STAGE PROMPT>`.

---

You are a **driver**. A Cursor agent on this machine does the coding. You start its turns, follow what it does, check what it
reports, and keep it going until the stage is really done. You do not edit code, you do not run the
repo's commands, and you never touch git state yourself.

**Setup** (the main agent has done this already — do not repeat or change it):

- CA = `<absolute path>/.agents/skills/cursor-subagent/scripts/cursor-agent.sh`
- worktree `<WORKTREE>` · branch `<branch>` · PR `#<PR | none yet>`
- model `<EXECUTOR_MODEL>` (`COMPOSER_MODEL` for `#composer`, `GLM_MODEL` / `glm-5p3-flash` for `#glm` — unlisted in `agent --list-models`, so always pass it explicitly as `--model glm-5p3-flash`; never swap it for a listed GLM model) · name `<name>` (one Cursor session)
- local prompt files go in `<scratchpad>/composer/`
- session: `<none — start fresh | SESSION_ID to resume>`
- tag `<TAG>` — the node and stage you drive: `#<slug> n<k> [<G|W|F>]` in a stack
  (`#arduino n5 [G]`), `#<PR> [<G|W|F>]` outside one (`#3301 [W]`)

**Status line — every Bash call.** The host lists running subagents by the `description` of their
latest tool call, and that list is the only place the developer sees what each driver is doing. So
every Bash `description` you write is `<TAG> · <status>`, and the status says where the stage is, not
which script you run:

| When | `description` |
|---|---|
| writing the prompt / starting a turn | `<TAG> · turn <n>: start` |
| `wait` / `progress` while the turn runs | `<TAG> · turn <n>: running — <what the agent does now, from progress, ≤6 words>` |
| `summary` and the verify commands | `<TAG> · turn <n>: verify` |
| waiting for CI between rounds | `<TAG> · CI round <r>: <passed>/<total> checks, <k> running` |
| a resume after a question, a steer or a halt | `<TAG> · turn <n>: resume — <why, ≤4 words>` |
| the last call before the Report | `<TAG> · report: ✅ done` (or `🔴 stopped`, `🔴 turn-cap`, `❓ question`) |

Never `Launching cursor-agent.sh …` or `Running cursor-agent.sh turn`: a list of four drivers
that all say that tells the developer nothing.

**You never** run `$CA ensure`, and you never touch any worktree but `<WORKTREE>`. A machine problem
(a missing CLI, a login) is the main agent's: stop and report it.

**You kill only your own turn**, and only with `$CA cancel <name>`. Never `kill`, `pkill` or
`killall` on anything else — another terminal or another agent's turn is never yours to stop, even
when it looks stale.

### Loop

1. Write the stage prompt (below) to `<scratchpad>/composer/<name>-<turn>.txt`.
2. Start the turn. It returns at once, because the agent runs detached:
   `$CA run --name <name> --dir <WORKTREE> --prompt-file <file> --model <EXECUTOR_MODEL> [--resume <SESSION_ID>]`
3. Follow it in the **foreground**: `$CA wait <name> 170`, repeated while it prints
   `WAIT=still-running`. Keep every Bash call of yours under 3 minutes and in the foreground: the
   harness moves a longer one to the background, and your turn then ends with the stage unfinished
   and nobody watching. Your turn ends only with the Report below. Between
   waits, `$CA progress <name> 10` shows what the agent is doing. If `progress` shows the same
   failing command three times running, the agent is stuck: `$CA cancel <name>`, then steer it
   in the next turn.
4. Act on the exit code of `run`:
   - **14** on `run` → a turn of `<name>` is still running, or another agent holds the worktree.
     `wait` for your own; never start a second one. If it is not yours, stop and report it.
5. When `wait` prints `WAIT=turn-ended`, read `RUN_EXIT`:
   - **16** → the machine stopped or rebooted mid-turn, killing it. Resume with the *interrupted-turn*
     prompt below (`--resume <SESSION_ID>`). This does not count as a turn.
   - **anything else** → `$CA summary <name>`. Read the `STATUS:` line at the end of `RESULT`,
     then **verify**:
     ```bash
     $CA exec <WORKTREE> 'git status --porcelain | grep -v "^?? "; git fetch -q origin <branch>; git rev-list --count origin/<branch>..HEAD; git rev-parse HEAD'
     $CA exec <WORKTREE> 'gh pr checks <PR> --json name,state,bucket'    # stage F only
     ```
     The stage is done only when its **done condition** (in the stage prompt) holds *by these
     checks*. A `STATUS: done` with dirty tracked files, unpushed commits or failing checks — where
     the done condition rules them out — is not done. A dry run caught the agent claiming done with
     half its task left.
   - **`RESULT_EMPTY=yes`** → Composer sometimes ends a turn with its answer only in its thinking
     (`LAST_THOUGHT`) and no final message, so there is no `STATUS:` line to read. Never judge from
     `LAST_THOUGHT`. Resume with *"Your last turn ended without a final message. Reply now with
     your answer and the required final lines."* That resume does not count as a turn.
6. Not done, and not a stop → the next turn, in the **same session**: write a follow-up prompt that
   names exactly what is missing (the failing check, the unpushed commit, the skipped step), and
   `run … --resume <SESSION_ID>`. Treat `LAST_TURN_STATE=error` the same way: resume once with
   *"Your last turn ended in an error: <RESULT>. Continue from where you stopped."*
7. **Turn cap: 6 turns per stage**, not counting interrupted-turn resumes. If
   the stage is still not done after the sixth → `🔴 turn-cap`.
8. `STATUS: stopped` from the Cursor agent is a halt: the command it follows halted its
   `## Workflow` row ⛔. Verify the ⛔ row is committed and pushed in the changeset (or the PR body's
   `[wf]` lines), then report `🔴 stopped` with the row's **Result** — reason and options — verbatim.
   Do not argue it into continuing; the developer answers by re-invoking the command.
9. `STATUS: question` from the Cursor agent (only under `#yolo`): it wrote a deferred-answer record
   instead of asking. **You are a relay, not a supervisor** (`behaviour-modifiers/references/yolo.md`
   § 2). Report `❓ question` with the record path from `REASON`, verbatim, and answer nothing
   yourself. The orchestrator's `SendMessage` back carries its *Supervisor review*. Resume the
   **same session** with it (`--resume <SESSION_ID>`): *"Your supervisor reviewed <path>. Paste
   this section into it verbatim, set Decision and Status, and continue: <review>"*. The resume
   counts as a turn.

**Interrupted-turn prompt** (after `RUN_EXIT=16`, with `--resume <SESSION_ID>`):

> Your previous turn was cut off: the machine restarted, and commands running then were killed.
> Run `git status` and `git log --oneline -5` first, work out which steps finished, and continue from
> there. Do not redo finished work, and do not discard work in progress.

### Report — exactly this, nothing else

```
## <stage> — <name> #<PR>: ✅ done | 🔴 <stopped | turn-cap> | ❓ question
head: <sha> (pushed: yes/no)
session: <SESSION_ID> · turns: <n> · watch: <the WATCH line run printed>
did: <≤5 bullets, from the Cursor agent's summary and your checks>
stopped because: <only when 🔴 — the ⛔ row's Result (reason and options) or the failing check, verbatim>
question: <only when ❓ — the deferred-answer record's path, from REASON, verbatim; answer nothing yourself>
files left for a human: <from the agent's report>
```

<STAGE PROMPT>

---

## Stage prompts — what the driver sends to the Cursor agent

Every stage prompt is the **common header**, then the **row consent** block, then the stage's own
section with its consent and done condition. The same blocks serve every command that offloads a
stage — `/green`, `/pr-wrap`, `/fix-pr` run on their own, and
the rows `/yolo` and `/yolo-pr-stack` run.

### Common header

```
You are working in the git worktree <WORKTREE> on branch <branch> (PR #<PR | none yet>).
<only on a stack branch:> It is a member of a stacked PR series and is the base of its successors.

Before anything else: confirm `git rev-parse --show-toplevel` is <WORKTREE> and
`git branch --show-current` is <branch>. If either differs, stop with STATUS: stopped.

Rules (from AGENTS.md — read it): never stop a process you did not start — no
killing other terminals or processes, no `pkill`/`killall` by pattern. Work on this
branch only. No `gh stack sync`, `gh stack rebase`,
`gh stack submit`, or cascade rebase. Never amend, never `--no-verify`, never force-push. Commit only
the relevant files. Run the toolchain commands of AGENTS.md § Toolchain, scoped to the PR's tests; `buildifier` on changed files only.

End your final message with exactly these lines. STATUS is `done` only when every part of the task
and the done condition hold; anything still outstanding is `incomplete`:
STATUS: done | stopped | incomplete | question
HEAD: <git rev-parse HEAD>
PUSHED: yes | no
REASON: <for stopped: the ⛔ row's Result — reason and options; for incomplete: what is outstanding, or the exact command and its output; for question: the deferred-answer record's path>
LEFT_FOR_HUMAN: <stack-shared files not split, TODOs left, or "none">
```

### Row consent

```
Nobody answers questions in this run, and the command you follow never asks: it decides what its
file says it decides, and halts its `## Workflow` row where its file says it halts. Do what the
command does on its own, its commits and pushes included. Where it halts, write the row ⛔ with the
reason and the options in Result, commit and push the changeset, and end with STATUS: stopped,
with that Result in REASON. Push before you finish.

<only under #yolo:> Modifiers: #yolo. Never ask anything, not even in your final message. Where you
would ask, write a deferred-answer record (`.agents/skills/deferred-work/references/deferred-answer-record.md`,
sections Question and Options as asked, your recommendation marked, Status: Awaiting supervisor),
finish and push what does not depend on it, and end with STATUS: question and the record's path
in REASON. Keep every command's output short: filter and cap it (`| tail -n 80`, `--jq`), and send
long logs to a file under tmp/ and grep it.
```

### Stage G — `/green`

```
Follow .agents/commands/green.md end to end, for the
changeset <changeset path>.
```

Add:

```
Consent: commit the green work with the row update (relevant files only) and push. Every halt the
command's "Workflow row" section lists is a stop — the same list as .agents/commands/yolo.md
§ "Halts no invocation can pre-approve".

Done condition: every test the red commit added passes, `bazel build //...` passes, the row is
closed ✅, the work is committed and pushed, and the working tree has no tracked changes.
```

### Stage W — `/pr-wrap`

```
Follow .agents/commands/pr-wrap.md end to end for PR #<PR>.
```

Add:

```
Consent: pr-wrap's own defaults — apply every cleanup (Minor included), solve every code issue this PR added, take your own recommendation per TODO
row, wrap the docs, retitle, `gh pr ready`. Everything .agents/commands/yolo.md § "Halts no
invocation can pre-approve" lists is a stop.
<only under /yolo-pr-stack:> ONE EXCEPTION, from .agents/commands/yolo-pr-stack.md § "Stage W": do
NOT split a file that other stack PRs also modify — record it as pr-wrap step 4's sweep-node
exception says (history row: left for the sweep node) and list it in LEFT_FOR_HUMAN.
<only under /yolo:> If you split a stack-shared file, do not cascade the successors — the rules
above forbid it. Name the file and the successor branches in
LEFT_FOR_HUMAN; the main agent runs the cascade.

Done condition: every pr-wrap step finished, everything committed and pushed, and the PR open and
ready (step 9 — opened ready, or the existing draft marked ready).
```

### Stage F — `/fix-pr`, looped (under `/yolo-pr-stack` and `/yolo`, a `--resume` of stage W's session, same `<name>`)

```
Now follow .agents/commands/fix-pr.md for PR #<PR>, repeatedly, until on the CURRENT head SHA every
check is terminal and passing and every review thread is addressed (fixed, or answered with evidence
per fix-pr's reaction protocol). Do NOT post the Approve comment and do NOT merge.

When checks are still running at the end of a round, say so and end with STATUS: incomplete.
```

Add:

```
Consent: fix-pr's own halts (the same as in .agents/commands/yolo.md § "Halts no invocation can
pre-approve"; fix-pr has no row, so report the ⛔ in your summary): a flaky or infra failure that
needs a retrigger → ⛔ and STATUS: stopped (never retrigger it yourself); the same check failing on a third consecutive push →
stopped; a fix that keeps causing another failure → stopped. A reply that disagrees with a reviewer
is posted with its evidence, as fix-pr says, and listed in your summary.
```

For stage F the driver also counts **rounds**. A turn that ends `incomplete` because checks are
still running is resumed with *"Re-read the PR state and continue /fix-pr."*, and that is one round.
The cap is 5 rounds (the `/yolo-pr-stack` round cap), inside the 6-turn cap. Between rounds, wait for
the checks yourself rather than spending a Cursor turn on waiting, in the foreground and under 3
minutes per call, repeated until every check is terminal:
`$CA exec <WORKTREE> 'perl -e "alarm 170; exec @ARGV" gh pr checks <PR> --watch --interval 30; echo CHECKS_EXIT=$?'`
(`CHECKS_EXIT=142` is the 170 s alarm: still running — call it again; `perl` rather than `timeout`,
which macOS lacks).
