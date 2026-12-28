"""Arduino firmware rules: thin wrappers over plain cc_* targets (#arduino n3).

Re-exported from //arduino:defs.bzl with:

    load("//arduino:firmware.bzl", _arduino_firmware = "arduino_firmware", _arduino_monitor = "arduino_monitor", _arduino_ota = "arduino_ota", _arduino_project = "arduino_project", _arduino_upload = "arduino_upload", _arduino_upload_monitor = "arduino_upload_monitor")
    arduino_firmware = _arduino_firmware
    arduino_upload = _arduino_upload
    arduino_ota = _arduino_ota
    arduino_monitor = _arduino_monitor
    arduino_upload_monitor = _arduino_upload_monitor
    arduino_project = _arduino_project
"""

load("@bazel_cc_hermetic//cc:defs.bzl", "cc_target_binary")
load("@cc_toolchains//:targets.bzl", "FAMILIES_WITH_OBJCOPY", "TARGET_FAMILIES")
load("@rules_cc//cc:cc_binary.bzl", "cc_binary")
load("//arduino:sketch.bzl", "arduino_sketch")

CHIPS = ["esp32", "esp32s2", "esp32s3", "esp8266"]

# The esp32 family: the chips whose images are laid out like a classic ESP32 Arduino flash
# image (esptool `--chip` takes the name as is).
_ESP32_FAMILY = ["esp32", "esp32s2", "esp32s3"]

# Where the second-stage bootloader sits in the merged image, by chip: 0x1000 on a classic ESP32,
# 0x1000 on an ESP32-S2, 0x0 on an ESP32-S3 (esptool's own flash offsets for the chips).
_BOOTLOADER_OFFSETS = {
    "esp32": "0x1000",
    "esp32s2": "0x1000",
    "esp32s3": "0x0",
}

# The image formats objcopy writes: the objcopy output target of each, keyed
# by the `image_format` name the macro takes.
_OBJCOPY_TARGETS = {
    "bin": "binary",
    "hex": "ihex",
}

def esp32_offsets(chip):
    """The esptool offsets of the pieces of an ESP32-family Arduino flash image.

    In the order the merged image assembles them: the second-stage bootloader (at the chip's
    bootloader offset), the partition table, the OTA data (boot_app0) and the application.
    """
    if chip not in _BOOTLOADER_OFFSETS:
        fail("unknown esp32-family chip %r; expected one of %s" % (chip, sorted(_BOOTLOADER_OFFSETS)))
    return [
        (_BOOTLOADER_OFFSETS[chip], "bootloader"),
        ("0x8000", "partitions"),
        ("0xe000", "boot_app0"),
        ("0x10000", "app"),
    ]

def _single_file(ctx, attr_name):
    """The one file the attr's target provides: the ELF or image the rule consumes."""
    info = getattr(ctx.attr, attr_name)[DefaultInfo]
    files = info.files.to_list()
    if len(files) == 1:
        return files[0]
    executable = info.files_to_run.executable
    if executable == None:
        fail("%s: %s must provide exactly one file" % (ctx.label, attr_name))
    return executable

def _required_file(ctx, attr_name, what):
    if not getattr(ctx.attr, attr_name):
        fail("%s: %s is required to build an %s image" % (ctx.label, attr_name, what))
    return _single_file(ctx, attr_name)

def _esptool_flash_args(args, flash_mode, flash_freq, flash_size):
    """The flash-parameter options esptool writes into the image header."""
    args.add("--flash-mode", flash_mode)
    args.add("--flash-freq", flash_freq)
    args.add("--flash-size", flash_size)

