---
description: /plan-pr-stack with an implementation pipeline bolted onto pass 2 - as soon as a node's planning rows are closed and its green-wave needs are met, give it an ephemeral worktree and run that node's changeset [wf] rows in order (what /yolo does for one branch), each stage in its own subagent sized to the node, then Approve, and remove the worktree when the PR is green. When the pipelines drain, the TODOs and code issues the stack left open are shown to the developer in one gate: continue (add a node) or defer, per record. Planning opens with one interview (requirements, kinds, decomposition, and every later question it can foresee); once the developer accepts its answers the run is under #yolo - no further question, each one recorded as a deferred answer, a stage's question relayed to the orchestrator, which answers or refines it. Pointed at a stack that is already partly done, it **resumes**: each node's stage is its next [wf] row, checked against git, GitHub and CI. With automerge in the request (merge intent) each node lands through the stack merge as soon as it is green and its predecessors have merged; without it the stack lands through /merge-pr-stack. Every subagent is started with an explicit model **and** effort taken from the changeset's complexity score, and the orchestrator tells the user which and why before each one starts
---
## YOLO PR Stack — `/plan-pr-stack`, and every ready node implemented while pass 2 keeps going

`/yolo-pr-stack` is `/plan-pr-stack` with one extra mode in **pass 2**. Run
`.agents/commands/plan-pr-stack.md` end to end — interview, decomposition question, pass 1, pass 2
with its per-PR guardrail verification, the completion gate — and add the **pipeline** below at the
two points named in *Hooks into pass 2*. Nothing in `/plan-pr-stack` is skipped, shortened or
relaxed. The pipeline only runs the rows each node's changeset already lists after its planning
rows.

**Each node's changeset decides what runs on it.** Its `[wf]` rows
(`.agents/skills/pr-lifecycle/SKILL.md`) list the node's rows; `/plan-pr-stack` closes
the planning ones, and the pipeline runs every row after them, in order, exactly as `/yolo`
(`.agents/commands/yolo.md`) would on that branch — re-grepping the rows before every row, then
the post-wrap `/fix-pr` and `/yolo`'s **Approve**. With merge intent (`#automerge` in the
request, or the developer's words) it then runs `/yolo`'s **Land** on that node — the stack merge, this PR
only, once its predecessors have merged (*Landing*, below); without it, the stack lands later through
`/merge-pr-stack`. It
is run **row by row, one subagent per stage**, rather than as one
`/yolo` subagent per node, because the sizing rubric below gives the green row and the wrap row
different models and lets the post-wrap `/fix-pr` inherit the wrap agent's context — one `/yolo` agent would
run every row on a single model.

```
pass 2 closes PRₖ's planning rows (commit 2 pushed) → moves on to PRₖ₊₁
        └─ PRₖ ready? ──► ephemeral worktree ──► [G] Green row ──► [W] Wrap row ──► [F] post-wrap: /fix-pr · Approve ──► worktree removed
                                                   [G] and [W]+[F] = background subagents; [F] continues [W]'s agent, model sized to the node
```

```
pipelines drain → cascade → collect the stack's open TODOs + code issues → open-records gate
                                                                   └─ records still open ──► ⛔ halt: continue the stack | defer, per record
                                          → stack reported ready; landing is /merge-pr-stack (stack merge)
```

The orchestrator is the session running pass 2. It owns the worktrees, picks each subagent's model,
starts the next stage when the previous one reports, runs the planning interview, and is the
**supervisor** of every stage. Subagents cannot ask the user anything, and under the step contract
no row's command asks. A row that needs the developer's word **halts** ⛔ (the `pr-lifecycle` skill
§ *Halts*), the subagent reports 🔴, and that node stops. A row with a question ends its stage with
`❓ question`, and the orchestrator answers it (*Questions from a stage*).

## Resume mode — a stack that is already partly done

Run this command at a stack that already exists — the user gives a PR in the
stack, the stack slug, or says "resume" while a stack branch is checked out — and it does **not**
re-plan. It reads where every node actually stands and starts each node at the first stage it has not
finished. Nothing that is already done is redone, and nothing is trusted that cannot be seen.

**Evidence, not memory.** A ledger file in the scratchpad is a *hint* at what happened; git, GitHub and
CI are the truth. If they disagree, the evidence wins and the final report names the disagreement.

### Step R1 — locate the stack and its edges

`gh stack view` for topology; each node's changeset
`### Green wave` for dependencies (the same source Dispatch uses); the changeset at each branch head
(`git show origin/pr-<k>-<slug>:<path>`, or the wrapped docs if it is already gone from `docs/1-WIP/`),
and its `[wf]` rows. A branch with no registered stack is not a stack: stop and say so.

### Step R2 — derive each node's status

Read-only, from the orchestrator, one node at a time. **The node's `[wf]` rows name its stage**:
the next row, by the `pr-lifecycle` skill's next-row grep — **after setting aside any row after
Wrap** (PR, Checks and threads, Approve, Land) that a node planned under the old workflow still
carries, open or not. Those are not stages; a node whose rows up to Wrap are done is post-wrap and
the table below reads it from GitHub. Being read-only, R2 only sets them aside, and a node whose PR body still
carries one is **never `done`**: it is `F`, so its `[F]` runs `/fix-pr`, which deletes the rows (step
contract, step 2 *Rows after Wrap*). The evidence then confirms it, and where the two disagree the
evidence wins. **First row that matches wins:**

