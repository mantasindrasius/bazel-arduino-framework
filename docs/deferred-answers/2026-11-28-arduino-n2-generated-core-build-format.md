# 2026-11-28 — the generated core BUILD's format cannot build a real core: ld-script declaration and the SDK link group

**Kind:** Product
**Source:** `docs/1-WIP/2026-11-28-arduino-n2-arduino-board-generator.md` (PR #15, stack `#arduino` node 2/5)
**Asked by:** `/green` row 3 — `#yolo` n2 worktree
**Touches:** `arduino/testdata/golden/*`, `arduino/boardgen/render.go`, `examples/arduino_esp32/`
**Status:** Awaiting review
**Decision:** Refined → a) — the hand-written `esp32_core.BUILD` mechanics (raw ld scripts in `data`, an `sdk_libs` filegroup, the recipe's link group around `$(locations :sdk_libs)`); implemented in this change, goldens regenerated with the tool

## Question

The golden files pin `board_gen`'s output byte-exactly, and two of the golden's choices
make the generated BUILD file unbuildable for a real core (arduino-esp32 1.0.6, verified
against the example's `@esp32_core` archive with the xtensa gcc 5.2.0 toolchain):

1. **The linker scripts are not declared prerequisites of `:core`.** The golden gives
   `:core` `additional_linker_inputs = [":ld_scripts"]` and linkopts
   `-T$(execpath tools/sdk/ld/…ld)`. Bazel 9 validates `$(location)` expressions in a
   `cc_library`'s linkopts eagerly, at that target's own analysis, against the files
   declared **directly** in its file-typed attributes. A filegroup label (`:ld_scripts`)
   does not count — neither via `additional_linker_inputs` nor via `data` — so analysis
   fails with `label '@@…esp32_core_generated//:tools/sdk/ld/esp32_out.ld' in $(location)
   expression is not a declared prerequisite of this rule`. Raw file paths in `data` do
   satisfy the check (verified: with them the target analyses and the `-T` flags expand
   correctly in the consumer's link action, because the consumer declares
   `additional_linker_inputs = ["@esp32_core_generated//:ld_scripts"]`).

2. **The prebuilt SDK libraries cannot link without the recipe's `-Wl,--start-group`.**
   The golden turns every resolved `-l<name>` into a `cc_import` dep and drops the group
   that `recipe.c.combine.pattern` puts around `{compiler.c.elf.libs}`. The ESP-IDF
   libraries are cyclic (verified: with the recipe order on the link line,
   `libesp32.a(panic.o)` needs `rtc_wdt_*` from `libsoc.a`, already passed; reversed,
   `libvfs.a(vfs_uart.o)` needs `uart_*` from `libdriver.a`, already passed — no static
   order resolves a cycle in a single link pass). The hand-written `esp32_core.BUILD`
   solves it with `-Wl,--start-group … $(locations :sdk_libs) … -Wl,--end-group` around
   all the SDK archives.

Both fixes change the generated text, and the run's constraint was **"do not change the
goldens or the tests; make the generator produce them"** — so neither could be
implemented. Which shape should the format take?

## Options as asked

| | Option | Consequence |
|---|---|---|
| a) | Mirror the hand-written `esp32_core.BUILD` mechanics: `data` with the raw ld scripts, a `sdk_libs` filegroup, and `-Wl,--start-group … $(locations :sdk_libs) … -Wl,--end-group` in the linkopts (the `cc_import` deps may stay beside it) | Proven to build and link the 1.0.6 core; the generated file grows a filegroup and the group markers; the "no `external/…` path" and "imports are real link inputs" design decisions survive |
| b) **(recommended)** | Fix 1 with `data` (raw ld script paths) and fix 2 with `alwayslink = True` on every SDK `cc_import` | Always-extracted members define their symbols from their archive's position onward, so archive order stops mattering — no group needed; smallest visible diff from today's goldens (`data` replaces `additional_linker_inputs`, one attribute on each import) |
| c) | Keep the format as pinned and drop the "generated core builds the sketch ELF" acceptance | The generator stays a doc generator for real cores; conflicts with the changeset's own acceptance list and with the point of the tool |