def _elf2image(ctx, esptool, chip, elf, outputs):
    """Runs `esptool elf2image` over an ELF.

    esp32: esptool writes the one file `--output` names. esp8266 (a version-1 image): esptool
    names every output after the flash offset it carries — the RAM segments' image at 0x00000,
    and the flash-resident IROM data at its load offset (0x1010 for an Arduino sketch) — so the
    files are moved to the names the rule declares (one output for an all-RAM ELF like eboot,
    two when the IROM data is kept out of the RAM image).
    """
    if chip in _ESP32_FAMILY:
        args = [
            "--chip",
            chip,
            "elf2image",
            "--flash-mode",
            ctx.attr.flash_mode,
            "--flash-freq",
            ctx.attr.flash_freq,
            "--flash-size",
            ctx.attr.flash_size,
            "--output",
            outputs[0].path,
            elf.path,
        ]
        ctx.actions.run(
            inputs = [elf],
            outputs = outputs,
            executable = esptool,
            arguments = args,
            mnemonic = "EsptoolElf2Image",
            progress_message = "esptool elf2image %s: %s" % (chip, elf.short_path),
        )
        return
    prefix = outputs[0].dirname + "/" + ctx.label.name + "_elf2image"
    command = "\"$1\" --chip \"$2\" \"$3\" --flash-mode \"$4\" --flash-freq \"$5\" --flash-size \"$6\" --output \"$7\" \"$8\"\n"
    command += "for f in \"$7\"0x*.bin; do\n  case \"$f\" in\n"

    # esptool names the outputs after the flash offsets they carry: the RAM
    # segments' image is the 0x00000 output, the IROM data the one at the
    # sketch's load offset.
    command += "    *0x00000.bin) mv \"$f\" \"$9\" ;;\n"
    command += "    *) mv \"$f\" \"${10}\" ;;\n"
    command += "  esac\ndone\n"

    # run_shell's arguments land as $0, $1, ... — $0 is a placeholder, so the
    # esptool path comes first and the plain values follow, in the order the
    # command's $-references read them.
    args = [
        esptool.path,
        chip,
        "elf2image",
        ctx.attr.flash_mode,
        ctx.attr.flash_freq,
        ctx.attr.flash_size,
        prefix,
        elf.path,
    ] + [output.path for output in outputs]
    ctx.actions.run_shell(
        inputs = [elf],
        outputs = outputs,
        tools = [esptool],
        command = command,
        arguments = args,
        mnemonic = "EsptoolElf2Image",
        progress_message = "esptool elf2image %s: %s" % (chip, elf.short_path),
    )

def _bootloader_image(ctx, bootloader):
    """The bootloader as an esptool image.

A 1.x core ships the bootloader already converted (a .bin); a 2.x core (arduino-esp32
2.0.14) ships only the ELF, and its own build converts it with `esptool elf2image`
(platform.txt's `recipe.hooks.prebuild.4.pattern`, with the flash parameters of the
build). The ELF is recognized by its name and converted here, with the rule's flash
mode/frequency/size — exactly the hook's invocation.
    """
    if not bootloader.basename.endswith(".elf"):
        return bootloader
    image = ctx.actions.declare_file(ctx.label.name + "_bootloader.bin")
    args = ctx.actions.args()
    args.add("--chip", ctx.attr.chip)
    args.add("elf2image")
    _esptool_flash_args(args, ctx.attr.flash_mode, ctx.attr.flash_freq, ctx.attr.flash_size)
    args.add("--output", image.path)
    args.add(bootloader.path)
    ctx.actions.run(
        inputs = [bootloader],
        outputs = [image],
        executable = ctx.executable._esptool,
        arguments = [args],
        mnemonic = "EsptoolBootloaderElf2Image",
        progress_message = "esptool elf2image bootloader: %s" % bootloader.short_path,
    )
    return image

