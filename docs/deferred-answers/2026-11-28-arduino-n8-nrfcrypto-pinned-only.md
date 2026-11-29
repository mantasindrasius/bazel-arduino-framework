# 2026-11-28 — Adafruit_nRFCrypto pinned but not wired into the build

**Kind:** Scope
**Source:** `docs/1-WIP/2026-11-28-arduino-n8-arduino-nrf52.md` (PR #29, stack `#arduino` node 8/8)
**Asked by:** `/green` row 3 — n8 implementer
**Touches:** `examples/arduino_nrf52/MODULE.bazel` (the pin stays), `examples/arduino_nrf52/core.BUILD` (generated)
**Status:** Answered → b)

## Supervisor review
**Decision:** Answered → b). **Reviewed by:** /yolo-pr-stack orchestrator, 2026-11-29.
Nothing this PR builds reaches Adafruit_nRFCrypto (only the BLE bundled libraries use it, and BLE is out of scope), so a `--submodule` mapping would emit nothing. Keep the pin and the recorded wiring condition; the first PR that builds a BLE sketch wires it with `--submodule`, as TinyUSB is wired here.

## Question

Milestone 1 said "submodules wired" for both submodules. TinyUSB is wired: the core's `build.flags.nrf` includes `libraries/Adafruit_TinyUSB_Arduino/src/arduino`, so `--submodule` maps it, `:core_headers` exists for its compile, and `:core` calls into it (`main.cpp`'s `TinyUSB_Device_Init`). Adafruit_nRFCrypto is referenced by nothing the sketch builds: the core's `platform.txt` and `boards.txt` never name it (verified by grep over the 1.7.0 tree), no include directory points into its directory, and its only users are the BLE bundled libraries (`Bluefruit52Lib`'s `BLESecurity`) — BLE is out of this PR's scope. A `--submodule` mapping for it would change nothing in the generated BUILD file (no include directory under its path), so "wiring" it would be a record-keeping gesture, not a build fact.

Wire nRFCrypto anyway (a mapping that emits nothing), or leave it pinned-only with the wiring condition recorded?

## Options as asked

| | Option | Consequence |
|---|---|---|
| a) | Add `--submodule libraries/Adafruit_nRFCrypto=@adafruit_nrfcrypto//:nrfcrypto` anyway | A mapping whose include-directory case never fires: the generated BUILD file changes nothing, the recorded arguments claim a wiring the build does not exercise |
| b) **(recommended)** | Leave it pinned at the 1.7.0 commit (as the red pinned it), record the wiring condition | The pin documents the submodule commit exactly as the plan asked; the condition for wiring it is written down: a sketch that uses BLE (or any crypto) wires it with `--submodule` like TinyUSB, and the BLE bundled libraries' compiles reach its headers through the mapping |
| c) | Drop the pin | Loses the submodule-commit pin the red recorded and the changeset's Owned API surface names |

**Asker's pick:** b) — the pin is real (the archive is fetched and hashed on every build of the example), the wiring condition is recorded, and nothing the PR builds references the library.

## What was built on it

- `examples/arduino_nrf52/MODULE.bazel` — `@adafruit_nrfcrypto` pinned at `2be11062…` (the 1.7.0 submodule commit), unchanged from the red.
- The generated `examples/arduino_nrf52/core.BUILD` carries no mapping for it (nothing to map).

## To override

- a): add the `--submodule` line to the example's `generated_core_up_to_date_test` args and `core.BUILD`'s recorded arguments; the generated file does not change (no include directory under the path).