**Asker's pick:** b) — smallest format change that makes the generated core buildable and
order-independent; not implemented, because implementing it means regenerating the golden
files, which this run was forbidden to touch.

## Supervisor review

**Decision:** Refined → a). **Reviewed by:** /yolo-pr-stack orchestrator, 2026-11-28.
- b) is rejected: `alwayslink = True` on every SDK `cc_import` force-links every object of every ESP-IDF archive (whole-archive). That defeats dead-code elimination on a flash/IRAM-limited target and risks duplicate definitions where IDF archives carry alternative or weak implementations. It is also not what the core's own recipe does.
- a) is chosen: it is what `recipe.c.combine.pattern` does (`-Wl,--start-group {compiler.c.elf.libs} -Wl,--end-group`), and it is proven by the hand-written `esp32_core.BUILD`. Put the raw ld-script paths in `data`, add an `sdk_libs` filegroup, and wrap `$(locations :sdk_libs)` in `-Wl,--start-group … -Wl,--end-group` in the linkopts. The `cc_import`s may stay only if they do not put the archives on the link line a second time outside the group. If they do, remove them.
- The 'do not change the goldens' constraint is lifted for this change only. Regenerate all seven golden files and `esp32_core.generated.BUILD` with board_gen itself; never hand-edit them. Update `arduino/testdata/golden/README.md` to describe the new shape. n4 (2.x) and n5 (ESP8266) use the same renderer, so keep the group generic and driven by the platform recipe, not specific to ESP32.
- Then finish the TODO `docs/todo/2026-11-28-arduino-n2-generated-core-example-wiring.md`: add `blink_generated` and `//:generated_core_elf_test`. Delete the TODO record when it is done. Close row 3 ✅.

## What was built on it

The refined pick (a), in this change:

- `arduino/boardgen/render.go` — `:core` carries `data` (the `:sdk_libs` filegroup and the
  raw ld-script paths) and the recipe's link group: `-Wl,--start-group`, the unresolved
  `-l`s at their recipe positions with `$(locations :sdk_libs)` at the first resolved one,
  `-Wl,--end-group` after the `-u` anchors, exactly where the hand-written
  `esp32_core.BUILD` puts it. The `cc_import`s stay as deps of `:core`, as in the
  hand-written BUILD, where the same double listing (deps, then the group) is proven
  harmless — and they are what puts the archive files into the consumers' link actions.
- `arduino/testdata/golden/*` — all seven golden files regenerated with `board_gen` itself
  (no hand edits); `README.md` describes the new shape (items 4–5).
- `examples/arduino_esp32/esp32_core.generated.BUILD` — regenerated with the tool; the
  `blink_generated`/`blink_generated_esp32` targets and `//:generated_core_elf_test`
  (Xtensa + `app_main`/`_Z5setupv`/`_Z4loopv`) landed; the generated core links the sketch
  that the hand-written core links.
- `docs/todo/2026-11-28-arduino-n2-generated-core-example-wiring.md` — deleted, done.
- Tests pinning the behaviour: `//arduino:board_gen_{1x,2x,3x,menu,shared_variant,list}_test`
  (golden text), `examples/arduino_esp32//:generated_core_{elf,up_to_date}_test`
  (link + symbols; regeneration diff).

## To override

- **a)**: `arduino/boardgen/render.go` — emit the `sdk_libs` filegroup, the `data`
  attribute and the group markers; regenerate the seven golden files and
  `esp32_core.generated.BUILD`; wire `examples/arduino_esp32` per the TODO record. Roughly
  a day.
- **c)**: delete the `esp32_core_generated` wiring from the example and the ELF
  acceptance from the changeset; the goldens stay as they are. Minutes, but the feature
  ships half-built.