def _firmware_esp32(ctx, elf):
    """The ESP32-family image: esptool elf2image, then the merged flash image for the chip."""
    chip = ctx.attr.chip
    offsets = esp32_offsets(chip)
    esptool = ctx.executable._esptool

    if not ctx.attr.merge:
        app = ctx.actions.declare_file(ctx.label.name + ".bin")
        _elf2image(ctx, esptool, chip, elf, [app])
        return app

    app = ctx.actions.declare_file(ctx.label.name + "_app_raw.bin")
    _elf2image(ctx, esptool, chip, elf, [app])

    partitions = _required_file(ctx, "partitions_csv", chip)
    bootloader = _required_file(ctx, "bootloader", chip)
    boot_app0 = _required_file(ctx, "boot_app0", chip)
    partitions_bin = ctx.actions.declare_file(ctx.label.name + "_partitions.bin")
    ctx.actions.run(
        inputs = [partitions],
        outputs = [partitions_bin],
        executable = ctx.executable._parttool,
        arguments = [partitions.path, partitions_bin.path],
        mnemonic = "GenEsp32Part",
        progress_message = "gen_esp32part: %s" % partitions.short_path,
    )

    merged = ctx.actions.declare_file(ctx.label.name + ".bin")
    args = ctx.actions.args()
    args.add("--chip", chip)
    args.add("merge-bin")
    args.add("--output", merged.path)
    _esptool_flash_args(args, ctx.attr.flash_mode, ctx.attr.flash_freq, ctx.attr.flash_size)
    pieces = {
        "bootloader": _bootloader_image(ctx, bootloader),
        "boot_app0": boot_app0,
    }
    for offset, attr in offsets:
        if attr == "app":
            args.add(offset, app.path)
        elif attr == "partitions":
            args.add(offset, partitions_bin.path)
        else:
            args.add(offset, pieces[attr].path)
    ctx.actions.run(
        inputs = [pieces["bootloader"], partitions_bin, boot_app0, app],
        outputs = [merged],
        executable = esptool,
        arguments = [args],
        mnemonic = "EsptoolMergeBin",
        progress_message = "esptool merge-bin: %s" % merged.short_path,
    )
    return merged

def _firmware_esp8266(ctx, elf):
    """The ESP8266 image: eboot at 0x0 and the app image at 0x1000, as elf2bin.py lays them out.

    esptool's version-1 elf2image keeps the IROM data out of the image (a second output), so
    the app image is assembled from esptool's outputs with the Go elf2bin tool: the IROM
    segment first — its position in the file is the flash offset its load address maps to —
    then the RAM segments, then the checksum; the eboot CRC goes over the whole file.
    """
    esptool = ctx.executable._esptool
    eboot = _required_file(ctx, "eboot", "esp8266")

    eboot_image = ctx.actions.declare_file(ctx.label.name + "_eboot_image.bin")
    _elf2image(ctx, esptool, "esp8266", eboot, [eboot_image])

    ram = ctx.actions.declare_file(ctx.label.name + "_ram.bin")
    irom = ctx.actions.declare_file(ctx.label.name + "_irom.bin")
    _elf2image(ctx, esptool, "esp8266", elf, [ram, irom])

    out = ctx.actions.declare_file(ctx.label.name + ".bin")
    args = ctx.actions.args()
    args.add("--eboot-image", eboot_image.path)
    args.add("--ram-image", ram.path)
    args.add("--irom-image", irom.path)
    args.add("--elf", elf.path)
    args.add("--out", out.path)
    ctx.actions.run(
        inputs = [eboot_image, ram, irom, elf],
        outputs = [out],
        executable = ctx.executable._elf2bin,
        arguments = [args],
        mnemonic = "Elf2Bin",
        progress_message = "elf2bin: %s" % out.short_path,
    )
    return out

def _arduino_firmware_impl(ctx):
    elf = _single_file(ctx, "binary")
    if ctx.attr.chip in _ESP32_FAMILY:
        out = _firmware_esp32(ctx, elf)
    else:
        out = _firmware_esp8266(ctx, elf)
    return [DefaultInfo(files = depset([out]))]