| Evidence on the node | Status | Starts at |
|---|---|---|
| PR merged | `landed` | nothing — counts as delivered. If a successor is still based on its branch, say `/repoint` or `/fix-pr-stack` is needed; this command does not do it |
| A row is ⛔ | `halted:<row>` | nothing, unless this invocation carries the developer's answer to that halt — then that row's stage |
| Every `[wf]` row ✅ / ➖ (changeset wrapped from `docs/1-WIP/`), no legacy row after Wrap left in the PR body, PR ready, every check terminal-green and every thread addressed **on the current head SHA**, the Approve comment standing on the head | `done` | nothing |
| Every row is done (Wrap ✅, PR ready) but a legacy row after Wrap is still in the PR body, a check is red or running, a thread is open, or no Approve comment stands on the head — post-wrap state, read from GitHub | `F` | `[F]` |
| First open row is the Wrap row; the Green row is ✅ and its commits are pushed | `W` | `[W]` |
| First open row is the Green row; commits exist after the red commit, tests **still red** | `G:resume` | `[G]`, told what exists |
| First open row is the Green row; nothing after the red commit | `G` | `[G]` |
| First open row is a planning row (Plan, Red), its PR exists | `plan:pass2` | pass 2 for this node (6a–6g) |
| No branch or PR yet | `plan:pass1` | `/plan-pr-stack` from the step that creates it |

**The Green row** is the row that implements the node — *Green* or *Implement* in the presets,
whatever its command (`/green`). A changeset with no `[wf]` rows is backfilled by the node's first row command
(step contract, step 2); the orchestrator derives the stage from the evidence alone and says so.

**"Tests green" comes from CI first.** A terminal-green test check on the head SHA is the evidence, and
it costs nothing. With no usable CI result (no run on that SHA, still running, only lint ran), probe
instead: create the node's ephemeral worktree (pipeline step 0) and run the commands in its changeset's
`## Verification` (`bazel test` on the touched targets, `tests/run_examples.sh <example>`). Keep that worktree if the node goes on to `[G]` or `[W]`;
remove it if the node turns out `done`. A node whose Green row reads ✅ but whose tests are red on the
head is `G:resume` — the evidence wins, and the report names the disagreement. A node with **commits
after the red commit but no CI and no probe result** is `G:resume`, never `W` — a green row that
finds nothing red halts, so a wrong `W` is cheaper than a wrong `G`, and a wrong guess in either
direction is not acceptable; probe.

A branch **pinned** by another worktree is `stopped:0` (somebody is working on it), exactly as in step 0.

### Step R3 — show the table, then dispatch

Print one table: node, PR, status, the evidence that decided it (a SHA, a check name, a thread count),
the complexity score, and the stage it starts at. Then run Dispatch as normal, with these changes:

- A node's **ledger row begins at its derived stage**, not at `queued`. `G:resume`, `W` and `F` rows
  start at that stage's subagent; a node ahead of the others never waits for them.
- A dependency counts as **delivered** when its Green row is ✅ — status `W`, `F`, `done` or `landed`.
- Each stage brief for a resumed node adds the facts the stage needs and says: **re-verify, do not
  redo.** A row that ended with TODOs open resumes at its first open TODO. `G:resume` gets the head SHA, the commits after red and the tests still failing, and builds on
  them. `W` re-runs its own validations rather than trusting that green was proven. An `[F]` with no
  `[W]` agent to continue is a **fresh** agent, sized by `[W]`'s row, that first reads the diff and the
  changeset.
- **Nodes with `plan:` statuses are planned first**, by the orchestrator, because pass 2 is
  bottom-up and runs in the planning worktree. The implementation pipelines of nodes already past
  red start alongside, as in the ordinary command — planning never waits on them and they never wait
  on it.
- The open-records gate lists only records with no recorded decision; a TODO that already carries a
  `defer` consent line is not listed again, and the developer's answers carried by this invocation
  are applied first.
- Where the evidence is ambiguous (a probe that fails to run, a head that moved while reading), that
  node is not started: it goes in the final summary under **⛔ Needs you** with what was read.
  Every other node carries on. Do not stop to confirm the table.

The rest of the command — what the invocation decides, halts, the completion gate, the open-records gate — is
unchanged.

## Sizing every subagent — model and effort, always stated

**Every subagent this command starts gets an explicit `model` and an explicit `effort`.** No stage
runs on a default. The command's own instruction is what authorises passing `effort` on the Agent
call. The one exception is where effort cannot be set — an agent continued with `SendMessage` keeps the
effort it started with, and the Composer model on Cursor has no effort knob — and there the ledger and
the announcement say `inherited` or `n/a`, not nothing.

**Haiku may be set up to `xhigh`.** Effort is how a small node on a small model gets enough depth;
reach for a larger model only after the effort ladder is spent.

**Model families — the developer's constraint (2026-11-10):** on **Cursor, only the GLM and
Composer model families may be used** — never Claude, and no other vendor's family. The rubric's
tier names are family-agnostic sizes; on Cursor they map: **Haiku → Composer**, **Sonnet → GLM**
(the session's own family, passed as `inherit`), **Opus → GLM** (`inherit`). On Claude Code the
rubric's Claude names apply as written. Prefer `-flash` variants wherever a family offers them. Every announcement names the family and version actually used, and the
ledger records it.

**The input is the changeset's `**Complexity**: N/5` header line** (scored at planning, see
`.agents/skills/pr-lifecycle/references/changeset.md` § Header Metadata, re-scored in the red commit). A changeset without one is scored
now from that rubric and the announcement says so. The orchestrator may move **one row** off the score
when the red commit contradicts it (far more failing tests, or more files, than planned) — never
silently, and never more than one row.

Which column a row takes follows its place in the node's table: the **Green row** is `[G]`, the
**Wrap row** is `[W]`, and the post-wrap procedures — `/fix-pr` and `/yolo`'s Approve — are `[F]`;
they are not rows. A row the developer added is sized by its neighbours, and since Wrap is the last
row, it takes `[G]`'s.

