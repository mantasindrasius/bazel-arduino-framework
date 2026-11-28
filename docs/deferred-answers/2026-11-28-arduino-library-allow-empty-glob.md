# 2026-11-28 — Fix `arduino_library`'s empty globs (n2's macro) from n4?

**Kind:** Technical
**Source:** `docs/1-WIP/2026-11-28-arduino-n4-arduino-esp32-2x.md` (PR #18, stack `#arduino` node 4/5)
**Asked by:** `/green` row 3 — n4, glm-5p3-flash
**Touches:** `arduino/defs.bzl`
**Status:** Awaiting supervisor
**Decision:** a) apply the one-line `allow_empty = True` fix here

## Question

n2's `arduino_library` (`arduino/defs.bzl:52-56`, merged in PR #15) probes both library layouts by
globbing `src/**`, `*` and `utility/**` on every call. Under Bazel's default
`--incompatible_disallow_empty_glob`, a src-layout library without a `utility/` directory — the
exact case this PR must wrap (PubSubClient v2.8) — fails at load:

    Error in glob: glob pattern 'utility/**' didn't match anything, but allow_empty is set to
    False (the default value of allow_empty can be set with --incompatible_disallow_empty_glob).

The macro is predecessor-owned (green.md § 4a: never implement a predecessor-owned symbol), but n2
is merged and approved — no worktree will fix it there, and this PR's planned usage cannot run at
all until the glob accepts an empty match. Halting the whole stack node on a one-line fix in a
merged PR seemed worse than fixing it here and recording the decision.

## Options as asked

| | Option | Consequence |
|---|---|---|
| a) **(pick)** | Apply the minimal fix here: `allow_empty = True` on every glob `arduino_library` runs — the three layout-detection globs and the macro's own `srcs`/`hdrs` globs (a library without `.S`/`.c` sources, or without `utility/`, is a normal library, not an error). Note it in the PR summary for the n2 owner to review. | Touches a predecessor-owned file; a trivial, mechanical change, but n4's diff now carries an n2 file |
| b) | Flip `--incompatible_disallow_empty_glob=false` in the example's `.bazelrc` | Leaves the macro defective for every future consumer; a flag workaround AGENTS.md would call a fallback |
| c) | Halt row 3 ⛔ and wait for an n2 follow-up PR | Blocks n4 and n5 on a one-line fix; the stack's green wave stalls |

**Asker's pick:** a) — empty glob results are the macro's own expected signal for "this layout is
not present"; `allow_empty = True` is the production-quality form of the code n2 already wrote,
not a new implementation of the symbol. The layout semantics are unchanged.

## What was built on it

- `arduino/defs.bzl` — every glob `arduino_library` runs (the three layout-detection globs
  and the macro's `srcs`/`hdrs` globs) carries `allow_empty = True`.
- `examples/arduino_esp32_2x/MODULE.bazel` — PubSubClient v2.8 wrapped via `arduino_library`
  (src layout, no `utility/`); `//:sketch_test`-family tests depend on it.
- `//arduino:arduino_library_test` still passes (its test data covers both layouts).

## To override

If you would rather fix it in an n2 follow-up PR (or differently, e.g. `glob` with explicit
`allow_empty` only where needed): revert `arduino/defs.bzl` to PR #15's version and re-apply the
equivalent fix there. Nothing in this PR depends on the exact form — only that the three detection
globs tolerate empty results. The example needs no change either way.