arduino_firmware = rule(
    implementation = _arduino_firmware_impl,
    doc = """Turns a sketch ELF into a flashable image `<name>.bin`.

esp32 / esp32s2 / esp32s3 (`chip`): `esptool elf2image --chip <chip>` → app image, then `esptool merge-bin`
with the bootloader (0x1000 on esp32 and esp32s2, 0x0 on esp32s3), the partition table built from `partitions_csv` by the Go gen_esp32part
(0x8000), `boot_app0` (0xe000) and the app (0x10000).

esp8266: no Python — the core's tools/elf2bin.py is NOT used. The image is assembled with the
Go elf2bin tool from esptool's own `elf2image --chip esp8266` outputs (a version-1 image), in
the layout elf2bin.py produces: the eboot bootloader image at 0x0 and the app image at 0x1000,
whose first segment is .irom0.text, loaded at 0x40200000 + its flash offset (0x1010 for an
Arduino sketch, so the segment's data sits at file offset 0x1010); the eboot CRC of the whole
file is stored at the offsets elf2bin.py's add_crc writes it to.""",
    attrs = {
        "binary": attr.label(mandatory = True, allow_single_file = True, doc = "The sketch ELF (e.g. a cc_target_binary)."),
        "chip": attr.string(default = "esp32", values = CHIPS, doc = "The target chip: esp32 (default), esp32s2, esp32s3 or esp8266; esptool --chip and the merged-image offsets follow it."),
        "bootloader": attr.label(allow_single_file = True, doc = "esp32: the core's bootloader .bin for the flash mode/frequency, or the ELF a 2.x core ships (converted with esptool elf2image)."),
        "partitions_csv": attr.label(allow_single_file = True, doc = "esp32: the partition table CSV (e.g. tools/partitions/default.csv)."),
        "eboot": attr.label(allow_single_file = True, doc = "esp8266: the core's bootloaders/eboot/eboot.elf, placed at 0x0."),
        "boot_app0": attr.label(allow_single_file = True, doc = "esp32: tools/partitions/boot_app0.bin."),
        "flash_mode": attr.string(default = "dio", values = ["qio", "qout", "dio", "dout"]),
        "flash_freq": attr.string(default = "40m", values = ["80m", "40m", "26m", "20m"]),
        "flash_size": attr.string(default = "4MB"),
        "merge": attr.bool(default = True, doc = "esp32: merge bootloader, partitions, boot_app0 and app into one image at 0x0. False: the app image alone (what OTA sends)."),
        "_esptool": attr.label(default = "//arduino/private:esptool", executable = True, cfg = "exec", allow_single_file = True),
        "_parttool": attr.label(default = "//arduino/parttool/cmd/gen_esp32part", executable = True, cfg = "exec"),
        "_elf2bin": attr.label(default = "//arduino/elf2bin/cmd/elf2bin", executable = True, cfg = "exec"),
    },
)

def _objcopy_image_impl(ctx):
    """Runs the target toolchain's own objcopy over the sketch ELF."""
    elf = _single_file(ctx, "binary")
    out = ctx.actions.declare_file(ctx.label.name + "." + ctx.attr.format)
    args = ctx.actions.args()
    args.add("-O", _OBJCOPY_TARGETS[ctx.attr.format])
    args.add(elf.path)
    args.add(out.path)
    ctx.actions.run(
        inputs = [elf],
        outputs = [out],
        executable = ctx.attr.objcopy[DefaultInfo].files_to_run,
        arguments = [args],
        mnemonic = "ObjcopyImage",
        progress_message = "objcopy -O %s: %s" % (ctx.attr.format, elf.short_path),
    )
    return [DefaultInfo(files = depset([out]))]

arduino_objcopy_image = rule(
    implementation = _objcopy_image_impl,
    doc = """Converts a sketch ELF into a plain image with the target toolchain's own objcopy.

`format = "bin"` writes a raw flash image (`objcopy -O binary`): the loadable
sections at their link addresses, back to back — for a Cortex-M sketch the
vector table first, word 0 the initial stack pointer, word 1 the reset
handler. `format = "hex"` writes an Intel HEX image (`objcopy -O ihex`), the
format nrfjprog and the UF2/DFU tools take.

`objcopy` must be the target toolchain's own tool — a `cc_tool` of the
`@cc_toolchains` hub (`@cc_toolchains//:objcopy_<target>`), never a host
objcopy. `arduino_project` wires it; only a direct caller of this rule spells
the label.
""",
    attrs = {
        "binary": attr.label(mandatory = True, allow_single_file = True, doc = "The sketch ELF (e.g. a cc_target_binary)."),
        "format": attr.string(default = "bin", values = sorted(_OBJCOPY_TARGETS.keys()), doc = "bin: a raw flash image (objcopy -O binary); hex: an Intel HEX image (objcopy -O ihex)."),
        "objcopy": attr.label(mandatory = True, executable = True, cfg = "exec", doc = "The target toolchain's own objcopy (a cc_tool of the @cc_toolchains hub, e.g. @cc_toolchains//:objcopy_stm32f411)."),
    },
)

