# 2026-11-28 — Extend n3's `arduino_firmware` to convert an ELF bootloader from n4?

**Kind:** Technical
**Source:** `docs/1-WIP/2026-11-28-arduino-n4-arduino-esp32-2x.md` (PR #18, stack `#arduino` node 4/5)
**Asked by:** `/green` row 3 — n4, glm-5p3-flash
**Touches:** `arduino/firmware.bzl`
**Status:** Awaiting supervisor
**Decision:** a) extend `arduino_firmware` here — ELF bootloader in, converted with `esptool elf2image`

## Question

n3's `arduino_firmware` takes `bootloader` as a single prebuilt image file — true for
arduino-esp32 1.0.6, which ships `tools/sdk/bin/bootloader_dio_40m.bin`. arduino-esp32 2.0.14
ships only ELFs (`tools/sdk/esp32/bin/bootloader_qio_80m.elf`), and its own build converts the
bootloader with `esptool elf2image --flash_mode <m> --flash_freq <f> --flash_size <s>` (platform.txt
`recipe.hooks.prebuild.4.pattern`). esptool 5.7's `merge-bin` does NOT convert an ELF input — it
copies its raw bytes with "doesn't look like an image file", so the ELF cannot be passed through as
n3's rule stands.

The rule is predecessor-owned (green.md § 4a), n3 is green but unmerged (PR #17 at the base of this
branch), and this PR's merged image cannot be built without the conversion.

## Options as asked

| | Option | Consequence |
|---|---|---|
| a) **(pick)** | Minimal additive extension in `arduino_firmware`: a bootloader whose name ends in `.elf` is converted with `esptool elf2image` using the rule's flash mode/frequency/size — the same invocation the core's own prebuild hook runs; a `.bin` passes through unchanged (1.x behaviour identical). Record for the n3 owner. | n4's diff carries a change to n3's file; additive, 1.x path untouched, n3 is finished so no moving-target conflict |
| b) | Convert in the example with its own rule and its own pinned esptool archive | Adds a second esptool external dependency the stack would have to deduplicate later; the conversion belongs with the image assembly |
| c) | Halt row 3 ⛔ until n3 grows the feature | Blocks n4 and n5 on an additive feature n3's own tests don't need |

**Asker's pick:** a) — the extension is exactly the behaviour the core's own build describes, the
1.x path is byte-for-byte unchanged, and n3 is complete (green at `32739ed`), so no concurrent
implementation of the same symbol is in flight.

## What was built on it

- `arduino/firmware.bzl` — `_bootloader_image`: `.elf` bootloaders are converted before
  `esptool merge-bin`; documented on the `bootloader` attribute.
- `examples/arduino_esp32_2x/BUILD.bazel` — `arduino_project(sketch, bootloader =
  "@esp32_core//:tools/sdk/esp32/bin/bootloader_qio_80m.elf", flash_mode = "qio", flash_freq =
  "80m")`, the 2.0.14 board defaults.
- `//arduino:...` tests (n3's, incl. `firmware_image_test`) still pass with the change.

## To override

If the conversion should live elsewhere (e.g. a separate rule in `//arduino`, or an n5-owned
rework): move `_bootloader_image` out of `_firmware_esp32` and point the example's
`arduino_project` at whatever replaces it. The example passes an `.elf` and expects the merged
image at 0x0; nothing else in this PR depends on the mechanism.
