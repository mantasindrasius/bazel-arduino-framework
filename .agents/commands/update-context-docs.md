---
description: Auto-update feature and development documentation based on current implementation state
---
# Update Context Documentation

**Purpose**: Update the PRD, changeset and feature docs from the current implementation state, test results, and codebase analysis.

**When to use**: After completing a development milestone, before code review, or when documentation needs to reflect current reality.

Docs layout: `AGENTS.md` § Docs layout.

---

## Command Workflow

### 1. Discovery Phase

**Scan for relevant documentation:**
- **CRITICAL**: Check for a PRD FIRST in `docs/1-WIP/PRD-YYYY-MM-DD-*.md`
  - PRD exists: ONLY modify the PRD
  - No PRD: modify the feature doc `docs/features/<feature>.md`
  - **NEVER modify the feature doc if a PRD exists**
- Find the changeset in `docs/1-WIP/YYYY-MM-DD-*.md` and `docs/architecture.md` where it references current work
- Check `README.md` when the user-facing API changed

**Analyze current implementation:**
- Search the codebase for completed work (files, rules, macros, example workspaces)
- Identify passing and failing tests (`bazel test` on the touched targets, `tests/run_examples.sh <example>`)
- Analyze git commits for completed work

### 2. Feature Documentation Update

**CRITICAL DECISION POINT:**

**IF a PRD exists:**
- ✅ **Update ONLY the PRD**
- ❌ **DO NOT modify the feature doc**
- Update the "Affected Features" section to reflect which features are impacted
- Update acceptance criteria within the PRD

**IF NO PRD exists:**
- ✅ **Update the feature doc** `docs/features/<feature>.md`
- Update acceptance criteria checkboxes normally

**Update acceptance criteria checkboxes:**
- **Search pattern**: `- [ ]` (unchecked) or `- [x]` (checked)
- **Verify implementation**: check the feature exists in the codebase
- **Update status**: `- [ ]` → `- [x]` for implemented features
- **Add completion markers**: "✅ Implemented" or "❌ Not Started"

**Update sections (in the PRD OR the feature doc):**
- **Success Criteria**: mark requirements as complete
- **Implementation Phases**: update phase status (Planning/In Progress/Complete)
- **User Stories**: mark acceptance criteria as met based on test results
- **Affected Features** (PRD only): list all feature docs being modified

**Preservation Rule:**
- Feature docs = historical record (DO NOT MODIFY if a PRD exists)
- PRD = current changes (ALWAYS MODIFY when it exists)

**Example transformation:**
```markdown
<!-- BEFORE -->
### Functional Requirements
- [ ] WASI toolchain: `examples/wasi/` builds a hello binary with the archive's clang
- [ ] Sysroot: headers come from the archive, never the host

<!-- AFTER -->
### Functional Requirements
- [x] WASI toolchain: `examples/wasi/` builds a hello binary with the archive's clang ✅
- [x] Sysroot: headers come from the archive, never the host ✅
```

### 3. Changeset Update (`docs/1-WIP/*.md`)

**CRITICAL: Changesets are living documents - always update them during development.**

**Tick the rows' TODOs (in changeset documents):**
- **The only checkboxes in a changeset** are the TODOs nested under its `[wf]` rows
  (`  - [ ]` / `  - [x]`, open or done — no `[~]`); Scope, Milestones and Acceptance Tests sections
  carry none (`.agents/skills/pr-lifecycle/SKILL.md` § *Workflow rows*)
- **Find them**: `grep -E '^(- \[wf |  - \[[ x]\] )' "$cs"`
- **Tick** `[ ]` → `[x]` each TODO the codebase demonstrably completed — a milestone whose files
  exist, an acceptance test that passes — under the row this run serves (under `/green`, the Green
  row). Never tick on intent, never untick, and never change a row's status
