# 2026-11-29 — `arduino_esp8266` needs a host toolchain for `//:core_user` to be skipped as incompatible

**Kind:** Technical
**Source:** `docs/1-WIP/2026-11-29-cc-target-constraint.md` (PR #43, an independent PR)
**Asked by:** `/green` row 3, GLM · flash
**Touches:** `examples/arduino_esp8266/MODULE.bazel`
**Status:** Answered
**Decision:** b) reuse the already-pinned zig archives and declare the host targets arduino_lora declares

## Supervisor review
**Decision:** Answered → b). **Reviewed by:** /yolo-pr-stack orchestrator, 2026-11-29.
Bazel resolves a target's toolchains before it checks its dependencies' compatibility, so a target can be skipped as incompatible only if some registered toolchain matches the host. Reusing the zig pins already in the repo adds no new upstream artifact. This is a consumer-facing requirement: document it in docs/features/arduino.md (and toolchains.md) — "a module that uses a generated core and runs `bazel build //...` on the host must register a host toolchain, or core-dependent libraries fail analysis instead of being skipped".

## Question

The acceptance wants `//:core_user` (a plain `cc_library` on the generated core, no hand-written compatibility) skipped as incompatible on the host. But Bazel resolves a target's toolchains before it evaluates its dependencies, so a cc target in the host configuration fails with "No matching toolchains found" unless the module registers a toolchain that matches the host platform — the incompatibility of the core (which now carries `@cc_toolchains//:target_esp8266`) is discovered only after resolution succeeds. `examples/arduino_esp8266` registers only the xtensa toolchain; `//:core_user` is the example's first-ever host-configuration cc target, so this pre-existing property surfaced only now. Making the skip work needs a host toolchain in the example — i.e. a host compiler archive.

## Options as asked

| | Option | Consequence |
|---|---|---|
| a) | Leave the example as is; accept that `//:core_user` fails analysis on the host | The acceptance fails; the example's `bazel test //...` stays red — the red test cannot go green |
| b) **(recommended)** | Reuse the zig archives `examples/arduino_lora` and `examples/multi_toolchain` already pin (same URLs and sha256, linux-x86_64 + macOS variants) and declare the same host targets arduino_lora declares | No new upstream artifact — a pin that exists in the repo, copied into the example; `//:core_user` resolves the host toolchain and is then skipped as incompatible through the core's constraint; matches how a real consumer module (one that also builds host code) looks |
| c) | Declare core_user's incompatibility by hand (`target_compatible_with` on the target) | Contradicts the acceptance's "no hand-written compatibility"; would also teach every consumer to hand-write what the generated core now carries |

**Asker's pick:** b) — the pins already exist in the repo (arduino_lora line 96–117, multi_toolchain line 15–24), so no new archive enters the repo; the host targets mirror arduino_lora's declarations verbatim. The example now models the realistic consumer of issue #34: a module with an ESP8266 target that also builds host code.

## What was built on it

- `examples/arduino_esp8266/MODULE.bazel`: three `cc.archive(name = "zig", host = …)` declarations (linux-x86_64, macos-aarch64, macos-x86_64 — arduino_lora's exact pins), a `cc.compiler(name = "zig")`, and `cc.target`s `linux_x86_64`, `macos_aarch64`, `macos_x86_64` (arduino_lora's exact declarations).
- `examples/arduino_esp8266/core.BUILD` regenerated with `--cc-target esp8266` carries `target_compatible_with = ["@cc_toolchains//:target_esp8266"]` on `:core`; `//:core_user` is skipped as incompatible on the host because of it.

## To override

- Option a) would mean removing the zig declarations again and dropping or re-scoping the `//:core_user` acceptance (the red test's host-skip expectation); the generated core's constraint itself is unaffected.
- Option c) would add `target_compatible_with` to `//:core_user` in `examples/arduino_esp8266/BUILD.bazel` and drop the host declarations; a one-line change, but it re-introduces exactly the hand-written compatibility issue #34 asks to remove.