| Complexity | `[G]` the Green row | `[W]` the Wrap row |
|---|---|---|
| **1** | Haiku · low | Sonnet · low |
| **2** | Haiku · medium | Sonnet · low |
| **3** | Haiku · high | Sonnet · medium |
| **4** | Haiku · xhigh | Opus · low |
| **5** | Sonnet · medium | Opus · medium |

- **`[G]` retry.** A stage that returns 🔴 because the model was out of its depth may be retried
  **once, one row up** (score 1 → 2 … 4 → Sonnet · medium). Sonnet · medium is the ceiling
  (on Cursor: the GLM tier). A node that
  seems to want more has a boundary problem: the stage stops and says so rather than escalating
  silently. Record both attempts.
- **`[W]` raise.** `[W]`'s effective score is the complexity **+1** (cap 5) when `[G]` needed its
  retry, or the code-issue gate found
  added issues. Opus · medium is the ceiling (on Cursor: the GLM tier).
- **`[F]` continues `[W]`'s agent**, so it keeps `[W]`'s model and effort. A fresh `[F]` (the original
  is gone — context exhausted, restart, or a reopened layer) uses `[W]`'s row for the node.
- **Cursor agent offload (`#cursor-subagent`, `#glm`) driver:** the smallest allowed subagent for the
  harness — Sonnet · low on Claude Code; GLM · low on Cursor (`-flash` variants preferred) — passed explicitly. The Cursor agent
  runs `#composer` → `COMPOSER_MODEL`, `#glm` → `glm-5p3-flash`, effort `n/a`.

### Announce the choice — every time a subagent starts

Before each Agent call, in the orchestrator's own text, **one line to the user** saying what was chosen
and why. One line per subagent, never batched, never skipped because several nodes dispatch at once.
It names the node, the stage, the model · effort, and the **reason** — the complexity score and the
signals behind it:

```
▶ n3 #2402 [G] row 3 /green → haiku · xhigh — complexity 4/5 (two rule files, a toolchain schema change); first attempt
▶ n1 #2401 [W] row 4 /pr-wrap → sonnet · medium — complexity 2/5 raised by 1: [G] needed its retry
↗ n3 #2402 [G] retry → sonnet · medium — haiku · xhigh stopped 🔴 out of its depth on the sysroot seam
▶ n3 #2402 [F] /fix-pr + Approve → continues [W]'s agent (sonnet · medium, effort inherited) — round 1
▶ n5 #2406 [G] row 3 /green → haiku · high — complexity 3/5 moved up one row: red commit has 14 failing tests, plan said 6
▶ n2 #2404 [W] row 4 /pr-wrap → sonnet · low — complexity 1/5; resuming at W, evidence: CI green on 3fa9c1e
```

The same model, effort and reason go in the ledger row. A user who disagrees can say so on the spot;
the next start uses their answer.

**Tag the subagent with the same node and stage.** Several stacks and stages run at once, and the
host lists running subagents only by their type and their latest tool call. So every stage
subagent's Agent `description` starts with `#<slug> n<k> [<G|W|F>]`, and its brief carries that tag
— for a `cursor-subagent` driver, the brief's `<TAG>`, which makes each of its Bash `description`s
read `#arduino n5 [G] · turn 2: running — fixing board_gen`. A stage brief written without a driver
says the same: every Bash `description` begins with the tag and a status. Continuing `[W]`'s agent
into `[F]` gives it the `[F]` tag in the `SendMessage`.

## What stays interactive — one interview, then `#yolo`

The planning interview is the user's input, and it is the **only** time this command asks. Ask
**ahead**: the interview covers `/plan-pr-stack` Step 1 (requirements, the kind per slice, the
decomposition question with the concurrency cap and the Cursor host) **and every question
the run can foresee** asking later. That means a ground-softening change you would propose, a
routing that departs from the kind matrix, any slice that can only reach V4 verification (its
consent cannot be deferred), naming the user sees, an API shape between nodes, and which of two
behaviours wins (`behaviour-modifiers/references/yolo.md` § 1, *Ask everything you can ahead of
time*).

**Close the interview by asking for acceptance.** Show the settled answers in one block, one line
per decision, and ask the developer to accept or correct them. That is the last question. From the
moment they accept, the run is under **`#yolo`**:

- No further question to the developer, from the orchestrator or any stage. Each one is a deferred
  answer (`deferred-work` skill, `references/deferred-answer-record.md`).
- The orchestrator's own questions during pass 1, pass 2 and the gate have no
  supervisor. It picks its recommendation and records it.
- A stage's question is relayed to the orchestrator (*Questions from a stage*, below).
- Every tool output is bounded (`behaviour-modifiers/references/yolo.md` § 3), in the orchestrator and in
  every stage.
- Halts that ask for the developer's word stay halts: a deferral of planned scope, the open-records gate,
  V4 consent the interview did not settle.

With `#ask` in the request, the questions after acceptance go to the developer instead, batched
(`behaviour-modifiers/references/yolo.md` § *`#ask`*).

Each node's guardrail is verified in pass 2's 6e and listed in the final summary under **Decided
without review**. A pipeline starts on a node whose guardrail rows are ✅. A guardrail that would
not hold has already halted that node ⛔.

### Questions from a stage — the orchestrator supervises

A stage that would ask writes the deferred-answer record, finishes and pushes whatever does not
depend on the answer, and reports `❓ question` with the record's path. Its ledger row reads
`<stage>:question`. A `cursor-subagent` driver relays its Cursor agent's question the same way
and never answers it. The orchestrator then:

