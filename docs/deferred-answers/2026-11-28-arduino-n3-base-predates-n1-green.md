# 2026-11-28 — green n3 against a base that predates n1's green (`cc_target_binary` still a stub)

**Kind:** Technical
**Source:** `docs/1-WIP/2026-11-28-arduino-n3-arduino-firmware-project.md` (PR #17, stack `#arduino` node 3/5)
**Asked by:** `/green` row 3 — `[G]` n3, glm · xhigh
**Touches:** `arduino/firmware.bzl`, `examples/arduino_esp32/BUILD.bazel`, `examples/multi_toolchain/BUILD.bazel`
**Status:** Answered
**Decision:** Answered — proceed on the rebased base (the option (a) path): everything n3 owns was implemented on the old base; the row reopens and the blocked tests run against the predecessor's real behaviour.

## Supervisor review

**Decision:** Answered. The cascade was the orchestrator's job, and it is done. **Reviewed by:** /yolo-pr-stack orchestrator, 2026-11-28.
- n1 (#14) is merged into main as merge commit 6318583, with n1's real `cc_target_binary`/`cc_target_test`.
- The orchestrator rebased pr-2-arduino onto origin/main (only n2's own 5 commits) and pushed it as 6c18d35. //arduino/... passes 7/7 and examples/arduino_esp32 passes 5/5 there. #15's base is main.

Now: run green.md step 0's /pr-stack-rebase single mode onto origin/pr-2-arduino (6c18d35). Rebase only this branch's own n3 commits: use `git rebase --onto origin/pr-2-arduino <the last old-base commit>`, so that the old n1/n2 commits are dropped and not replayed. Resolve conflicts by keeping both sides. Regenerate MODULE.bazel.lock files; never hand-merge them. Push with --force-with-lease. Then reopen row 3 (⛔ → ⏳), finish the green work, and run the done condition: //arduino/..., `tests/run_examples.sh arduino_esp32`, `tests/run_examples.sh multi_toolchain` (one at a time, and `bazel --nohome_rc clean --expunge` in your own example directory after each passes), and `bazel --nohome_rc build //...`. Close row 3 ✅, commit, and push.

## Question

Green's step-0 gate (0b, ancestor functionality) found the base in a state the plan did not
expect. The invocation says n1 (#14) and n2 (#15) are green, and n1's wrap is rebasing
`pr-1-arduino` onto main right now — but the branch this node is told to rebase onto,
`origin/pr-2-arduino` (tip `d193068`), was cut from `pr-1-arduino` BEFORE n1's green landed: its
history carries n1's pre-green commits only, and `cc/defs.bzl` there still has
`fail("not implemented")  # TODO(pr-1): implement` in both `_cc_target_binary_impl` and
`_cc_target_test_impl` (cc/defs.bzl:54 and :67 on `origin/pr-2-arduino`). n1's finished green
lives on `origin/pr-1-arduino` (commit `e5677d4`), which the invocation forbids rebasing onto.
`arduino_project` needs `cc_target_binary`'s real behaviour (it builds the sketch ELF with the
target's toolchain), so five of the seven acceptance tests cannot pass on this base.

The changeset's `## Inherited Dependencies` says `cc_target_binary` is "finished when this node
starts green (wave order)" — the tree says otherwise; per green.md step 0b the tree wins and the
wave line is wrong.

## Options as asked

| | Option | Consequence |
|---|---|---|
| a) | Halt ⛔ at step 0b immediately, implement nothing | green.md's literal rule, but the invocation says this state is "NOT your concern and not a halt", and the node's own work (parttool, OTA, firmware rule, launchers, macro) is all implementable and testable without the predecessor |
| b) **(recommended)** | Proceed on the given base; implement every symbol n3 owns; verify what can be verified; halt the row ⛔ at the end naming the tests that stay red because of the predecessor stub | all of n3's own work lands and is reviewed; the blocked tests are honestly named, not faked; if `pr-2-arduino` is later rebased onto n1's green, a single-mode `/pr-stack-rebase` picks the behaviour up and the tests can go green in this same worktree |
| c) | Rebase onto `origin/pr-1-arduino` to get n1's green | explicitly forbidden by the invocation; would also drag main's newer commits into this PR's base |

**Asker's pick:** b) — it does all the work the invocation asks for, never touches a
predecessor-owned symbol, and leaves the branch one allowed rebase away from full green.

## What was built on it

Everything under milestone commits of pr-3-arduino from `166d836` on: `arduino/parttool/parttool.go`
(golden parity with gen_esp32part.py), `arduino/ota/ota.go` (espota protocol),
`arduino/elf2bin/` (the esp8266 assembler), `arduino/firmware.bzl` (`arduino_firmware`,
`arduino_upload`, `arduino_ota`, `arduino_project`), `arduino/private/BUILD.bazel` (esptool
select). `//arduino/...` is fully green on this base; the blocked acceptance tests are
`//:firmware_image_test`, `//:firmware_layout_test`, `//:project_targets_test` (examples/arduino_esp32)
and `examples/multi_toolchain` `//:shared_esp32_elf_test`, `//:shared_esp32_links_shared_test`,
`//:shared_esp32_image_test` — each fails only because `cc_target_binary` is still the `TODO(pr-1)`
stub on this base.

## To override

- a) wait for n1's green to reach this branch (rebase `pr-2-arduino` onto `pr-1-arduino`, then a
  single-mode `/pr-stack-rebase` here) and re-run `/green` — nothing to undo;
- c) rebasing onto `origin/pr-1-arduino` directly: same effect for the tests, but against the
  invocation's explicit rule; the branch's base line in `## Stack Context` would move with it.
