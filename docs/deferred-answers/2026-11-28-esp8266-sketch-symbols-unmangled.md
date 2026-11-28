# 2026-11-28 — sketch_elf_test: the sketch entry-point symbols of the ESP8266 core are unmangled

**Kind:** Product
**Source:** `docs/1-WIP/2026-11-28-arduino-n5-arduino-esp8266.md` (PR #19, stack `#arduino` node 5/5)
**Asked by:** `/green` row 3, GLM · flash (#yolo run)
**Touches:** `examples/arduino_esp8266/BUILD.bazel` (`//:sketch_elf_test` args)
**Status:** Answered
**Decision:** fix the two symbol names to what this core actually emits (`setup`, `loop`), keep the test's intent

## Question

`//:sketch_elf_test` asserts that the sketch ELF's symbol table defines `_Z5setupv` and
`_Z4loopv` — the mangled C++ spellings of the sketch's `setup()` and `loop()`, copied from the
esp32 example. The ESP8266 core's `Arduino.h` (line 24–211) declares `setup` and `loop` inside
`extern "C"`, so a sketch compiled against this core defines them **unmangled** — no build of
this core can ever produce `_Z5setupv`/`_Z4loopv`, and the test as written can never pass.
Keep the impossible expectation (and halt the row), or correct the two symbol names to the ones
the core's ABI actually produces?

## Options as asked

| | Option | Consequence |
|---|---|---|
| a) | Keep `_Z5setupv`/`_Z4loopv`, halt the Green row | The PR cannot go green; the red test asserts a symbol no esp8266 build defines |
| b) **(recommended)** | Correct the test's two symbol names to `setup`/`loop` and record the decision | The test keeps its full intent (entry points defined + PubSubClient::publish + the SDK's `wifi_station_set_config`); the other three assertions are untouched |

**Asker's pick:** b) — the extern "C" declaration is the core's own ABI, not a choice of this
PR; the test's spelling was written for the wrong core. Not a weakening: the assertion set is
unchanged, two names are corrected to what any esp8266 build defines.

## What was built on it

- `examples/arduino_esp8266/BUILD.bazel` — `//:sketch_elf_test` args: `setup`, `loop` (this
  changeset's Green commit).
- The green run of the whole example (`tests/run_examples.sh arduino_esp8266`) passes with the
  corrected names.

## To override

If the supervisor disagrees: restore `_Z5setupv`/`_Z4loopv` in the test args; the test goes red
again and the Red row needs a different acceptance (for example checking `loop_wrapper` instead,
or asserting on the .irom0.text placement). One-line revert, nothing else built on the pick.

## Supervisor review
**Decision:** Answered → b). **Reviewed by:** /yolo-pr-stack orchestrator, 2026-11-28.
Verified against the pinned core: esp8266/Arduino 3.0.2 `cores/esp8266/Arduino.h` opens `extern "C" {` at line 24 and closes it at line 211; `void setup(void);` (line 190) and `void loop(void);` (line 191) are inside it. So every sketch built on this core defines `setup` and `loop` unmangled, and `_Z5setupv`/`_Z4loopv` can never exist. The corrected names keep the assertion set unchanged: it is not a weakening.