1. **Reads the record** and decides with what the stage cannot see: the developer's interview
   answers, the other nodes' changesets. It decides **Answered** (one of the stage's
   options) or **Refined** (options rewritten, its own recommendation picked).
2. **Announces it** in one line, like a stage start:
   `❓ n3 #2402 [G] caption-store → refined: c) sidecar file — n5 reads the same store`.
3. **Continues the same agent** with `SendMessage`, carrying the *Supervisor review* section
   verbatim. The stage pastes it into the record, commits it with the work that follows, and carries
   on. The asked and the reviewed versions both stay in the record.
4. When the same question reaches it from **several nodes**, it answers once and sends that answer
   to each of them, each record citing the first.

A question never stops pass 2 or another node. Only the asking node waits, and its dependents wait
as they would for its `[G]`.

## Hooks into pass 2

**Hook 1 — after 6g, once the planning worktree has left PRₖ.** The branch is pinned only while it
is checked out here, so the order is: finish 6g for PRₖ → `git checkout` PRₖ₊₁ (its 6a), or, for the
last node, Step 7's restore of `$ORIGINAL_BRANCH` → *then* run the **dispatch** below. Never create
the worktree for PRₖ while this worktree still has it checked out; `git worktree add` refuses, and
the workaround (`--force`, detaching) is the pinning problem `/plan-pr-stack` Step 4a exists to avoid.

**Hook 2 — whenever a pipeline's `[G]` stage reports green.** That can unblock nodes whose red commit
is already pushed. Run the dispatch again. It also re-runs after every pipeline finishes, to refill
the concurrency cap.

### Dispatch — which nodes start

A node is **ready** when all of these hold:

1. Its planning `[wf]` rows are ✅ and commit 2 is pushed.
2. It has no **started** pipeline: its ledger row is absent, `queued` or `blocked:n<j>`. A row in
   `G`, `W`, `F`, `done` or `stopped` is excluded. (In resume mode a row is created at the node's
   derived stage — see *Step R3*.) `queued` and `blocked` rows are **re-evaluated by
   every dispatch** and move to `G` the moment rules 1 and 3–5 hold, which is how a node waiting for a
   free slot or a resumed blocker ever starts.
3. **Every node it depends on has delivered its Green row.** The dependencies are the edges its
   changeset's `### Green wave` lists under what it waits on, in node numbers — the committed source,
   current after 6g (6f can add or drop one). Branch-line
   neighbours that are not dependencies do not count. A dependency has delivered when its Green row
   is ✅ in its committed changeset with the head pushed. **While any dependency's `[G]` is queued, in progress, or being
   retried, this node waits, even with a free slot and a pushed red commit.** Its worktree is not
   created, and no subagent starts. Wave 1 nodes have no dependencies. `/green` would stop at its
   ancestor-functionality gate (`green.md` 0b) anyway, so an early start is only a wasted worktree.
4. No node it needs is halted (⛔ row, 🔴 report). Mark it **blocked**, not failed, and say which
   node blocks it.
5. The running count is below the **concurrency cap**.

**Concurrency cap: 3**, unless the user set another number in this request. Each worktree holds its own
Bazel output base, and every green PR that lands makes the layers
above it stale (`plan-pr-stack` Step 10). Say the cap in the Step 1 decomposition question so the
user can change it before anything is created — it is part of that interview question. Nodes that are ready beyond the cap queue in
stack order, blockers first.

**Every kind runs the pipeline; its rows say what that means.** A Feature or Bug fix node's Green
row is `/green`, an infra node's is `/green` against its V3 command — whatever the preset wrote and
any override replaced. The row's own command decides
whether it can run, and halts ⛔ when it cannot (nothing red, an ancestor stub); the pipeline does
not second-guess it. Its dependents then wait as `blocked:n<j>`, and the final summary says so.

### Ledger

Keep one file in the scratchpad: `yolo-pr-stack-<slug>.md`, one row per node — branch, PR number,
worktree path, stage (`queued · G · W · F · done · stopped:<stage> · blocked:n<j>`), the
`[wf]` row it is on, the complexity
score, **model · effort used per stage with the reason** (both attempts, when retried), head SHA at the
last report. Update it on every report. It is the orchestrator's memory
across a context reset: after one, re-derive stages from `git worktree list`, the branches' pushed
state, each node's `[wf]` rows and each PR's checks, never restart a node whose row is past `queued`/`blocked`. The ledger is not committed.

## The pipeline, per ready node

### 0 — Ephemeral worktree

```bash
W="$(dirname "$PWD")/yolo-<slug>-n<k>"        # a sibling of the planning worktree
git fetch origin pr-<k>-<slug>
git worktree add "$W" pr-<k>-<slug>            # must succeed: nothing pins the branch
git -C "$W" status --porcelain | grep -v '^?? '   # must be empty
git -C "$W" rev-list --count origin/pr-<k>-<slug>..HEAD   # must be 0
```

If the add is refused because the branch is pinned, **stop that node** and mark it `stopped:0` —
somebody is working on it. Do not `--force` and do not make a second copy.

### Binding a subagent to the worktree

The Agent tool has no working-directory parameter, and `isolation: "worktree"` would cut a fresh
branch, which is the opposite of what is wanted. Bind in the prompt, and say all of this:

- **First action:** `cd <W>` and confirm `git rev-parse --show-toplevel` is `<W>` and
  `git branch --show-current` is `pr-<k>-<slug>`. Stop if either differs.
- Every file path is absolute and under `<W>`. Every Bash call starts with `cd <W> &&`, because the
  shell may not persist. Never touch the planning worktree or any other worktree.