def _launcher(ctx, command_line):
    """The launcher script of a runnable rule: the tool plus its image, run from the runfiles.

    `bazel run` starts the target with the working directory inside its runfiles tree (the main
    repository's directory), where every file's short path resolves — the same paths the
    `$(rootpath)` expansions of an sh_test's args use.
    """
    out = ctx.actions.declare_file(ctx.label.name)
    ctx.actions.write(
        output = out,
        is_executable = True,
        content = "\n".join([
            "#!/bin/sh",
            "# Generated by %s. Run with: bazel run %s -- <options>" % (ctx.label, ctx.label),
            "set -eu",
            command_line,
            "",
        ]),
    )
    return out

def _touch_upload_command(ctx, esptool, firmware):
    """The runner command of a `touch_1200bps` upload, up to (not including) the esptool options.

    `touch_upload.sh` touches the `--port` at 1200 bps, takes the upload port the touch tool
    reports and runs esptool on it with `--before no-reset`.
    """
    return "sh \"%s\" \"%s\" \"%s\" \"%s\" \"%s\" \"%s\"" % (
        ctx.file._touch_runner.short_path,
        ctx.executable._touch.short_path,
        esptool.short_path,
        ctx.attr.chip,
        ctx.attr.offset,
        firmware.short_path,
    )

def _arduino_upload_impl(ctx):
    firmware = _single_file(ctx, "firmware")
    esptool = ctx.executable._esptool
    files = [esptool, firmware]
    if ctx.attr.touch_1200bps:
        command_line = "exec %s \"$@\"" % _touch_upload_command(ctx, esptool, firmware)
        files.extend([ctx.executable._touch, ctx.file._touch_runner])
    else:
        command_line = "exec \"%s\" --chip \"%s\" \"$@\" write-flash \"%s\" \"%s\"" % (
            esptool.short_path,
            ctx.attr.chip,
            ctx.attr.offset,
            firmware.short_path,
        )
    launcher = _launcher(ctx, command_line)
    return [
        DefaultInfo(
            files = depset([launcher]),
            executable = launcher,
            runfiles = ctx.runfiles(files = files),
        ),
    ]

arduino_upload = rule(
    implementation = _arduino_upload_impl,
    executable = True,
    doc = """`bazel run :<name> -- --port <device> [--baud <n>]` flashes `firmware` over serial with esptool.

The extra arguments go to esptool, before its `write-flash` command: the image is flashed at
`offset` (0x0 for a merged esp32 image or an esp8266 image).

With `touch_1200bps = True` (a native-USB board such as the ESP32-S2 Lolin S2 Mini, which esptool
cannot reset through DTR/RTS) the launcher first touches `--port` at 1200 bps so the board reboots
into its ROM bootloader, waits up to 10 s for the upload port (the same name, or the single new
`/dev/cu.usbmodem*` / `/dev/ttyACM*` device) and runs esptool on it with `--before no-reset`.""",
    attrs = {
        "firmware": attr.label(mandatory = True, allow_single_file = [".bin"]),
        "chip": attr.string(default = "esp32", values = CHIPS),
        "offset": attr.string(default = "0x0", doc = "0x0 for a merged esp32 image or an esp8266 image."),
        "touch_1200bps": attr.bool(default = False, doc = "Touch the port at 1200 bps before esptool, for a native-USB board that esptool cannot reset (see above)."),
        "_esptool": attr.label(default = "//arduino/private:esptool", executable = True, cfg = "exec", allow_single_file = True),
        "_touch": attr.label(default = "//arduino/monitor/cmd/arduino_touch", executable = True, cfg = "exec"),
        "_touch_runner": attr.label(default = "//arduino/private:touch_upload.sh", allow_single_file = True),
    },
)

def _arduino_ota_impl(ctx):
    firmware = _single_file(ctx, "firmware")
    ota = ctx.executable._ota
    launcher = _launcher(
        ctx,
        "exec \"%s\" --file \"%s\" \"$@\"" % (ota.short_path, firmware.short_path),
    )
    return [
        DefaultInfo(
            files = depset([launcher]),
            executable = launcher,
            runfiles = ctx.runfiles(files = [ota, firmware]),
        ),
    ]

arduino_ota = rule(
    implementation = _arduino_ota_impl,
    executable = True,
    doc = "`bazel run :<name> -- --host <ip> [--port 3232] [--password <p>]` uploads the app image over the network (espota protocol, Go client).",
    attrs = {
        "firmware": attr.label(mandatory = True, allow_single_file = [".bin"], doc = "The app image (not the merged image)."),
        "_ota": attr.label(default = "//arduino/ota/cmd/arduino_ota", executable = True, cfg = "exec"),
    },
)

