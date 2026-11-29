# 2026-11-28 — sketch_elf_test expected the sketch's setup/loop mangled as C++

**Kind:** Technical
**Source:** `docs/1-WIP/2026-11-28-arduino-n7-arduino-stm32duino.md` (PR #28, stack `#arduino` node 7/8)
**Asked by:** `/green` row 3 — n7 implementer
**Touches:** `examples/arduino_stm32/BUILD.bazel` (`sketch_elf_test` args)
**Status:** Answered
**Decision:** b) expect the C-linkage names (`setup`, `loop`) — the binary the red test asked for is correct; the expectation was written for the ESP cores' mangling

## Supervisor review
**Decision:** Answered → correct the expected symbols to the unmangled `setup`/`loop`. **Reviewed by:** /yolo-pr-stack orchestrator, 2026-11-28.
Verified against the pinned archive (stm32duino/ArduinoCore-API bce6000b5b1aaa6cc15374ecdc0ba5c80136e93c): `Common.h` opens `extern "C"{` at line 25 and closes it at line 143; `void setup(void);` (line 139) and `void loop(void);` (line 140) are inside it. So every STM32duino 3.1.0 sketch defines them with C linkage, and `_Z5setupv`/`_Z4loopv` can never exist — the same case as the ESP8266 core (docs/deferred-answers/2026-11-28-esp8266-sketch-symbols-unmangled.md). The assertion set is unchanged: not a weakening.

## Question

The red `sketch_elf_test` asserts the ELF defines `_Z5setupv` and `_Z4loopv` (C++-mangled `setup`/`loop`). The STM32duino ELF defines them **unmangled** instead: the ArduinoCore-API that STM32duino 3.1.0 vendors (`cores/arduino/api`, a git submodule — pinned here as `@arduino_api`) declares `void setup(void); void loop(void);` inside an `extern "C"` block in `api/Common.h` (`ArduinoCore-API/Common.h:139` at the pinned commit `bce6000`). Any sketch that includes `Arduino.h` therefore defines `setup`/`loop` with C linkage — that is STM32duino's real behaviour for every sketch, and it is what runs (Renode and QEMU print the line with those symbols). Rewriting the sketch to force C++ mangling is not possible cleanly: a function's language linkage comes from its first declaration, and redeclaring inside `extern "C++"` after the API's `extern "C"` declaration is a compile error in gcc.

Change the red test's expected symbols, or keep the mangled expectation and give up the STM32duino example's symbol check?

## Options as asked

| | Option | Consequence |
|---|---|---|
| a) | Keep `_Z5setupv`/`_Z4loopv` and drop the sketch-entry check for this example | The acceptance list loses its sketch-entry assertion for the board family the PR is about |
| b) **(recommended)** | Expect `setup`, `loop`, `main`, `Reset_Handler` — the names this core family actually defines | The test still asserts the sketch's entry points and the startup's entry; the asserted spelling differs from the ESP nodes' spelling |
| c) | Make the sketch define the entry points with C++ linkage (own declarations before the API's) | Fights the core's own header; a redeclaration after `extern "C"` is ill-formed — no clean way |

**Asker's pick:** b) — the test's intent (the sketch's `setup`/`loop` and the startup's `Reset_Handler` are defined) is preserved; the mangled spelling was an ESP-family detail the planner carried over.

## What was built on it

- `examples/arduino_stm32/BUILD.bazel` — `sketch_elf_test` args: `setup`, `loop`, `main`, `Reset_Handler` (commit of the Green row).
- The changeset's `## Acceptance Tests` line is updated the same way; `docs/features/arduino.md` (the wrap) describes the STM32duino symbol names.
- Nothing else keys on the mangling; the ELF/vector/machine and both UART tests are unchanged.

## To override

- a): delete `sketch_elf_test`'s `setup`/`loop` args (the machine, vectors and UART tests stay).
- c): the sketch would need its own header included before `Arduino.h` declaring `void setup(); void loop();` in C++ linkage and gcc would still reject the mismatch; not viable without forking the API header.