- Work **this branch only**: no `gh stack sync`, no `gh stack rebase`, no `gh stack submit`, no cascade
  rebase. `/pr-stack-rebase` in single mode is the only rebase. Never amend, never `--no-verify`.
- The branch is a stack member and a successor's base: **commit and push** before reporting.
- Run the rows named in the brief **as `/yolo` runs a row** (`.agents/commands/yolo.md` § *The
  loop*, steps 1–4): grep the rows before each row, run its command's file end to
  end with the row's tags, and confirm the row reads ✅ or ➖ in the committed rows (after the wrap,
  in the PR body, or the wrap commit's message until a PR exists, per the skill's step contract
  step 1) before the next. A row that halts ⛔ ends the
  stage. The halts listed in `yolo.md` § *Halts no invocation can pre-approve* apply unchanged.
- **Modifiers: `#yolo`** (plus any the request carries), on its own line in the brief
  (`behaviour-modifiers` skill § *Passing modifiers down*): never ask, record a question as a
  deferred answer and report `❓ question` instead of acting on it, and bound every tool output.
- Report in the format at the end of this file, and nothing else.

Fork-style context is not needed and costs tokens. Use a **fresh** subagent for `[G]` and a **fresh** one for `[W]` (stage `[F]` continues `[W]`'s agent, see below) with the brief
above, the PR number, the changeset path, and the rows to run. Do not paste the whole of this file.

### Stage G — the Green row

Run the node's **Green row** (and any ⬜ row before the Wrap row) in `<W>` — whatever command it
names (`/green`). On a stack branch the
row's command commits and pushes its work. Its halts end the stage: nothing red, a planned-scope
deferral, a stack gate (ancestor functionality, a leak in `origin/<base>..HEAD`, unplanned
deletions), tests or the build still red.

**Model and effort.** From the changeset's complexity score — *Sizing every subagent* above. Pass both
`model` and `effort` on the Agent call and announce the choice first.

### Stage W — the Wrap row

Start only when `[G]` reported ✅ and pushed. Run the node's **Wrap row** (`/pr-wrap`) in `<W>`. Under
the step contract it applies every cleanup, Minor included, solves every code issue this PR added, decides each TODO and lists it in its summary, wraps
the docs, retitles, and marks the draft ready — without asking.


**Model and effort.** `[W]`'s row for the node's complexity, raised by one when the *Sizing* rule says so —
pass both `model` and `effort`, announce first.

### Stage F — post-wrap: `/fix-pr`, then Approve

Start only when `[W]` reported ✅. **Continue `[W]`'s own agent** with `SendMessage` (load it with
`ToolSearch("select:SendMessage")` if its schema is not loaded) — do not spawn a new one. Same context, same conversation: it already
holds the diff, the changeset and every cleanup decision, which is what makes its answers to review
comments accurate, and it is already bound to `<W>`. The message names the procedures and the stop
conditions below. Cursor: resume the same subagent the same way. Run, in `<W>`, the post-wrap `/fix-pr`
(Wrap step 9 already readied the PR; nothing here has a row or a TODO) **repeatedly**, until both
hold on the **current head SHA**:

- every check is terminal and passing, and
- every review thread is addressed — the main (non-nit) comments fixed or answered with evidence, per
  `fix-pr.md`'s reaction protocol.

One `/fix-pr` run already polls running checks and fixes failures as they appear, so the loop is for
what it hands back: a new push that restarts CI, a new comment, a bot re-review. Between rounds the
subagent re-reads the PR state; it does not sleep-poll. Its halts end the loop with a 🔴, and it
**never** retriggers a flaky check unprompted:

- a flaky or infra failure that needs a retrigger → ⛔ naming the retrigger;
- the same check failing on a **third** consecutive push → ⛔;
- a fix for one failure that keeps causing another → ⛔;
- **a round cap of 5.** A fifth round with the PR still not green is a ⛔, not a sixth try.

Then **`/yolo`'s Approve** (`yolo.md` § *Approve*): wait out the checks on the head SHA,
sweep the threads once more, check every gate line, post the Approve comment (`✅ Approved by /yolo — <gates>`; no GitHub approval — an author cannot approve their own PR). A stack
member staying `BLOCKED` until its predecessors land is expected. **Then, with merge intent, `/yolo`'s
Land** (`yolo.md` § *Land*, steps 1–4) for this node only: wait for every predecessor to merge, re-prove
the tip on its new base (`/fix-pr` and Approve again when it moved), re-check every gate, then
the stack merge (`gh stack merge <PR> --yes --squash`, or `merge-async`) and wait for `MERGED`. A registered stack lands only through the stack merge (`pr-stack`
golden rule 3), never through `gh pr merge`, and never past a failing
check — optional (non-required) ones included; `[F]` treats a red optional check as a red check.
Without merge intent there is no Land here.

**Model and effort.** Whatever `[W]`'s agent already runs — a continued agent cannot change either. So `[F]`
has `[W]`'s model and effort, and there is no escalation or de-escalation; the announcement says
`continues [W]'s agent` with those values. A check that keeps failing or a thread arguing a design
point is what the round cap and the halts are for: the stage stops and reports.
If the agent is no longer resumable (context exhausted, harness restarted), start a fresh agent on
`[W]`'s row for the node, with the same brief, announce it, and say so in the ledger.

### Models on Cursor

The Haiku / Sonnet / Opus tables above are the **Claude Code** choice. On **Cursor**, the
family constraint governs (see *Model families*, above): only GLM and Composer may be used. The
default pipeline keeps the size ladder — **Haiku-sized stages run Composer, Sonnet- and
Opus-sized stages run GLM** (`inherit`) — with the rubric's effort levels passed through, so the
complexity score still chooses depth; announce each start with the family, the effort and the
reason. In **cursor agent offload** (`#composer` or `#glm`) every stage's work runs on the chosen executor model regardless of
score (the driver is GLM · low on Cursor), effort `n/a` for the agent itself. Stage **F**
continues `[W]`'s agent, so it keeps whatever `[W]` ran. Binding to the worktree, the stage order
and the halts are identical on both harnesses. Record the family actually used in the ledger as
the model for G, W and F.