def _arduino_monitor_impl(ctx):
    monitor = ctx.executable._monitor
    launcher = _launcher(
        ctx,
        # The baud rate comes first: a `--baud` on the command line overrides it.
        "exec \"%s\" --baud \"%d\" \"$@\"" % (monitor.short_path, ctx.attr.baud),
    )
    return [
        DefaultInfo(
            files = depset([launcher]),
            executable = launcher,
            runfiles = ctx.runfiles(files = [monitor]),
        ),
    ]

arduino_monitor = rule(
    implementation = _arduino_monitor_impl,
    executable = True,
    doc = """`bazel run :<name> -- --port <device> [--baud <n>] [--timestamps] [--log <file>] [--reset]` is a serial monitor.

It copies the device output to stdout and forwards stdin lines to the device (Go tool
`//arduino/monitor/cmd/arduino_monitor`, pure Go). The port is opened without asserting DTR/RTS, so
the board is not reset; `--reset` resets it on purpose.""",
    attrs = {
        "baud": attr.int(default = 115200, doc = "The default baud rate; `--baud` on the command line overrides it."),
        "_monitor": attr.label(default = "//arduino/monitor/cmd/arduino_monitor", executable = True, cfg = "exec"),
    },
)

def _arduino_upload_monitor_impl(ctx):
    firmware = _single_file(ctx, "firmware")
    esptool = ctx.executable._esptool
    monitor = ctx.executable._monitor

    # The upload is `<name>_upload`'s command (esptool, chip, offset, image); `--port` and `--baud`
    # go to it and the monitor gets the same `--port`. A port that re-enumerates after the flash
    # (native USB) is waited for.
    files = [esptool, monitor, firmware]
    if ctx.attr.touch_1200bps:
        upload_line = "%s --port \"$port\" ${baud:+--baud \"$baud\"}" % _touch_upload_command(ctx, esptool, firmware)
        files.extend([ctx.executable._touch, ctx.file._touch_runner])
    else:
        upload_line = "\"%s\" --chip \"%s\" --port \"$port\" ${baud:+--baud \"$baud\"} write-flash \"%s\" \"%s\"" % (
            esptool.short_path,
            ctx.attr.chip,
            ctx.attr.offset,
            firmware.short_path,
        )
    script = "\n".join([
        "usage() { echo \"usage: bazel run %s -- --port <device> [--baud <upload baud>] [--monitor-baud <n>]\" >&2; exit 2; }" % ctx.label,
        "port=",
        "baud=",
        "monitor_baud=\"%d\"" % ctx.attr.monitor_baud,
        "while [ $# -gt 0 ]; do",
        "  case \"$1\" in",
        "    --port|--baud|--monitor-baud) [ $# -ge 2 ] || usage; value=\"$2\"; opt=\"$1\"; shift 2 ;;",
        "    --port=*|--baud=*|--monitor-baud=*) opt=\"${1%%=*}\"; value=\"${1#*=}\"; shift ;;",
        "    *) usage ;;",
        "  esac",
        "  case \"$opt\" in",
        "    --port) port=\"$value\" ;;",
        "    --baud) baud=\"$value\" ;;",
        "    --monitor-baud) monitor_baud=\"$value\" ;;",
        "  esac",
        "done",
        "[ -n \"$port\" ] || usage",
        upload_line,
        "exec \"%s\" --port \"$port\" --baud \"$monitor_baud\" --wait 10s" % monitor.short_path,
    ])
    launcher = _launcher(ctx, script)
    return [
        DefaultInfo(
            files = depset([launcher]),
            executable = launcher,
            runfiles = ctx.runfiles(files = files),
        ),
    ]

