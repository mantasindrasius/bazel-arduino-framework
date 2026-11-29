# 2026-11-28 — sketch_elf_test expected the sketch's setup/loop mangled as C++

**Kind:** Technical
**Source:** `docs/1-WIP/2026-11-28-arduino-n8-arduino-nrf52.md` (PR #29, stack `#arduino` node 8/8)
**Asked by:** `/green` row 3 — n8 implementer
**Touches:** `examples/arduino_nrf52/BUILD.bazel` (`sketch_elf_test` args)
**Status:** Answered → b)

## Supervisor review
**Decision:** Answered → b). **Reviewed by:** /yolo-pr-stack orchestrator, 2026-11-29.
Verified against adafruit/Adafruit_nRF52_Arduino 1.7.0: `cores/nRF5/Arduino.h` opens `extern "C"{` at line 23 and closes it at line 44; `void setup( void ) ;` (line 35) and `void loop( void ) ;` (line 36) are inside it. Same case as ESP8266 and STM32duino (n5, n7 records): the assertion set is unchanged, not a weakening.

## Question

The red `sketch_elf_test` asserts the ELF defines `_Z5setupv` and `_Z4loopv` (C++-mangled `setup`/`loop`). The Adafruit nRF52 ELF defines them **unmangled**: the Adafruit nRF52 1.7.0 core's `cores/nRF5/Arduino.h` opens an `extern "C"{` block at line 23 that closes at line 44, and the sketch's entry points are declared inside it — `void setup( void );` at line 35, `void loop( void );` at line 36 (verified in the pinned 1.7.0 archive, sha256 `f63a9b8b…21e4`; the released BSP package `adafruit-nrf52-1.7.0.tar.bz2` carries byte-identical files). Any sketch that includes `Arduino.h` therefore defines `setup`/`loop` with C linkage — the core's real behaviour for every sketch. A function's language linkage comes from its first declaration, so a sketch cannot re-declare them with C++ linkage after the core's `extern "C"` (gcc rejects the mismatch) — the n7 record (`docs/deferred-answers/2026-11-28-arduino-n7-elf-symbol-mangling.md`, same situation in STM32duino's vendored ArduinoCore-API) established this and picked option b).

Change the red test's expected symbols, or keep the mangled expectation and give up the Adafruit example's symbol check?

## Options as asked

| | Option | Consequence |
|---|---|---|
| a) | Keep `_Z5setupv`/`_Z4loopv` and drop the sketch-entry check for this example | The acceptance list loses its sketch-entry assertion for the board family the PR is about |
| b) **(recommended)** | Expect `setup`, `loop` — the names this core family actually defines | The test still asserts the sketch's entry points; the asserted spelling differs from the ESP nodes' spelling |
| c) | Make the sketch define the entry points with C++ linkage | Not viable: the linkage comes from Arduino.h's first declaration, inside `extern "C"`; a C++ redeclaration afterwards is ill-formed |

**Asker's pick:** b) — the test's intent (the sketch's `setup`/`loop` are defined in the ELF) is preserved; the mangled spelling was an ESP-family detail the planner carried over. This core adds nothing new beyond n7's case.

## What was built on it

- `examples/arduino_nrf52/BUILD.bazel` — `sketch_elf_test` args: `setup`, `loop` (commit of the Green row).
- The changeset's `## Acceptance Tests` line is updated the same way.
- Nothing else keys on the mangling; the machine, vectors and UART tests are unchanged.

## To override

- a): delete `sketch_elf_test`'s `setup`/`loop` args (the machine, vectors and UART tests stay).
- c): not viable without forking the core's `Arduino.h`.