### Cursor agent offload (`#cursor-subagent`, `#glm`)

When the user asks for it — `#cursor-subagent` (or `#composer`), `#glm`, or in words ("let Composer
do it", "offload to GLM") — every implementation stage is done by the Cursor agent (`agent -p`),
driven by a Claude Code subagent, through the **`cursor-subagent` skill**
(`.agents/skills/cursor-subagent/SKILL.md`). Read it first. The Cursor agent runs on this machine
only. **Only the implementation rows are offloaded: `[G]` the Green row, `[W]` the Wrap row and
`[F]`'s post-wrap `/fix-pr`.** Planning stays with the orchestrator's own model: the interview, the
decomposition question, pass 1, all of pass 2 (changesets, PRDs, the red commits with their failing
tests, the 6e guardrail verification) and the open-records gate — and so do Approve and Land, as in `/yolo`.
A node reaches the Cursor agent only after its planning rows are ✅, exactly as the default pipeline
starts. The dispatch rules, the ledger and the halts are unchanged: every stage takes the skill's
**row consent**, so a halt comes back as the node's ⛔ row, written, committed and pushed by the
Cursor agent. What changes is who runs each implementation stage:

| | Default | `#composer` or `#glm` |
|---|---|---|
| Step 0 worktree | `git worktree add` beside the planning worktree | the same |
| Who edits code | the stage subagent | the Cursor agent, in the node's worktree |
| Stage subagent | does the stage, model by the rubric | a **driver**: the smallest allowed subagent — Sonnet · low on Claude Code, GLM · low on Cursor (effort passed explicitly), briefed with `cursor-subagent` `references/driver-brief.md` and the stage's prompt from it |
| Model doing the work | the G/W rubric | **`#composer`**: `COMPOSER_MODEL` from `ensure`. **`#glm`**: `glm-5p3-flash`. The rubric does not apply and there is no retry one step up |
| `[F]` continues `[W]` | `SendMessage` to `[W]`'s agent | `SendMessage` to `[W]`'s **driver**, which resumes `[W]`'s **Cursor session** (`--resume <SESSION_ID>`, same name `yolo-<slug>-n<k>-W`) — the same conversation on both sides. `[G]` is its own session, `yolo-<slug>-n<k>-G` |
| Step 3 removal | `git worktree remove` | the same |

**The orchestrator readies the host before the first dispatch**, and says the executor model
(`COMPOSER_MODEL` or `glm-5p3-flash`) in the decomposition question next to the concurrency cap:
`cursor-agent.sh ensure local`, guiding the user through a missing Cursor agent CLI or login
(`cursor-subagent` § *Make the host ready*). The cap still applies: every green PR still makes the
layers above it stale.

**Restarts are the orchestrator's.** A host stop or reboot kills a turn; the driver's next `wait`
reports `RUN_EXIT=16` and it resumes the session itself.

Add per row in the ledger: worktree path, and per stage the run name and Cursor `SESSION_ID`. The
stream lives on the host (`~/.composer-runs/<name>/stream.jsonl`), so after a context reset
`cursor-agent.sh summary local <name>` re-derives a stage's state. A `🔴 stopped` node keeps its
worktree.

### 3 — Green: remove the worktree

The node is done when stage F ends with the green condition above and its Approve comment posted. Then, from the **orchestrator**:

```bash
git -C "$W" status --porcelain | grep -v '^?? '            # must be empty — untracked build artifacts are expected
git -C "$W" rev-list --count origin/pr-<k>-<slug>..HEAD    # must be 0 — nothing unpushed
git worktree remove --force "$W" && git worktree prune
```

If anything is uncommitted or unpushed, do not remove: push it. **Never
delete the branch** — it is the PR, and successors are based on it. Mark the ledger row `done`, then
run the dispatch again.

A **stopped** node keeps its worktree: it holds the diagnosis context, and the developer's answer
to its ⛔ row resumes it there. Say where it is.

## The completion gate, with pipelines running

`/plan-pr-stack` Step 7 restores `$ORIGINAL_BRANCH` as usual — that is Hook 1 for the last node. Step 8
(the cascade `/pr-stack-rebase from #1 to #n`) needs **every stack branch free**, and a running
pipeline pins its own. So:

1. Restore `$ORIGINAL_BRANCH` (Step 7). Report pass 2 as finished **and the pipelines as running**.
2. **Wait for the pipelines to drain** — every ledger row `done`, `stopped` or `blocked`. The
   orchestrator is notified on each background subagent's completion; it does not poll in a loop.
3. Run Step 8's cascade over whatever has no pinned branch. Greens moved the stack, so *"every layer
   already current"* is **not** the expected answer here, and a rebased layer is not a finding to
   alarm on — but a layer whose rebase changes its tests or build state is. Report each layer.
4. A `stopped` node keeps its worktree and therefore its branch pinned: the cascade stops **at that
   layer** and reports it. Do not `--force` around it.
5. **A rebased layer is not done until its new head is green.** Any layer whose head the cascade
   changed — or whose base moved after its own `[F]` finished, because a predecessor pushed during
   `[W]` or `[F]` — is **reopened**: set its ledger status back to `F`, re-create its worktree (step 0), and run
   `[F]` again — `/fix-pr` and Approve, since the force-push dismissed the approval — with a fresh agent on `[W]`'s row for that node (the original one is gone with its worktree), announced like any start, until
   the green condition holds on the new head, then remove the worktree again. Cascade first, then
   reopen, bottom-up, so a layer is not re-run twice. The final report lists every reopened layer.
6. **Open-records gate.** With every layer green, run *The open-records gate*: collect, then show
   the table. The command is not finished until the gate has an answer for every open record; until
   it does, the stack is halted there. A `continue` answer adds nodes, which return to this gate when
   they are green.
7. **Report the stack ready** — landing is *Landing*, below.

## The open-records gate — no new code issue leaves this stack unseen

Planning, implementing and wrapping a stack leaves records behind: `docs/code-issues/` records that
`/pr-wrap` added or reopened, stack-shared files it declined to split (above), and TODOs recorded
under `docs/todo/`. When the pipelines have drained, the orchestrator shows them **whole**, in one
gate, and the developer decides. Nothing here is implemented automatically.

### Collect

From the orchestrator, against the stack's tail, once every ledger row is `done`:

```bash
mb="$(git merge-base origin/main origin/pr-<N>-<slug>)"
git diff --name-only --diff-filter=AM "$mb"..origin/pr-<N>-<slug> -- 'docs/todo/*.md' 'docs/code-issues/*.md'
```

The result is the stack's backlog; put it in the ledger. Records the stack did not touch are out of
scope.

If any node is `stopped`, `blocked` or `halted`, the backlog is incomplete. The stack **halts at the
gate**: end the turn with the summary, and under **⛔ Needs you** the options — a) show the gate with
what exists now, b) wait for the halted nodes. Never show a partial backlog as complete. The answer
arrives as a re-invocation (resume mode).