arduino_upload_monitor = rule(
    implementation = _arduino_upload_monitor_impl,
    executable = True,
    doc = """`bazel run :<name> -- --port <device> [--baud <n>] [--monitor-baud <n>]` flashes `firmware` as `<name>_upload` does, then monitors the same port.

`--baud` is the upload speed (esptool's `--baud`) and `--monitor-baud` the monitor's (default
`monitor_baud`). esptool resets the board when it is done, so the monitor starts on the new
application's first output without asserting DTR/RTS itself.""",
    attrs = {
        "firmware": attr.label(mandatory = True, allow_single_file = [".bin"]),
        "chip": attr.string(default = "esp32", values = CHIPS),
        "offset": attr.string(default = "0x0", doc = "0x0 for a merged esp32 image or an esp8266 image."),
        "monitor_baud": attr.int(default = 115200, doc = "The default monitor baud rate; `--monitor-baud` overrides it."),
        "touch_1200bps": attr.bool(default = False, doc = "Touch the port at 1200 bps and upload on the port that comes back, as `arduino_upload(touch_1200bps = True)` does. The monitor then waits for the application's port."),
        "_esptool": attr.label(default = "//arduino/private:esptool", executable = True, cfg = "exec", allow_single_file = True),
        "_touch": attr.label(default = "//arduino/monitor/cmd/arduino_touch", executable = True, cfg = "exec"),
        "_touch_runner": attr.label(default = "//arduino/private:touch_upload.sh", allow_single_file = True),
        "_monitor": attr.label(default = "//arduino/monitor/cmd/arduino_monitor", executable = True, cfg = "exec"),
    },
)

def _core_ld_scripts(core):
    """The linker-scripts filegroup that belongs to `core`'s repo and package.

    A core's `linkopts` pass the ESP-IDF linker scripts with `-T $(execpath ...)`; a dep's
    linkopts cannot add link inputs, so the linking binary declares them. Every core this
    module wires — a hand-written BUILD or board_gen's generated one — exposes them as
    `ld_scripts` next to the core target. The label is derived from the label as the caller
    wrote it and mapped in the caller's context (`native.package_relative_label`), so it lands
    in the core's repository whatever the mapping is.
    """
    if ":" in core:
        ld_scripts = core.rsplit(":", 1)[0] + ":ld_scripts"
    elif core.startswith("@") and "//" not in core:
        ld_scripts = core + "//:ld_scripts"
    else:
        ld_scripts = ":ld_scripts"
    return native.package_relative_label(ld_scripts)

