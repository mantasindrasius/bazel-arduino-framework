# AGENTS.md

**Project:** `bazel_arduino_framework` — Bazel rules for building Arduino
firmware hermetically: the `board_gen` core generator (from `boards.txt` /
`platform.txt`), sketch/library rules, and flashable-image rules. The C/C++
toolchains come from the `bazel_cc_hermetic` module
(https://github.com/mantasindrasius/bazel-cc-hermetic); example workspaces
under `examples/` test the rules against real cores and compilers.
Assistant skills and commands live in `.agents/`, installed from https://github.com/mantasindrasius/skills
(`<skills checkout>/install .` updates them; `.agents/skills.lock` records the version). Change a
skill in that repo, never here.


## Toolchain

| Action | Command | Notes |
|--------|---------|-------|
| Build | `bazel build //...` | Root module. `bazel` is Bazelisk; it reads `.bazelversion` |
| Test | `bazel test //...` | Root module tests (boardgen goldens, arduino_library, Go tools) |
| Examples | `tests/run_examples.sh <example>` | `bazel test //...` in one `examples/<name>/` workspace. Without an argument it runs every example — that is CI's job, not a local step |
| Fixture errors | `tests/extension_errors_test.sh` | The `tests/fixtures/` workspaces that must fail |
| Format | `buildifier -r .` on the files the change touched | Only changed files — never reformat the whole repo |

**The tests of a change** are scoped: the root-module targets in the packages
the change touched, the example workspaces the change touched, and (for
render.go changes) the Go golden tests — the goldens must equal exactly what
the changed `render.go` produces.

**The full suite is CI's job.** Every example on Linux and the arduino
examples on macOS run on every PR (`.github/workflows/ci.yml`,
`ci-macos.yml`). Never run `tests/run_examples.sh` without an argument
locally unless asked.

## Judgment Boundaries

**NEVER**
- Let a toolchain fall back to the host compiler, host headers or host libc. The
  examples set `--repo_env=BAZEL_DO_NOT_DETECT_CPP_TOOLCHAIN=1`; never remove it
  to make a build pass
- Hardcode `external/<repo>/…` paths — repo names are canonical under bzlmod.
  Use `Label`s; the toolchain hub is always `@cc_toolchains`
- Add fallbacks without explicit developer consent
- Use `--no-verify` when committing or pushing
- Amend commits — create a new commit
- Commit secrets or tokens
- Regenerate a generated core BUILD file by hand — re-run `board_gen`; the
  up-to-date tests and the goldens pin its exact output

**ASK**
- Before adding a new external dependency (`bazel_dep`, a new compiler or core
  archive)
- Before deleting files that are not part of the planned change

**ALWAYS**
- Pin every downloaded archive with `sha256`
- Keep shell scripts POSIX and macOS-compatible (no GNU-only flags such as
  `grep -P`)
- Mark failing tests or unfinished parts in summaries with visual indicators