### The gate — a halt, and the developer decides

Each Wrap row already decided a disposition per TODO and listed it in its summary; this is the one
place the stack's deferrals are shown whole, and the decision that lets a record leave the stack is
the developer's:

```
### Records this stack leaves open
| # | Record file | Kind | Why it was not done | Recommendation |
|---|-------------|------|---------------------|----------------|
| 1 | docs/todo/2026-…-….md | TODO | … | continue the stack / defer |
| 2 | docs/code-issues/2026-…-….md | code issue | … | continue the stack / defer |
```

A non-empty table **halts the stack**: the final summary carries it under **⛔ Needs you**, each row
with two options — **continue** (add a node for it via `/add-to-pr-stack` — plan it as the kind it
really is — and run it through the pipeline, then show the gate again for whatever remains) or
**defer** (record the consent in the record file per `deferred-work`, and leave it) — and the turn
ends. The developer answers by invoking `/yolo-pr-stack` again on the stack with a decision per row;
resume mode applies them. An empty table is stated in one line: *"This stack leaves no open
records."* Never defer on the developer's behalf, and never report the stack finished with the table
unanswered.

## Landing — with merge intent, each node as it goes green

**Merge intent is `#automerge` as the `behaviour-modifiers` skill defines it** (§ *`#automerge` —
merge intent*); for this command it covers every node of the stack. Each node's `[F]`
ends with `/yolo`'s **Land** for that node, bottom-up by construction: Land step 1 waits until every
predecessor has merged, so n1 lands first and each successor follows once GitHub has restacked it.
A node that lands is `landed` in the ledger and its worktree is removed. A merge moves the trunk, so
every open node above it re-proves its tip (Land step 2) before its own merge. Landing never waits
for the open-records gate — it is a halt of its own — but a halted or
blocked node holds every node above it, because they wait for it in Land step 1.

**Without merge intent, this command does not merge:** once the open-records gate has an answer for every
row, report the stack as ready and point at `/merge-pr-stack`, which lands it bottom-up through
the stack merge — the only path a registered stack's PRs accept.

## What invoking `/yolo-pr-stack` decides

For every node's pipeline, on that node's branch only: run its `## Workflow` rows after the planning
rows, unattended, exactly as their commands run under the step contract; then its post-wrap `/fix-pr`; post the Approve comment through
each node's Approve; remove the ephemeral worktree with `git worktree remove --force` once step
3's tracked-changes and unpushed checks pass — the force is for the untracked build artifacts only.
Every halt in `yolo.md` § *Halts no invocation can pre-approve* still halts that node, and a halt
never blocks pass 2 — only the nodes that need the halted one.