def arduino_project(
        name,
        srcs,
        target,
        core,
        chip = "esp32",
        deps = [],
        copts = [],
        ld_scripts = None,
        bootloader = None,
        partitions_csv = None,
        boot_app0 = None,
        eboot = None,
        flash_mode = "dio",
        flash_freq = "40m",
        flash_size = "4MB",
        image_format = "esp",
        monitor_baud = 115200,
        upload_touch_1200bps = False,
        **kwargs):
    """A sketch as one thin target: expands to plain, individually usable targets.

    - `<name>_sketch`: cc_binary of `srcs` + `core` + `deps` (any configuration)
    - `<name>_elf`: cc_target_binary(target = target) — the ELF built with that cc.target's toolchain
    - `<name>`: the image — arduino_firmware (esp32: merged, at 0x0) or arduino_objcopy_image,
      by `image_format`
    - `<name>_app`: arduino_firmware(merge = False) — the app image alone
    - `<name>_upload`: arduino_upload of `<name>` (bazel run, serial)
    - `<name>_ota`: arduino_ota of `<name>_app` (bazel run, network)
    - `<name>_monitor`: arduino_monitor, a serial monitor at `monitor_baud` (bazel run)
    - `<name>_upload_monitor`: arduino_upload_monitor, `<name>_upload` then the monitor on the same port

    `upload_touch_1200bps = True` makes `_upload` and `_upload_monitor` touch the port at 1200 bps
    before esptool (a native-USB board such as the ESP32-S2 Lolin S2 Mini); see `arduino_upload`.

    The `_app`/`_upload`/`_ota`/`_monitor`/`_upload_monitor` targets exist only for `image_format = "esp"`.

    The other keyword arguments go to the sketch's cc_binary (`tags` and `visibility` excepted:
    the sketch is tagged `manual` so a plain `//...` build never links it in the host
    configuration). `ld_scripts` defaults to the core's own `ld_scripts` filegroup — see
    `_core_ld_scripts`. `image_format` picks the image targets: `esp` (the esptool images
    above, the default), `bin` / `hex` (`<name>` is objcopy output from the target's own
    toolchain — a raw flash image for `bin`, an Intel HEX image for `hex`; no `_app`,
    `_upload`, `_ota` or monitor targets), or `none` (only `_sketch` and `_elf`). `eboot` is the esp8266 bootloader (the core's
    bootloaders/eboot/eboot.elf), the esp32 rules ignore it.
    """
    if image_format not in ("esp", "bin", "hex", "none"):
        fail("arduino_project: unknown image_format %r; expected one of \"esp\", \"bin\", \"hex\", \"none\"" % image_format)
    tags = ["manual"] + list(kwargs.pop("tags", []))
    visibility = kwargs.pop("visibility", None)
    if ld_scripts == None:
        ld_scripts = [_core_ld_scripts(core)]

    # .ino sources are not C++ the compiler can take: they go through arduino_sketch, which
    # merges them the way the Arduino builder does (main file first, prototypes, #line). The
    # sketch's main file is `<name>.ino` when the srcs carry it, else the rule's default (the
    # first .ino).
    sketch_srcs = []
    ino_srcs = []
    for src in srcs:
        if src.endswith(".ino"):
            ino_srcs.append(src)
        else:
            sketch_srcs.append(src)
    if ino_srcs:
        sketch_kwargs = {}
        for src in ino_srcs:
            if src.rsplit(":", 1)[-1].rsplit("/", 1)[-1] == name + ".ino":
                sketch_kwargs["main"] = src
                break
        arduino_sketch(
            name = name + "_ino",
            srcs = ino_srcs,
            tags = tags,
            visibility = visibility,
            **sketch_kwargs
        )
        sketch_srcs.append(":" + name + "_ino")
    cc_binary(
        name = name + "_sketch",
        srcs = sketch_srcs,
        deps = [core] + list(deps),
        copts = copts,
        additional_linker_inputs = ld_scripts,
        tags = tags,
        visibility = visibility,
        **kwargs
    )
    cc_target_binary(
        name = name + "_elf",
        binary = ":" + name + "_sketch",
        target = target,
    )
    if image_format == "none":
        return
    if image_format == "esp":
        arduino_firmware(
            name = name,
            binary = ":" + name + "_elf",
            chip = chip,
            bootloader = bootloader,
            partitions_csv = partitions_csv,
            boot_app0 = boot_app0,
            eboot = eboot,
            flash_mode = flash_mode,
            flash_freq = flash_freq,
            flash_size = flash_size,
            visibility = visibility,
        )
        arduino_firmware(
            name = name + "_app",
            binary = ":" + name + "_elf",
            chip = chip,
            eboot = eboot,
            flash_mode = flash_mode,
            flash_freq = flash_freq,
            flash_size = flash_size,
            merge = False,
            visibility = visibility,
        )
        arduino_upload(
            name = name + "_upload",
            firmware = ":" + name,
            chip = chip,
            touch_1200bps = upload_touch_1200bps,
            visibility = visibility,
        )
        arduino_ota(
            name = name + "_ota",
            firmware = ":" + name + "_app",
            visibility = visibility,
        )
        arduino_monitor(
            name = name + "_monitor",
            baud = monitor_baud,
            visibility = visibility,
        )
        arduino_upload_monitor(
            name = name + "_upload_monitor",
            firmware = ":" + name,
            chip = chip,
            monitor_baud = monitor_baud,
            touch_1200bps = upload_touch_1200bps,
            visibility = visibility,
        )
        return
    if target not in TARGET_FAMILIES:
        fail("arduino_project: unknown cc.target '%s'; the workspace declares: %s" % (
            target,
            ", ".join(sorted(TARGET_FAMILIES.keys())) or "none",
        ))
    family = TARGET_FAMILIES[target]
    if family not in FAMILIES_WITH_OBJCOPY:
        fail("arduino_project: image_format = %r needs an objcopy in the target's toolchain, and the '%s' family provides none" % (
            image_format,
            family,
        ))
    arduino_objcopy_image(
        name = name,
        binary = ":" + name + "_elf",
        format = image_format,
        objcopy = Label("@cc_toolchains//:objcopy_" + target),
        visibility = visibility,
    )
