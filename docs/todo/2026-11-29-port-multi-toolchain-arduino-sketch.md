# 2026-11-29 — port the multi-toolchain Arduino sketch test from bazel_cc_hermetic

**Category:** Deferred scope
**Source:** bazel_cc_hermetic PR #51 (the Arduino support moved to this repo)
**Touches:** a new `examples/arduino_multi_toolchain/` (or `examples/arduino_esp32/`)
**Consent:** not asked yet — recorded when the move found the gap, 2026-11-29
**Status:** Open

## What is left

bazel_cc_hermetic's `examples/multi_toolchain` built one `arduino_project` (`shared_esp32`, an ESP32
sketch `src/shared_sketch.cpp` with `deps = ["//lib:shared"]`) next to its zig, clang and gcc
targets, with three tests: `shared_esp32_elf_test` (`elf_machine.sh`, machine 94),
`shared_esp32_links_shared_test` (the shared library's format string in the ELF) and
`shared_esp32_image_test` (`esp_image.sh` at `0x10000`). PR #51 there removed them with
`arduino/`. Source: `git show 5960394:examples/multi_toolchain/BUILD.bazel` in bazel_cc_hermetic
(plus its `esp32_core.BUILD`, `run_examples.modes`, `src/shared_sketch.cpp`, `MODULE.bazel`).

Port them here: one example workspace with a host target and the esp32 target, a `cc_library`
shared by a host binary and the sketch, and the three tests.

## Why it could not be done now

The move kept each example as it was; this test lived in a non-Arduino example of the source repo
and needs a new example workspace here.
