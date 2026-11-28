"""Arduino firmware rules: thin wrappers over plain cc_* targets (#arduino n3).

Re-exported from //arduino:defs.bzl with:

    load("//arduino:firmware.bzl", _arduino_firmware = "arduino_firmware", _arduino_ota = "arduino_ota", _arduino_project = "arduino_project", _arduino_upload = "arduino_upload")
    arduino_firmware = _arduino_firmware
    arduino_upload = _arduino_upload
    arduino_ota = _arduino_ota
    arduino_project = _arduino_project
"""

CHIPS = ["esp32", "esp8266"]

def _arduino_firmware_impl(ctx):
    fail("not implemented")  # TODO(pr-3): esptool elf2image (+ merge-bin) for esp32; esptool elf2image --chip esp8266 assembled into elf2bin.py's layout for esp8266

arduino_firmware = rule(
    implementation = _arduino_firmware_impl,
    doc = """Turns a sketch ELF into a flashable image `<name>.bin`.

esp32: `esptool elf2image --chip esp32` → app image, then `esptool merge-bin` with the
bootloader (0x1000), the partition table built from `partitions_csv` by the Go gen_esp32part
(0x8000), `boot_app0` (0xe000) and the app (0x10000).

esp8266: no Python — the core's tools/elf2bin.py is NOT used. The image is made with esptool's
own `elf2image --chip esp8266` (a version 1 image) and must have the layout elf2bin.py produces
for esp8266 3.x: the eboot bootloader image at 0x0 and the app image at 0x1000, whose first
segment is .irom0.text loaded at 0x40201010 (flash 0x1010). esptool's version-1 output differs:
it does not put irom0 in the segment list but writes it as a separate file at its flash offset
(normally 0x10000), so the rule must assemble the elf2bin layout from esptool's outputs (or link
irom0 so the two agree); n5's image layout test is what checks the result.""",
    attrs = {
        "binary": attr.label(mandatory = True, allow_single_file = True, doc = "The sketch ELF (e.g. a cc_target_binary)."),
        "chip": attr.string(default = "esp32", values = CHIPS),
        "bootloader": attr.label(allow_single_file = True, doc = "esp32: the core's bootloader .bin for the flash mode/frequency."),
        "partitions_csv": attr.label(allow_single_file = True, doc = "esp32: the partition table CSV (e.g. tools/partitions/default.csv)."),
        "eboot": attr.label(allow_single_file = True, doc = "esp8266: the core's bootloaders/eboot/eboot.elf, placed at 0x0."),
        "boot_app0": attr.label(allow_single_file = True, doc = "esp32: tools/partitions/boot_app0.bin."),
        "flash_mode": attr.string(default = "dio", values = ["qio", "qout", "dio", "dout"]),
        "flash_freq": attr.string(default = "40m", values = ["80m", "40m", "26m", "20m"]),
        "flash_size": attr.string(default = "4MB"),
        "merge": attr.bool(default = True, doc = "esp32: merge bootloader, partitions, boot_app0 and app into one image at 0x0. False: the app image alone (what OTA sends)."),
        "_esptool": attr.label(default = "//arduino/private:esptool", executable = True, cfg = "exec", allow_single_file = True),
        "_parttool": attr.label(default = "//arduino/parttool/cmd/gen_esp32part", executable = True, cfg = "exec"),
    },
)

def _arduino_upload_impl(ctx):
    fail("not implemented")  # TODO(pr-3): runnable script: esptool --chip <chip> --port "$@" write-flash <offset> <image>

arduino_upload = rule(
    implementation = _arduino_upload_impl,
    executable = True,
    doc = "`bazel run :<name> -- --port <device> [--baud <n>]` flashes `firmware` over serial with esptool.",
    attrs = {
        "firmware": attr.label(mandatory = True, allow_single_file = [".bin"]),
        "chip": attr.string(default = "esp32", values = CHIPS),
        "offset": attr.string(default = "0x0", doc = "0x0 for a merged esp32 image or an esp8266 image."),
        "_esptool": attr.label(default = "//arduino/private:esptool", executable = True, cfg = "exec", allow_single_file = True),
    },
)

def _arduino_ota_impl(ctx):
    fail("not implemented")  # TODO(pr-3): runnable script running //arduino/ota/cmd/arduino_ota with the app image

arduino_ota = rule(
    implementation = _arduino_ota_impl,
    executable = True,
    doc = "`bazel run :<name> -- --host <ip> [--port 3232] [--password <p>]` uploads the app image over the network (espota protocol, Go client).",
    attrs = {
        "firmware": attr.label(mandatory = True, allow_single_file = [".bin"], doc = "The app image (not the merged image)."),
        "_ota": attr.label(default = "//arduino/ota/cmd/arduino_ota", executable = True, cfg = "exec"),
    },
)

def arduino_project(
        name,
        srcs,
        target,
        core,
        chip = "esp32",
        deps = [],
        copts = [],
        bootloader = None,
        partitions_csv = None,
        boot_app0 = None,
        flash_mode = "dio",
        flash_freq = "40m",
        flash_size = "4MB",
        **kwargs):
    """A sketch as one thin target: expands to plain, individually usable targets.

    - `<name>_sketch`: cc_binary of `srcs` + `core` + `deps` (any configuration)
    - `<name>_elf`: cc_target_binary(target = target) — the ELF built with that cc.target's toolchain
    - `<name>`: arduino_firmware — the flashable image `<name>.bin` (esp32: merged, at 0x0)
    - `<name>_app`: arduino_firmware(merge = False) — the app image alone
    - `<name>_upload`: arduino_upload of `<name>` (bazel run, serial)
    - `<name>_ota`: arduino_ota of `<name>_app` (bazel run, network)
    """
    fail("not implemented")  # TODO(pr-3): expand into the six targets above