- **Mapping to rows**: milestones, Scope deliverables and acceptance tests sit under Green (or the
  kind's implementing row); doc updates and wrap obligations under Wrap

**Example:**
```markdown
<!-- BEFORE -->
- [wf 3] ⏳ `/green` Green — implement until every red test passes ·
  - [ ] Milestone 1: toolchain repository rule in `cc/private/toolchain_repo.bzl`
  - [ ] Acceptance: `//examples/zig:hello_test` passes

<!-- AFTER (file exists, test green) -->
- [wf 3] ⏳ `/green` Green — implement until every red test passes ·
  - [x] Milestone 1: toolchain repository rule in `cc/private/toolchain_repo.bzl`
  - [ ] Acceptance: `//examples/zig:hello_test` passes
```

**Add/Update status sections:**
- **Implementation Status**: current progress, completed and pending tasks
- **Test Results**: pass/fail per target
- **Known Issues**: from build errors, `TODO` comments, failing tests
- **Technical Debt**: code smells, abandoned files

**Update TODO lists:**
- Mark completed tasks as `[x]`
- Add new tasks discovered during analysis
- Re-prioritize based on current needs

### 4. Add Implementation Evidence

**For feature docs:**
- Add links to key implementation files
- Reference the example workspaces and tests that prove the behaviour

**For the changeset:**
- Add file paths for implemented deliverables
- Add test target references with pass/fail status
- Add git commit SHAs for completed work

### 5. Update Technical Debt Sections

**Scan the codebase for:**
- `# TODO` / `# FIXME` comments in Starlark and shell → add to the technical debt list or known issues
- Abandoned files (not referenced by any `BUILD.bazel`, `.bzl` or script) → mark for deletion
- A fallback to the host compiler, host headers or host libc → known issue, ⚠️

A `TODO` left in code that stays open is a deferral: it needs a record in `docs/todo/`
(`deferred-work` skill, `.agents/skills/deferred-work/SKILL.md`).

### 6. Update Test Results

**Extract from test runs:**
- Targets: passed and failed
- Examples: which `tests/run_examples.sh <example>` runs passed

**Add to the changeset:**
```markdown
### 🧪 Test Results
**Last Run**: 2026-01-22
**Status**: ✅ All Passing

- `//examples/zig:hello_test`: ✅
- `tests/run_examples.sh wasi`: ✅
```

---

## Usage

### Interactive Invocation
```bash
/update-context-docs
```

The command will:
1. Ask which doc to update (or detect from current work) — input, asked before any edit
2. Analyze the codebase for implementation evidence
3. Update documentation files
4. Report completion summary, with the changes as a diff — no confirmation step; the diff is the
   record of what was decided, and the developer reverts what they disagree with

### Automated Invocation (in workflows)
```bash
/update-context-docs --auto --doc=2026-01-22-wasi-toolchain
```

---

## Detection Heuristics

### How to find relevant docs:

**From current branch:**
```bash
# Extract the feature from the branch name, e.g. feat/wasi-toolchain → "wasi-toolchain"
FEATURE=$(git branch --show-current | grep -oE 'feat/([^/]+)' | cut -d'/' -f2)

# CRITICAL: check for a PRD FIRST
find docs/1-WIP -iname "PRD-*${FEATURE}*.md"

# Changesets
find docs/1-WIP -iname "*${FEATURE}*.md" ! -iname "PRD-*"

# Only when no PRD was found: the stable feature doc
find docs/features -iname "*${FEATURE}*.md"
```

**From recent commits:**
```bash
git log -10 --name-only --pretty=format:"" | grep -E '^docs/' | sort -u
```
Prefer files under `docs/1-WIP/` over `docs/features/`.

**From current file context:**
- If the user is viewing a PRD, update that PRD
- If the user is viewing a feature doc, CHECK if a PRD exists first
- If a PRD exists: update the PRD, NOT the feature doc
- If the user is viewing an implementation file, find related docs by keyword matching

### How to verify implementation:

**For deliverables:**
```bash
# Check that a file exists
test -f cc/private/toolchain_repo.bzl && echo "✅" || echo "❌"

# Check that a rule or macro exists
grep -q "^toolchain_repo = repository_rule" cc/private/toolchain_repo.bzl && echo "✅" || echo "❌"
```

**For acceptance criteria:**
```bash
# Check that the test passes
bazel test //examples/zig:hello_test 2>&1 | grep -q "PASSED" && echo "✅" || echo "❌"
```

---

## Output Format

### Summary Report (Console)
```
📝 Documentation Update Summary
═══════════════════════════════

📄 PRD: docs/1-WIP/PRD-2026-01-05-wasi-toolchain.md
   ✅ Updated 15 acceptance criteria checkboxes
   ✅ Marked 3 implementation phases as complete
   ✅ Added evidence links to 8 implementation files
   ✅ Updated "Affected Features" section (3 features impacted)
   ℹ️  Feature doc preserved (not modified)

📄 Changeset: docs/1-WIP/2026-01-05-wasi-toolchain.md
   ✅ Ticked 12 row TODOs
   ✅ Added test results section
   ✅ Added 2 known issues to technical debt

📊 Implementation Evidence:
   - Files created: 8
   - Targets passing: 10/10

⚠️  Warnings:
   - 3 TODO comments have no record in docs/todo/
   - 1 abandoned file should be deleted

✅ Documentation is now up-to-date with codebase reality!
```

---

## Implementation Checklist

When running this command, verify:

- [ ] **CRITICAL**: Checked for a PRD FIRST
- [ ] **CRITICAL**: If a PRD exists, ONLY modified the PRD (not the feature doc)
- [ ] **CRITICAL**: If no PRD, modified the feature doc
- [ ] **CRITICAL**: Ticked the changeset rows' TODOs the implementation demonstrably completed
- [ ] PRD "Affected Features" section is up-to-date (if applicable)
- [ ] Feature/PRD acceptance criteria match test results
- [ ] Changeset milestones reflect actual file existence
- [ ] All "✅ Implemented" claims have file evidence
- [ ] Test result counts match actual test runs
- [ ] Known issues are listed
- [ ] Technical debt items have priority levels
- [ ] Git commit references are valid
- [ ] File paths are accurate
- [ ] TODO comments are tracked

---

## Error Handling

**If a doc is not found:**
- Check `docs/1-WIP/` first
- If no PRD, check `docs/features/`
- Prompt the user to specify manually
- Search by keywords in doc titles
- List all available docs for selection

**If both a PRD and a feature doc exist:**
- ✅ **Update the PRD ONLY**
- ❌ **DO NOT update the feature doc**
- Inform the user: "PRD found - feature doc preserved"

**If implementation files are not found:**
- Mark the deliverable as incomplete
- Add a warning to the report
- Suggest checking file paths in the doc

**If tests fail to run:**
- Capture the error output
- Add it to the known issues section
- Mark acceptance criteria as incomplete

**If git commands fail:**
- Skip commit SHA references
- Use file modification timestamps instead

---

## Rules

- Check for a PRD FIRST
- If a PRD exists, ONLY modify the PRD (not the feature doc)
- Tick the changeset rows' TODOs the implementation completed, under the row this run serves
  (`.agents/skills/pr-lifecycle/SKILL.md` § *Workflow rows*); never a row's status — the rows belong
  to the commands that run them
- All "Implemented" claims must have file evidence
- Test result counts must match actual test runs
- File paths must be accurate

## Related

- **`.agents/skills/pr-lifecycle/references/prd.md`**: PRD structure and workflow
- **`.agents/skills/pr-lifecycle/references/changeset.md`**: changeset structure and requirements
- **`/plan-ft-dev`**: changeset creation workflow

## PRD Priority

**Key Principle**: a PRD takes precedence over the feature doc.

**Why?**
- Feature docs = historical record (immutable while a PRD exists)
- PRD = current requirements (mutable)
- Preserves evolution of requirements
- Maintains audit trail

**When updating documentation:**
1. Search for a PRD first
2. If found: update the PRD ONLY
3. If not found: update the feature doc
4. Never modify both for the same feature