Not decided: deferring a record (only the developer's answer to the open-records gate records one)
and adding a node for a record without that answer.

Decided only with merge intent: each node's Land (the stack merge, that PR only, every gate green).

Not decided, so not done: any other merge, `/merge-pr-stack`, `gh stack unstack`, `--force` on a push,
on `git worktree add` or on a rebase (the one exception is `git worktree remove --force` in step 3),
a retrigger of a flaky check, editing another node's branch, and the cascade over pinned branches.

## Subagent report format

```
## <stage> — n<k> #<PR>: ✅ done | 🔴 halted | ❓ question
model: <the family and version that ran this stage, with its effort>
rows: <k step ✅ evidence> · … (as committed in its [wf] lines)
head: <sha> (pushed: yes/no)
did: <≤5 bullets>
decided without review: <each row summary's Decided without review, one line each>
halted because: <only when 🔴 — the ⛔ row, its Result, and the options it lists>
question: <only when ❓ — the deferred-answer record's path; nothing built on it yet>
deferred answers: <every record this stage wrote or updated: path · kind · decision · asker | supervisor>
files left for a human: <stack-shared files not split, TODOs left, anything else>
```

The orchestrator reads only this, so a stage that finishes with "it seems to work" has not finished.

## Final report

The summary from the `pr-lifecycle` skill § *Summary*, for the whole stack: `/plan-pr-stack` Step 9's content
(including every node's guardrail under **Decided without review**), plus every stage report's
**Decided without review** lines, per node, plus the **pipeline table**, one row per node:

```
n1 #2401  ✅ done      G haiku·low  W+F sonnet·low (2 fix rounds)  worktree removed
n2 #2404  ✅ done      G sonnet·low W+F sonnet·med (1 fix round)   worktree removed
n3 #2402  🔴 stopped:F G sonnet·med W+F opus·low  — F: third push failing `bazel test`   worktree kept at <path>
n4 #2403  ⏸ blocked:n3 (needs n3's behaviour)      never started
```

Then **Deferred answers**: one table for the whole run (`behaviour-modifiers/references/yolo.md`
§ 4), the orchestrator's own records and every stage's, each with the stage's pick and the
orchestrator's review. Then every 🔴 with its ⛔ row and options under **⛔ Needs you**, every **blocked** node and what
unblocks it, the stack-shared files `[W]` declined to split, and the cascade verdict per layer. The
**open-records gate**'s table — under **⛔ Needs you** while unanswered, with the developer's answer per row once
given, and the pointer to `/merge-pr-stack` for landing. A node that is not ✅ is stated plainly — no
pipeline is "mostly done".

## Rules

- **Run `/plan-pr-stack` whole.** This command adds a mode; it removes nothing. 6e still verifies
  every node's guardrail, and a pipeline starts only after its node's planning rows are ✅ and
  commit 2 is pushed.
- **Each node's `[wf]` rows are what runs.** Its next row (the skill's grep) is its stage; ⛔ is a
  halted node. Re-grep before every row; a developer edit to the rows is honoured.
- **A worktree is created only after the planning worktree has left that branch** — never before 6g's
  checkout of the next node or Step 7's restore.
- **A node starts only when every dependency's Green row is ✅; one dependency still in `[G]`
  holds it back.** Wave 1 first; later waves as
  their predecessors' `[G]` stage reports, not when their red commit lands.
- **Stages run in row order: G → W → F.** `[G]` and `[W]` are separate fresh subagents; `[F]` **continues
  `[W]`'s agent** rather than starting another. The next stage starts on the previous one's
  report, never in parallel with it. The orchestrator chains them; subagents do not spawn the next.
- **Model and effort by the changeset's complexity score, always both.** On Claude Code `[G]` runs
  Haiku (low → xhigh) up to Sonnet · medium, `[W]` Sonnet · low up to Opus · medium, `[F]` inherits
  `[W]`'s agent. **On Cursor only the GLM and Composer families may be used**: Haiku-sized stages
  run Composer, Sonnet/Opus-sized stages run GLM (`inherit`), efforts unchanged; in **cursor agent offload** (`#cursor-subagent`, `#glm`) every stage's work runs on the
  Cursor agent (`COMPOSER_MODEL` or `glm-5p3-flash`), driven by the smallest allowed subagent (Sonnet · low on Claude Code,
  GLM · low on Cursor). **Announce one line to the user at each subagent start** (node, stage,
  model · effort, why) and record it in the ledger.
- **Resume reads the rows, then the evidence.** A stack that is partly done restarts each node at its first
  unfinished row; nothing done is redone, nothing unseen is trusted, and the status table shows the
  evidence behind every row.
- **Cursor agent offload only on request** — the user's words, `#cursor-subagent`, or `#glm`. The
  orchestrator owns the host (Cursor agent install and login guidance, restarts); drivers
  never start, stop or provision it.
- **Bind by prompt, verify by git.** A subagent confirms its toplevel and branch before writing, and
  the orchestrator confirms the head SHA is pushed before it starts the next stage.
- **Concurrency cap 3** by default, stated at the decomposition question.
- **A halt is local.** It stops that node and blocks only the nodes that need it. It keeps its
  worktree. Pass 2 and every unrelated pipeline carry on.
- **Remove a worktree only when its PR is green and nothing is unpushed.** Never delete a branch.
- **No cascade, no `gh stack sync` / `rebase` from a pipeline worktree**, and no merge
  from anywhere in this command except Land; the Approve comment only through a node's Approve. **`#automerge` in the
  request is merge intent**: each node's `[F]` ends with `/yolo`'s Land (the stack merge, that PR only,
  predecessors merged, every check green). Without it, report the stack as ready and point at
  `/merge-pr-stack`.
- **The open-records gate runs after the pipelines drain.** Open TODOs and code issues halt the stack
  for the developer, and each one is *continue* or *defer* — never silently left, never deferred for
  them.
- **One interview, then `#yolo`.** Ask everything foreseeable up front and close with acceptance.
  After that, every question is a deferred answer, a stage's question is relayed to the
  orchestrator, and both versions are kept in the record.
- Never use `--no-verify`. Never amend.

## Related

**Commands**: `/plan-pr-stack` (the whole of planning and both passes; writes each node's `## Workflow`; scores each changeset's `Complexity`), `/yolo`
(the single-branch runner whose loop, halts and Approve this reuses), `/next`, `/green`,
`/pr-wrap`, `/fix-pr`, `/pr-stack-rebase`, `/add-to-pr-stack`, `/fix-pr-stack`, `/merge-pr-stack`
**References**: `.agents/skills/pr-lifecycle/SKILL.md` (the `[wf]` rows, presets, step contract, halts, summary)
**Skills**: `behaviour-modifiers` (`#yolo`, `#ask`, the relay), `cursor-subagent` (cursor agent offload), `deferred-work` (record formats, the bar for deferring), `pr-stack` (`.agents/skills/pr-stack/SKILL.md`) — § *Delete a temporary worktree as soon as
its branch is pushed*, § *Green waves*
