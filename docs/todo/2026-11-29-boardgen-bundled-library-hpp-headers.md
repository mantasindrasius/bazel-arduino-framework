# 2026-11-29 — `board_gen` bundled-library targets still glob only `.h` headers

**Category:** Future enhancement
**Source:** `docs/1-WIP/2026-11-29-arduino-library-hpp.md` (PR #41, an independent PR)
**Touches:** `arduino/boardgen/render.go`, the checked-in generated core BUILDs (`examples/arduino_esp32`, `examples/arduino_esp32_2x`, `examples/arduino_esp8266`, `examples/arduino_stm32`, `examples/arduino_nrf52`), the generator goldens and their `*_up_to_date_test`s
**Consent:** n/a — future enhancement (planned out of scope in the changeset's Scope section)
**Status:** Open

## What is left

The `cc_library` targets `board_gen` writes for a core's bundled `libraries/<name>` glob their
headers as `src/**/*.h` (1.5 layout) or `*.h` + `utility/**/*.h` (flat layout) — the same gap
`arduino_library_layout` had before PR #41 fixed it (`arduino/defs.bzl`). A bundled library whose
headers are `.hpp`/`.hh`/`.inl` builds without its headers until the renderer emits the four
extensions in both layouts.

## Why it could not be done now

It was never in PR #41's scope, and changing it is not a one-file edit: `arduino/boardgen/render.go`
writes those globs, so every golden and every checked-in generated core BUILD would have to be
regenerated in the same change, and the goldens of the recipe-driven cores pin unrelated behaviour.
Doing that inside the header-detection fix would mix a behaviour fix with a five-example
regeneration. No route was wrong, merely disproportionate for this changeset; the planner scoped it
out deliberately.

## What was done instead

PR #41 fixed `arduino_library` only (`arduino/defs.bzl`, both layouts glob `.h`, `.hh`, `.hpp`,
`.inl`; fixtures and test in `arduino/arduino_library_test.bzl`). The renderer is untouched and the
generated cores are unchanged.

## When it becomes possible

Any time — it is self-contained. Plan it as its own bugfix changeset: extend the renderer's header
globs, re-run `board_gen` for the five example cores and the test fixtures, and let the
`generated_core_up_to_date_test`s confirm the regenerations.
