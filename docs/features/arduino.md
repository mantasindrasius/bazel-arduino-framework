# Arduino

## Overview

The module ships a generator for Arduino cores and a rule for third-party
Arduino libraries. `board_gen` reads a core's `boards.txt` and `platform.txt`
exactly as arduino-cli does and writes the core's `BUILD` file plus the
matching `cc.target` flags, for any board id and any menu option, in the 1.x,
2.x and 3.x core layouts and in the recipe-driven layout the STM32duino core
uses (its defines and include directories live in the compile recipe's flags
section, its linker scripts and libraries in the combine recipe). A core whose
linking hooks preprocess its linker
scripts with the toolchain's compiler (the ESP8266 shape) gets one
`prelink_ld` target per script in the generated BUILD, and its `-T` options
name those targets. A core whose `-T` linker script pulls its siblings in
with `INCLUDE` (the Adafruit nRF52 shape — ld searches INCLUDE files in the
current directory and the `-L` directories only) gets all the scripts copied
into one flat `:ld_dir` tree artifact the link `-L`s, and a git submodule of
the core (empty in the release archive) is mapped with `--submodule` onto the
label pinned at its commit — the generated BUILD declares `:core_headers`,
the core's headers-only view, for the mapped library to compile against.
`arduino_library` wraps a third-party library as a
`cc_library` following the Arduino library layout. An Arduino sketch written
in the `.ino` dialect gets the same treatment the Arduino builder gives it:
`arduino_sketch` merges a sketch's `.ino` files into one C++ source (the main
file first, prototypes for the functions it defines, `#line` directives back
to the sources), and `arduino_project` takes `.ino` entries in its `srcs` and
runs the conversion for them. `arduino_firmware` turns a
sketch ELF into a flashable image with a hermetic esptool, `arduino_objcopy_image`
writes a plain bin/hex image with the target toolchain's own objcopy, and the
thin `arduino_project` macro gives a sketch one target that expands to the ELF,
the image (`image_format`: esptool, plain bin/hex, or none) and runnable
serial-upload and OTA targets for the esptool format. The generation is a tool
the developer runs, not a repository rule: its output is reviewed and checked
in, so builds never parse Arduino files.

## Technical Context

### Problem Statement

An Arduino core ships its compiler and link flags as `platform.txt` recipes
and per-board `boards.txt` properties; hand-writing a Bazel `BUILD` file from
them is error-prone (~300 lines for arduino-esp32 1.0.6), per-board, and does
not scale to menu options. Generators that take boards from `variants/` folder
names and always apply the first menu option cannot express a board's real
configuration.

### Target Consumers

- **Consumer type**: a firmware project cross-compiling with an
  Arduino/ESP32 gcc toolchain registered by this module.
- **Integration point**: the consumer runs `bazel run` once per core/board,
  checks the generated `BUILD` file in, and names the core and its flags in
  `MODULE.bazel` (`cc.target`) and `BUILD` files.

### Hermeticity

The generated file names no host path and no `external/…` path: `-L` search
directories are resolved at generation time into repo-relative inputs
(`cc_import`s and an `sdk_libs` filegroup), and `-T`/`-l` resolve to
`$(execpath)`/`$(locations)` expressions over declared prerequisites. `-O*`
and `-g*` flags are left to Bazel's compilation mode. Go is compiled by
`rules_go`'s toolchain; the tool's dependencies come from `go_deps` pinned in
`go.sum`.

## Requirements

### Core Capabilities

- `board_gen` parses `boards.txt` and `platform.txt` with the arduino-cli
  parser (`github.com/arduino/go-properties-orderedmap`), applying menu
  options and expanding property references and `{name}` recipes the way
  arduino-cli does before running them.
- Every board defined in `boards.txt` is generatable — by its board id, not a
  `variants/` folder name — with any of its menu options selectable; an unset
  menu takes its default (the first listed option, Arduino's semantics) and
  the chosen options are recorded in the output.
- Three core layouts: 1.x (flat `platform.txt`), 2.x (inline chip keys
  `compiler.*.flags.<chip>`, `build.memory_type = {build.boot}_qspi`, SDK
  under `tools/sdk/<chip>/`), 3.x (`@{compiler.sdk.path}/flags/*` response
  files).
- The recipe-driven layout (STM32duino 3.1.0): a core that defines no
  `compiler.cpreprocessor.flags` and no `compiler.c.elf.libs` — its defines
  and include directories live in the compile recipe's flags section
  (`{build.info.flags}`, `{compiler.stm.extra_include}`,
  `{compiler.arm.cmsis.c.flags}`), its linker scripts come from
  `-Wl,--default-script`/`-Wl,--script` and its libraries from `-l` entries
  in `recipe.c.combine.pattern`. The board's `build.mcu`/`build.variant` can
  come from a menu (`pnum`), the platform's architecture is passed with
  `--arch` when it is not the mcu (cortex-m4 boards, architecture `stm32`),
  and include directories under a tool package outside the core
  (`{runtime.tools.<name>.path}`, the CMSIS packs and the core's
  `cores/arduino/api` submodule) are carried as deps on the BUILD labels
  `--tool` maps them to. A recipe-driven core's macro values keep their
  quotes and are re-escaped for Bazel; the ESP cores' tokenizing drops them,
  the behaviour their goldens pin. A git submodule of the core is mapped the
  same way (`--submodule <dir>=<label>`): its directory is empty in the
  release archive, so the mapping wins before the existence check, and the
  generated BUILD declares the core's headers-only view (`:core_headers`)
  the mapped library's compiles depend on.
- `arduino_library` detects the library layout the Arduino builder does:
  `src/` present (1.5 format: recursive under `src/`, include dir `src`),
  otherwise the legacy flat layout (root plus `utility/`, include dirs `.`
  and `utility`). In both layouts the `hdrs` globs count `.h`, `.hh`, `.hpp`
  and `.inl` files as headers — everything the Arduino builder does not
  compile (`.c`, `.cpp`, `.S`) that a source can include — so libraries
  keeping their code in `.hpp` (Arduino-IRremote 4.x) build.

### Developer Experience

- `--list-boards` lists every `boards.txt` board id with its name and variant.
- An unknown board, menu or option fails with a message naming it (and the
  options available for a menu).
- The tool prints the `cc.target` `copts`/`cxxopts` snippet to paste into the
  consumer's `MODULE.bazel`; C-only flags are listed in a comment
  (`cc.target` has no C-only attribute).

## API

### The generator

```sh
bazel run @bazel_arduino_framework//arduino:board_gen -- \
    --core <dir> --board <id> [--menu <menu>=<option> ...] \
    [--arch <arch>] [--tool <name>=<label> ...] [--submodule <dir>=<label> ...] \
    [--cc-target <name>] [--list-boards] --out <file>
```

- `--core` — the extracted core package's directory (holds `boards.txt` and
  `platform.txt`).
- `--board` — a `boards.txt` board id.
- `--menu` — a menu option to select, as `<menu>=<option>`, repeatable.
- `--arch` — the platform's architecture (the `ARDUINO_ARCH_<arch>` define);
  default: the upper-cased `build.mcu`, the ESP cores' convention. A platform
  whose architecture is not its mcu (STM32duino) passes it.
- `--tool` — the BUILD label providing a tool package's headers, as
  `<name>=<label>`, repeatable: an include directory under
  `{runtime.tools.<name>.path}` is outside the core and is carried as a dep
  on the label. An include directory that names an unmapped tool is an error
  naming the tool, not a broken include path.
- `--submodule` — the BUILD label pinned at a git submodule of the core, as
  `<dir>=<label>`, repeatable: the submodule's directory is empty in the
  release archive, so include directories under it are carried as a dep on
  the label before the existence check, and the generated BUILD file declares
  `:core_headers` for the label's `cc_library` to depend on.
- `--cc-target` — the consumer's `cc.target` the core is built for: its
  toolchain runs the core's prelink hooks (required when the core
  preprocesses linker scripts, `recipe.hooks.linking.prelink.*`), and the
  generated `:core` carries that target's constraint value
  `@cc_toolchains//:target_<name>` as its `target_compatible_with`, so
  every library that depends on the core is skipped as incompatible on a
  platform built for another target instead of failing there (see
  [Generated cores and target compatibility](#generated-cores-and-target-compatibility)).
- `--list-boards` — list the boards of `--core` instead of generating.
- `--out` — the `BUILD` file to write (required unless `--list-boards`).

The generated `BUILD` file contains `:core` (core + variant sources, SDK
headers, the recipe's defines and includes, the recipe's link group over the
SDK archives, `alwayslink`), `:ld_scripts`, `:sdk_libs`, one `cc_import` per
resolved prebuilt SDK library, and one `cc_library` per bundled
`libraries/<name>`. Generated with `--cc-target`, `:core` (and `:core_headers`,
which every bundled library depends on) carries
`target_compatible_with = ["@cc_toolchains//:target_<name>"]` — see
[Generated cores and target compatibility](#generated-cores-and-target-compatibility).
When a core has mapped submodules it also declares
`:core_headers` — the core's headers-only view the mapped libraries compile
against, since `:core` itself depends on them — and emits the legacy-layout
bundled libraries (headers at the library root, deps on `:core_headers` and
the submodule labels) beside the 1.5-layout ones; a `-l` the recipes name but
the core never ships, whose search directory lies under a mapped tool's path
(the `-larm_cortexM4lf_math` of the Adafruit CMSIS-DSP recipes), emits no
broken flag — the mapped tool's label joins `:core`'s deps instead. When a
linker script pulls its siblings in with `INCLUDE`, the generated file copies
every script into one flat `:ld_dir` tree artifact (`file_dir`): the link
`-L`s it and takes the `-T` script out of it. On a recipe-driven core the
defines and include
directories come from the compile recipe's flags section, a macro value keeps
its quotes (re-escaped for Bazel's `$(...)`-safe quoting), the tool-package
include directories arrive as deps on the labels `--tool` mapped them to, and
the bundled libraries' and system tree's headers are declared as hdrs of
their own globs (the SrcWrapper shims include the HAL driver sources
textually). The `cc.target` snippet comes from `compiler.c.flags` and
`compiler.cpp.flags`; a token that still holds an unexpanded builder
placeholder (`@{build.path}/sketch/build.opt` of the recipe-driven cores —
the Arduino builder writes that file when it runs the recipe) is dropped, not
carried as a literal copt. A core with prelink hooks also gets a `prelink_tool`
alias (the `cc.target`'s compiler, selected per exec host from the
`@cc_toolchains` hub) and one `prelink_ld` target per hooked linker script:
the rule preprocesses the script the way the core's hook does
(`gcc -CC -E -P` with the hook's flags), rewrites every `INCLUDE` reference
it can resolve to the actual path of the file it names (a Bazel link action
has neither the Arduino build directory nor the combine recipe's `-L` search
paths), normalizes the irom0/flash input-section rules that key on the
Arduino builder's object-file names to Bazel's, and keeps the SDK and
toolchain archives the scripts leave in IRAM out of the wildcard. The
board's `-T` options name the generated targets, so the link carries the
scripts like the core's own. It also exports the inputs a consumer needs downstream:
a `core_dir` filegroup over the whole extracted core (what a tool or test
that re-runs the generator reads), the core's own `boards.txt` and
`platform.txt`, and the firmware inputs (`bootloader`, `partitions_csv`,
`boot_app0`, `eboot`) the board's build assembles.

### Generated cores and target compatibility

A core generated with `--cc-target <name>` carries the hub's constraint
value for that target, `@cc_toolchains//:target_<name>`, as the
`target_compatible_with` of its `:core` (and `:core_headers`). A plain
`cc_library` that depends on the core needs no hand-written compatibility:
it is skipped as incompatible on any platform built for another target, and
fails no longer under the wrong toolchain — the failure behind issue #34,
where a library on the ESP8266 core was built for the host (or for the esp32
toolchain) and died inside the core's headers.

Two consumer requirements follow:

- **A host build needs a host toolchain.** Bazel resolves a target's
  toolchains before it checks its dependencies' compatibility, so a module
  that uses a generated core and runs `bazel build //...` on the host must
  register a host toolchain, or core-dependent libraries fail analysis with
  `No matching toolchains found` instead of being skipped as incompatible.
  `examples/arduino_esp8266` does this with the zig host targets.
- **A custom platform built for the core's target must carry the
  constraint value.** A `platform()` of only cpu and os does not carry
  `@cc_toolchains//:target_<name>`, so a core generated for that target is
  incompatible with it and its dependents are skipped; add the value to the
  platform's `constraint_values`, or use the hub's
  `@cc_toolchains//:<target>` platform (see
  [Selecting a toolchain by name](https://github.com/mantasindrasius/bazel-cc-hermetic/blob/main/docs/features/toolchains.md#selecting-a-toolchain-by-name)).

### The rule

- `arduino_library(name, deps, copts, defines, visibility)` — the library
  repository's `BUILD` file (e.g. an `http_archive`'s
  `build_file_content`), layout detected as above; `deps` names other
  libraries and the core (`@<core>//:core`).   An absent `utility/` directory
  or a library without sources is a normal library, not an error — the
  layout-detection and source globs tolerate empty results.

### .ino sketches

An Arduino sketch may be written in the `.ino` dialect, where `setup()` and
`loop()` are defined without declarations and may call functions defined
later in the same file or in another tab. The compiler cannot take `.ino`
sources as they are, so the Arduino builder preprocesses them before
compiling; this module runs the same conversion:

- `arduino_sketch(name, srcs, main = None)` — writes `<name>.cpp`, the C++
  source of the sketch's `.ino` files (`srcs`, all `.ino`), for a
  `cc_binary`'s `srcs`. `main` is the sketch's main file; it defaults to the
  `srcs` entry named `<name>.ino`, else the first entry.
- The conversion (the Go package `//arduino/sketch`, its CLI
  `//arduino/sketch/cmd/ino_to_cpp`) follows the Arduino builder's
  preprocessing:
  1. The files are concatenated in the builder's order — the main file
     first, the rest sorted by base name — with `#include <Arduino.h>` in
     front.
  2. Every function **defined** at brace depth 0 (outside any namespace,
     class, struct, enum or extern block) whose prototype does not already
     appear in the merged text gets one, inserted before the first function
     definition. The prototype carries the qualifiers that precede the
     definition (`static`, `inline`). A function with a default argument and
     a template function get none (the builder skips them too). The scanner
     ignores comments, string and char literals and preprocessor lines.
  3. `#line` directives follow the concatenation and the inserted
     prototypes, so compiler messages point back at the `.ino` files.
- `arduino_project(srcs = [...])` — `.ino` entries of `srcs` are split out
  into an `arduino_sketch` target `<name>_ino` (main file `<name>.ino` when
  `srcs` carries it, else the first `.ino`) and the generated `.cpp` joins
  the non-`.ino` sources of `<name>_sketch`. Library auto-detection from
  `#include` is out of scope — the Arduino builder discovers libraries from
  a sketch's includes, here `deps` stay explicit.
- **Limits**: the prototype scanner is not a C++ parser — no ctags and no
  new dependency, the same trade the Arduino builder's own prototype step
  makes — so a function defined through unusual syntax (a function pointer
  as return type, a macro that expands to a definition) may get no
  prototype, and a sketch that calls it before its definition fails to
  compile.

### External libraries

A third-party Arduino library is pinned once and built twice from the same
archive:

- **Pin**: one `http_archive` per workspace, `build_file_content` naming a
  checked-in `BUILD` file beside the sketch, pinned with `sha256`.
- **For the board**: `arduino_library` compiles the library's sources
  against the core — `deps` names `@<core>//:core` and any bundled core
  library the headers include (RadioLib's `Module.h` includes `SPI.h`, so
  the ESP32 example's `:radiolib` also deps on `@<core>//:SPI`). The sketch
  reaches it through `arduino_project`'s `deps`.
- **For the host**: a plain `cc_library` over the same sources in the same
  `BUILD` file. A library that selects its platform on the `ARDUINO` macro
  needs no patch — RadioLib's `BuildOpt.h` falls back to its "Generic"
  platform when `ARDUINO` is not defined, and the caller supplies the
  hardware abstraction instead. A `cc_test` then runs the library's driver
  against an emulated peripheral: `examples/arduino_lora` drives RadioLib's
  SX1276 through a `RadioLibHal` at the SPI-register level and asserts the
  datasheet's behaviour (chip found on `begin()`, the datasheet formula's
  time on air, the payload bytes landing in the FIFO).
- **Reproducibility**: a library whose sources expand `__DATE__`/`__TIME__`
  embeds the wall-clock date unless the toolchain family redacts the macros.
  Every family redacts by default — clang, gcc and zig alike — so a sketch
  needs no consumer-side `copts` for it; zig's driver rejects the macros'
  expansion outright in `-c opt` without the redaction, which is why the
  zig family carries the same three flags.

### Firmware, flashing and OTA

- `arduino_firmware(name, binary, chip = "esp32", bootloader,
  partitions_csv, boot_app0, eboot, flash_mode = "dio", flash_freq = "40m",
  flash_size = "4MB", merge = True)` — turns a sketch ELF
  (`binary`, e.g. a `cc_target_binary`) into the flashable image
  `<name>.bin`:
  - **esp32** / **esp32s2** / **esp32s3** (the `chip`; any other value is rejected by the
    attr): `esptool elf2image --chip <chip>` writes the app image, then
    `esptool merge-bin --chip <chip>` assembles the flash image — the
    bootloader at 0x1000 on `esp32` and `esp32s2` and at 0x0 on `esp32s3`, the partition table built from `partitions_csv` by the Go
    `gen_esp32part` at 0x8000, `boot_app0` at 0xe000 and the app at 0x10000.
    `merge = False` yields the app image alone (what OTA sends).
  - **bootloader**: a 1.x core ships it already converted (a `.bin`, passed
    through unchanged); a 2.x core (arduino-esp32 2.0.14) ships only an ELF,
    which the rule converts with `esptool elf2image` and the rule's flash
    mode/frequency/size — the invocation of the core's own prebuild hook
    (`recipe.hooks.prebuild.4.pattern`).
  - **esp8266**: no Python. The core's `tools/elf2bin.py` is not used; the
    image is assembled by the Go `elf2bin` tool from esptool's own
    `elf2image --chip esp8266` outputs (a version-1 image) in the layout
    `elf2bin.py` produces: the `eboot` bootloader image at 0x0, the app image
    at 0x1000 with `.irom0.text` first (its load address maps to its flash
    offset), and the eboot CRC over the whole file.
- `arduino_upload(name, firmware, chip = "esp32", offset = "0x0")` —
  `bazel run :<name> -- --port <device> [--baud <n>]` flashes the image over
  serial with the hermetic esptool, passing `--chip <chip>` (`offset` is 0x0
  for a merged esp32 / esp32s2 / esp32s3 image or an esp8266 image). Extra arguments go to esptool.
  **`touch_1200bps = True`** (default `False`) is for a native-USB board — an
  ESP32-S2 such as the Lolin S2 Mini, or any board whose USB is the chip's own
  CDC port — that esptool cannot reset through DTR/RTS. The launcher then
  (1) opens `--port` at 1200 baud with DTR low and closes it (the arduino-esp32
  CDC code reboots into the ROM bootloader on that line coding; the Go tool
  `//arduino/monitor/cmd/arduino_touch`, `touch 1200 bps on <port>`), (2) waits
  up to 10 s for the port to vanish and an upload port to appear — the same path
  when it comes back, else the single new `/dev/cu.usbmodem*` (macOS) or
  `/dev/ttyACM*` (Linux) device; none, or several, is an error — and
  (3) runs esptool on that port with `--before no-reset` (`upload port <port>`),
  keeping the default `--after hard-reset`. `--port` is required. Use it only
  where the board's boards.txt has `upload.use_1200bps_touch=true`. The
  **first** flash of a board that runs no Arduino sketch (a blank or foreign
  firmware) still needs the manual BOOT + RST sequence, because there is no
  sketch to react to the touch.
- `arduino_ota(name, firmware)` — `bazel run :<name> -- --host <ip>
  [--port 3232] [--password <p>]` uploads the app image over the network
  (espota protocol; the client is the Go tool `//arduino/ota/cmd/arduino_ota`,
  not `espota.py` — no Python on any host).
- `arduino_monitor(name, baud = 115200)` — `bazel run :<name> -- --port <device>
  [--baud <n>] [--timestamps] [--log <file>] [--reset]` is a serial monitor
  (the pure-Go tool `//arduino/monitor/cmd/arduino_monitor`: termios through
  the stdlib `syscall`, no cgo, darwin and linux). It copies device output to
  stdout (`--timestamps` prefixes each line with `HH:MM:SS.mmm`, `--log`
  appends it to a file too), forwards stdin lines to the device, and exits on
  SIGINT/SIGTERM or when the device goes away. The port is opened raw 8N1
  **without asserting DTR/RTS**: on ESP32 boards those lines drive EN and IO0,
  so a terminal that raises them resets the board on every attach. `--reset`
  is the explicit reset (RTS pulses EN the way esptool's hard reset does).
- `arduino_upload_monitor(name, firmware, chip = "esp32", offset = "0x0",
  monitor_baud = 115200)` — `bazel run :<name> -- --port <device> [--baud <n>]
  [--monitor-baud <n>]` runs the upload exactly as `arduino_upload` does
  (same esptool, chip, offset; `--baud` is the upload speed), then starts the
  monitor on the same `--port`, waiting up to 10 s for a port that
  re-enumerates after the flash (native USB). `touch_1200bps = True` works as
  for `arduino_upload`; the monitor then waits for the application's port to
  come back after esptool's reset, which can have another name than the
  bootloader's.
- `arduino_objcopy_image(name, binary, format = "bin", objcopy)` — converts a
  sketch ELF into a plain image with the **target toolchain's own objcopy**
  (never a host objcopy): `format = "bin"` is `objcopy -O binary` (a raw
  flash image: the loadable sections at their link addresses — for a
  Cortex-M sketch the vector table first, word 0 the initial stack pointer,
  word 1 the reset handler), `format = "hex"` is `objcopy -O ihex` (an
  Intel HEX image, the format nrfjprog and the UF2/DFU tools take).
  `objcopy` is a `cc_tool` of the `@cc_toolchains` hub —
  `@cc_toolchains//:objcopy_<target>`, the per-target alias the hub
  generates (see [Toolchains](https://github.com/mantasindrasius/bazel-cc-hermetic/blob/main/docs/features/toolchains.md)); only a direct caller of the
  rule spells the label, `arduino_project` wires it.
- `arduino_project(name, srcs, target, core, chip = "esp32", deps, copts,
  ld_scripts, bootloader, partitions_csv, boot_app0, eboot, flash_mode,
  flash_freq, flash_size, image_format = "esp", monitor_baud = 115200, upload_touch_1200bps = False, …)` — a sketch as one thin
  target. It expands to plain, individually usable targets:
  - `<name>_sketch`: `cc_binary` of the non-`.ino` entries of `srcs`
    (`.ino` entries go through `arduino_sketch`, see
    [.ino sketches](#ino-sketches)) + `core` + `deps` (any configuration)
  - `<name>_elf`: `cc_target_binary(target = target)` — the ELF built with
    that `cc.target`'s toolchain
  - `<name>`: the image, by `image_format` — `arduino_firmware` (the
    flashable image `<name>.bin`) for `"esp"`, or `arduino_objcopy_image`
    (`<name>.bin` raw, or `<name>.hex`) for `"bin"` / `"hex"`
  - `<name>_app`: `arduino_firmware(merge = False)` — the app image alone
  - `<name>_upload`: `arduino_upload` of `<name>` (serial)
  - `<name>_ota`: `arduino_ota` of `<name>_app` (network)
  - `<name>_monitor`: `arduino_monitor` at `monitor_baud` (serial)
  - `<name>_upload_monitor`: `arduino_upload_monitor` of `<name>` (upload,
    then monitor)

  `image_format` picks the image targets: `"esp"` (the esptool images
  above, the default — today's behaviour, and the only format with
  `_app`/`_upload`/`_ota`/`_monitor`/`_upload_monitor` targets), `"bin"` / `"hex"` (objcopy output from
  the target's own toolchain; no `_app`, `_upload` or `_ota` targets —
  serial upload of a raw image is out of scope), or `"none"` (only
  `_sketch` and `_elf`). An `image_format` that needs an objcopy on a
  target whose compiler family has none (zig) fails at loading with a
  message that names the family.

  The other keyword arguments go to the sketch's `cc_binary`. `ld_scripts`
  defaults to the core's own `ld_scripts` filegroup (a core's `linkopts` pass
  the ESP-IDF linker scripts with `-T $(execpath …)`; a dep's `linkopts`
  cannot add link inputs, so the sketch declares them). `eboot` is the
  esp8266 bootloader (the core's `bootloaders/eboot/eboot.elf`), placed at
  0x0 of the image; the esp32 rules ignore it.

The esptool standalone binaries (v5.7.0, one `http_archive` per host:
linux-x86_64, macos-aarch64, macos-x86_64, each pinned with `sha256`) are
selected by the exec platform; a host downloads only its own archive.

### Module dependencies this feature adds

`rules_go` and `gazelle` are public `bazel_dep`s of `bazel_arduino_framework`;
`go_deps` pulls the two Arduino Go modules (pinned in `go.sum`).

## Integration Example

```sh
# once, in the workspace that vendors the core:
bazel run @bazel_arduino_framework//arduino:board_gen -- \
    --core external/esp32_core --board esp32 \
    --menu PartitionScheme=min_spiffs --out esp32_core.BUILD
```

```starlark
# MODULE.bazel — the cc.target snippet the tool prints, pasted:
cc.target(
    name = "esp32",
    compiler = "esp32_gcc",
    triple = "xtensa-esp32-elf",
    copts = [
        "-ffunction-sections",
        "-fdata-sections",
        "-mlongcalls",
        "-nostdlib",
    ],
    cxxopts = [
        "-std=gnu++11",
        "-fexceptions",
    ],
    linkopts = [...],  # from the generated BUILD file's :core linkopts
)
```

```starlark
# BUILD.bazel — a sketch against the generated core:
cc_binary(
    name = "blink",
    srcs = ["blink.cpp"],
    deps = ["@esp32_core//:core"],
)
```

```starlark
# BUILD.bazel — the same sketch as one thin target, flashable and uploadable:
arduino_project(
    name = "blink",
    srcs = ["blink.cpp"],
    target = "esp32",
    core = "@esp32_core//:core",
    bootloader = "@esp32_core//:tools/sdk/bin/bootloader_dio_40m.bin",
    partitions_csv = "@esp32_core//:tools/partitions/default.csv",
    boot_app0 = "@esp32_core//:tools/partitions/boot_app0.bin",
)
# bazel build :blink            → the flashable image blink.bin (merged, at 0x0)
# bazel run :blink_upload -- --port /dev/ttyUSB0
# bazel run :blink_ota -- --host 192.168.1.42
# bazel run :blink_monitor -- --port /dev/ttyUSB0 --timestamps
# bazel run :blink_upload_monitor -- --port /dev/ttyUSB0
```

A worked example lives in [`examples/arduino_esp32`](../../examples/arduino_esp32):
its `esp32_core.generated.BUILD` is checked in and an `sh_test` fails when it
drifts from what the tool would write today.

An ESP32-S3 board (the Heltec WiFi LoRa 32 V3, say) is the same shape with
`chip = "esp32s3"` on `arduino_project`: the bootloader lands at 0x0 of the
merged image, `--chip esp32s3` goes to every esptool call (app image,
bootloader image, merge, upload), and the toolchain is Espressif's
`xtensa-esp32s3-elf`. See [`examples/arduino_esp32s3`](../../examples/arduino_esp32s3):
`board_gen --board heltec_wifi_lora_32_V3 --cc-target esp32s3` wrote its
checked-in `core.BUILD`, the flash parameters are the board's (`dio`, `80m`,
`8MB`, `default_8MB.csv`) and the bootloader is `bootloader_qio_80m.elf`.

An ESP32-S2 board (the Lolin S2 Mini) uses `chip = "esp32s2"`: the bootloader
sits at 0x1000 of the merged image (like a classic ESP32), `--chip esp32s2`
goes to every esptool call, and the toolchain is Espressif's
`xtensa-esp32s2-elf`. See [`examples/arduino_esp32s2`](../../examples/arduino_esp32s2):
`board_gen --board lolin_s2_mini --cc-target esp32s2` wrote its checked-in
`core.BUILD`, the flash parameters are the board's (`dio`, `80m`, `4MB`,
`default.csv`) and the bootloader is `bootloader_qio_80m.elf`.

The S2 has native USB (CDC) and no USB-serial chip, so esptool cannot reset it
through DTR/RTS. The example therefore sets `upload_touch_1200bps = True`: the
`_upload` and `_upload_monitor` launchers touch the port at 1200 bps so the
running sketch reboots into the ROM download mode, then flash on the port that
comes back (`--before no-reset`, see `arduino_upload`). The first flash of a
blank board still needs the manual sequence: hold BOOT (GPIO0), tap RST, and the
board shows up as `/dev/cu.usbmodem*`.

The same shape works on arduino-esp32 2.0.14, whose 2.x layout keeps its
flags inline in `platform.txt` (`.esp32` chip keys) and ships its bootloader
only as an ELF:

```sh
# once, in the workspace that vendors the core:
bazel run @bazel_arduino_framework//arduino:board_gen -- \
    --core external/esp32_core --board esp32 \
    --menu PartitionScheme=default --out core.BUILD
```

```starlark
# BUILD.bazel — a WiFi + PubSubClient sketch as one thin target; the ELF
# bootloader is converted by arduino_firmware, the 1.x .bin path unchanged:
arduino_project(
    name = "sketch",
    srcs = ["src/main.cpp"],
    target = "esp32",
    core = "@esp32_core//:core",
    deps = ["@pubsubclient", "@esp32_core//:WiFi"],
    bootloader = "@esp32_core//:tools/sdk/esp32/bin/bootloader_qio_80m.elf",
    partitions_csv = "@esp32_core//:tools/partitions/default.csv",
    boot_app0 = "@esp32_core//:tools/partitions/boot_app0.bin",
    flash_mode = "qio",
    flash_freq = "80m",
)
```

A second worked example lives in
[`examples/arduino_esp32_2x`](../../examples/arduino_esp32_2x): the
generated 2.0.14 core BUILD is checked in, an `sh_test` fails when it drifts
from what the tool would write today, and the sketch links PubSubClient v2.8
(src-layout library, no `utility/`) and the SDK's WiFi stack into a
flashable image.

The same shape works on the ESP8266 core (3.0.2, 1.x layout), whose
`recipe.hooks.linking.prelink.*` preprocess its linker scripts with the
toolchain's compiler — the generation names the `cc.target` that runs them,
and the sketch passes the core's `eboot` bootloader:

```sh
# once, in the workspace that vendors the core:
bazel run @bazel_arduino_framework//arduino:board_gen -- \
    --core external/esp8266_core --board nodemcuv2 \
    --menu eesz=4M2M --cc-target esp8266 --out core.BUILD
```

```starlark
# MODULE.bazel — the cc.target snippet the tool prints, pasted; the xtensa-lx106
# gcc of esp-quick-toolchain 3.0.4-gcc10.3 (no macOS arm64 build: x86_64 via Rosetta):
cc.target(
    name = "esp8266",
    compiler = "xtensa_lx106_gcc",
    triple = "xtensa-lx106-elf",
    copts = [
        "-mlongcalls",
        "-mtext-section-literals",
        "-ffunction-sections",
        "-fdata-sections",
        "-fno-exceptions",
        ...
    ],
    linkopts = [...],  # from the generated BUILD file's :core linkopts
)
```

```starlark
# BUILD.bazel — a WiFi + PubSubClient sketch as one thin target; the prelinked
# linker scripts come from the generated BUILD's prelink_ld targets:
arduino_project(
    name = "sketch",
    srcs = ["src/main.cpp"],
    chip = "esp8266",
    target = "esp8266",
    core = "@esp8266_core//:core",
    deps = ["@pubsubclient", "@esp8266_core//:ESP8266WiFi"],
    eboot = "@esp8266_core//:bootloaders/eboot/eboot.elf",
    flash_mode = "dio",
    flash_freq = "40m",
    flash_size = "4MB",
)
```

A third worked example lives in
[`examples/arduino_esp8266`](../../examples/arduino_esp8266): the generated
3.0.2 core BUILD (with its `prelink_ld` targets) is checked in, an `sh_test`
fails when it drifts from what the tool would write today, and the sketch
links PubSubClient v2.8 and the SDK's WiFi stack into a flashable esp8266
image assembled from esptool's `elf2image` outputs by the Go `elf2bin` tool.

The same generator covers a non-ESP platform: the STM32duino core (3.1.0) is
recipe-driven — no `compiler.cpreprocessor.flags`, no `compiler.c.elf.libs` —
and its board part number is a menu:

```sh
# once, in the workspace that vendors the core:
bazel run @bazel_arduino_framework//arduino:board_gen -- \
    --core external/stm32duino --board Nucleo_64 \
    --arch STM32 \
    --tool CMSIS-6.3.0=@cmsis_6//:cmsis \
    --tool CMSIS_DSP-1.17.0=@cmsis_dsp//:cmsis \
    --tool cores/arduino/api=@arduino_api//:api \
    --menu pnum=NUCLEO_F411RE --out core.BUILD
```

`--arch STM32` is the platform's architecture, not the cortex-m4 mcu
upper-cased; the `--tool` mappings carry the CMSIS packs' and the core's
`cores/arduino/api` submodule include directories (the API is a git submodule
the release archive ships empty) as deps on their labels.

```starlark
# BUILD.bazel — the sketch as one thin target, with a raw flash image from
# the target's own toolchain (SrcWrapper is the bundled library the core's
# build pulls in):
arduino_project(
    name = "sketch",
    srcs = ["src/main.cpp"],
    core = "@stm32duino//:core",
    target = "stm32f411",
    deps = ["@stm32duino//:SrcWrapper"],
    image_format = "bin",
    target_compatible_with = [
        "@platforms//cpu:armv7e-mf",
        "@platforms//os:none",
    ],
)
# bazel build :sketch → sketch.bin (objcopy -O binary; word 0 the initial
# stack pointer, word 1 the reset handler)
```

A fourth worked example lives in
[`examples/arduino_stm32`](../../examples/arduino_stm32): the generated
Nucleo-F411RE core BUILD is checked in, an `sh_test` fails when it drifts
from what the tool would write today, the sketch's ELF is ARM (machine 40,
vectors at 0x08000000, the sketch's `setup`/`loop` defined with C linkage —
the ArduinoCore-API the core vendors declares them inside `extern "C"`), and
the sketch prints on USART2 in QEMU (`netduinoplus2`, serial index 1) and in
Renode (`stm32f412`). The QEMU test's binary alone links a no-op
`SystemClock_Config` override (QEMU's F405 machine has no RCC model); the
shipped sketch and the Renode test run the board's real clock config. The
same example carries an `.ino` sketch (two tabs, functions called before
their definitions) built both directly (`ino_qemu_uart_test` — QEMU prints
the sketch's line on USART2) and through `arduino_project` with `.ino`
`srcs` (`sketch_ino_elf_machine_test`), see
[.ino sketches](#ino-sketches).

The same generator covers the Adafruit nRF52 core (1.7.0, recipe-driven like
STM32duino), whose board menus select the SoftDevice and whose `-T` linker
script pulls its siblings in with `INCLUDE`:

```sh
# once, in the workspace that vendors the core:
bazel run @bazel_arduino_framework//arduino:board_gen -- \
    --core external/adafruit_nrf52 --board feather52840 \
    --arch nRF52 \
    --tool CMSIS-5.7.0=@cmsis_6//:cmsis \
    --submodule libraries/Adafruit_TinyUSB_Arduino=@adafruit_tinyusb//:tinyusb \
    --menu softdevice=s140v6 --menu debug=l0 --menu debug_output=serial \
    --out core.BUILD
```

`--arch nRF52` is the platform's architecture (the mcu is `nrf52840`);
`--submodule` maps the TinyUSB submodule (empty in the release archive) onto
the label pinned at the commit the 1.7.0 tag records — the generated BUILD
declares `:core_headers` for it, and emits the core's legacy-layout bundled
libraries (`SPI`, `Wire`, …) that the submodule's sources call into. The
INCLUDE'd linker scripts (the `-T` script `nrf52840_s140_v6.ld` INCLUDEs
`nrf52_common.ld`) are copied into the generated `:ld_dir` flat tree, which
the link `-L`s and takes the `-T` script out of.

```starlark
# BUILD.bazel — the sketch as one thin target, with an Intel HEX image from
# the target's own toolchain (the format nrfjprog and the UF2/DFU tools take):
arduino_project(
    name = "sketch",
    srcs = ["src/main.cpp"],
    core = "@adafruit_nrf52//:core",
    target = "nrf52840",
    image_format = "hex",
    target_compatible_with = [
        "@platforms//cpu:armv7e-mf",
        "@platforms//os:none",
    ],
)
# bazel build :sketch → sketch.hex (objcopy -O ihex)
```

A fifth worked example lives in
[`examples/arduino_nrf52`](../../examples/arduino_nrf52): the generated
Feather nRF52840 Express core BUILD is checked in, an `sh_test` fails when it
drifts from what the tool would write today, and the sketch's ELF is ARM
(machine 40) with its vectors at 0x00026000 and RAM from 0x20006000 — the app
sits above the SoftDevice S140 6.1.1 — and `setup`/`loop` defined with C
linkage (the Adafruit core's `Arduino.h` declares them inside `extern "C"`).
The sketch prints on `Serial1` (UARTE0) in Renode (`nrf52840`), which loads
the core's bootloader+SoftDevice hex before the app ELF: the app calls the
SoftDevice's `sd_*` SVCs. `Serial` (USB CDC, the TinyUSB device path) is not
exercised — Renode has no USB device model.

## Acceptance Criteria

### Functional

- ✅ **Completed**: `//arduino:board_gen_1x_test` — the 1.x fixture's `esp32`
  BUILD equals its golden file.
- ✅ **Completed**: `//arduino:board_gen_2x_test` — 2.x inline chip keys and
  `dio_qspi` resolved into `:core`.
- ✅ **Completed**: `//arduino:board_gen_3x_test` — `flags/*` response files
  expanded into `:core`.
- ✅ **Completed**: `//arduino:board_gen_menu_test` — a non-default menu
  option is applied and recorded, an unset menu records its default, an
  unknown option fails naming it.
- ✅ **Completed**: `//arduino:board_gen_shared_variant_test` — two boards
  sharing one `variants/` folder generate different defines.
- ✅ **Completed**: `//arduino:board_gen_list_test` — `--list-boards` lists
  board ids, not variant folders.
- ✅ **Completed**: `examples/arduino_esp32//:generated_core_elf_test` — the
  generated core BUILD for arduino-esp32 1.0.6 builds the example sketch into
  an Xtensa ELF with `app_main`/`setup`/`loop`.
- ✅ **Completed**: `examples/arduino_esp32//:generated_core_up_to_date_test`
  — the checked-in generated BUILD matches what the tool writes today.
- ✅ **Completed**: `//arduino:arduino_library_test` — both library layouts
  (1.5 `src/` and legacy flat) produce the right `srcs`/`hdrs`/`includes`,
  the `hdrs` globs list `.h`, `.hh`, `.hpp` and `.inl`, and every header file
  of the `HppSrcLayout` / `HppFlatLayout` fixtures (headers `.hpp`/`.hh`/
  `.inl` only) matches one of the layout's `hdrs` patterns.
- ✅ **Completed**: `//arduino/parttool:parttool_test` — the Go
  `gen_esp32part` reproduces the 1.0.6 core's `gen_esp32part.py` partition
  tables (golden `.bin`s made by the core's own script).
- ✅ **Completed**: `//arduino/ota:ota_test` — the OTA client completes the
  espota handshake and transfer with an in-process fake device, including
  password auth.
- ✅ **Completed**: `examples/arduino_esp32//:firmware_image_test` — the
  merged 1.0.6 sketch image is a valid ESP image (magic `0xE9`, segment
  count, checksum) at the app offset 0x10000.
- ✅ **Completed**: `examples/arduino_esp32//:firmware_layout_test` — the
  merged image places bootloader (0x1000), partition table (0x8000),
  `boot_app0` (0xe000, byte-for-byte the core's file) and app (0x10000).
- ✅ **Completed**: `examples/arduino_esp32//:project_targets_test` —
  `arduino_project` creates `<name>`, `<name>_elf`, `<name>_app`,
  `<name>_upload`, `<name>_ota`, `<name>_monitor`, `<name>_upload_monitor`, and
  the upload/OTA/monitor launchers are executable.
- ✅ **Completed**: the 1200-bps touch — `//arduino/monitor:monitor_test` (the
  upload-port selection: same name back, a new name, none, two candidates),
  `//arduino/private:touch_upload_test` (the runner with a fake touch tool and a
  fake esptool: `--before no-reset`, the chosen port, no esptool after a failed
  touch), `examples/arduino_esp32s3//:touch_launchers_test`. Not yet exercised
  on a real board.
- ✅ **Completed**: `//arduino/monitor:monitor_test` — the line framing,
  timestamps, log, stdin forwarding, reset sequence and (over a pty) the real
  termios port; `examples/arduino_esp32s3//:monitor_launchers_test` — the
  monitor launchers check their arguments.
- ✅ **Completed**: the `multi_toolchain` example of
  [bazel_cc_hermetic](https://github.com/mantasindrasius/bazel-cc-hermetic)
  (`shared_esp32_elf_test` / `shared_esp32_links_shared_test` /
  `shared_esp32_image_test`) — the ESP32 sketch built through
  `arduino_project` links the workspace's shared `//lib:shared` (Xtensa ELF,
  the library's report string in the ELF, a valid image at 0x10000).
- ✅ **Completed**: `examples/arduino_esp32_2x//:sketch_elf_machine_test` —
  the 2.0.14 sketch ELF is Xtensa.
- ✅ **Completed**: `examples/arduino_esp32_2x//:sketch_elf_test` — the ELF's
  symbol table defines `setup`, `loop`, `PubSubClient::publish` and the SDK's
  `esp_wifi_start`.
- ✅ **Completed**: `examples/arduino_esp32_2x//:firmware_image_test` — the
  merged 2.0.14 image (ELF bootloader converted) is a valid ESP image at the
  app offset 0x10000.
- ✅ **Completed**: `examples/arduino_esp32_2x//:generated_core_up_to_date_test`
  — the checked-in 2.0.14 generated BUILD matches what the tool writes today.
- ✅ **Completed**: `//arduino:board_gen_prelink_test` — the ESP8266 core's
  prelink hooks (the copy hook and the `gcc -CC -E -P` preprocessing hooks)
  parse into `prelink_ld` targets and the `-T` option that names the flash
  script carries it as a Bazel location expression; generating without
  `--cc-target` fails.
- ✅ **Completed**: `examples/arduino_esp8266//:sketch_elf_machine_test` —
  the 3.0.2 sketch ELF is Xtensa.
- ✅ **Completed**: `examples/arduino_esp8266//:sketch_elf_test` — the ELF's
  symbol table defines the sketch's `setup`/`loop` (the ESP8266 core declares
  them `extern "C"`, so they are unmangled), `PubSubClient::publish` and the
  SDK's `wifi_station_set_config`.
- ✅ **Completed**: `examples/arduino_esp8266//:firmware_image_test` — the
  flashable image (eboot at 0x0, the app image at 0x1000) is a valid ESP8266
  image (magic `0xE9`, segment count, entry point, checksum).
- ✅ **Completed**: `examples/arduino_esp8266//:prelink_ld_test` — the core's
  linker scripts are preprocessed from their `.ld.h` sources with the lx106
  toolchain's preprocessor (no preprocessor directive left, the
  `.irom0.text` rules and `MEMORY` regions present, the flash script includes
  the common script).
- ✅ **Completed**: `examples/arduino_esp8266//:generated_core_up_to_date_test`
  — the checked-in 3.0.2 generated BUILD matches what the tool writes today.
- ✅ **Completed**: `examples/arduino_lora//:sketch_elf_machine_test` — the
  RadioLib sketch ELF is Xtensa.
- ✅ **Completed**: `examples/arduino_lora//:sketch_elf_test` — the sketch
  ELF's symbol table defines `app_main`, `setup`, `loop`,
  `SX1276::begin(ConfigLoRa_t const&)` and `SX127x::transmit`.
- ✅ **Completed**: `examples/arduino_lora//:firmware_image_test` — the
  merged image is a valid ESP image at the app offset 0x10000.
- ✅ **Completed**: `examples/arduino_lora//:radiolib_host_test` — RadioLib
  built for the host from the same archive runs against the emulated SX1276:
  `begin()` finds the chip, `getTimeOnAir(10)` is 168960 µs (the datasheet
  formula, computed in the test), `transmit()` writes exactly the payload
  bytes to the FIFO.
- ✅ **Completed**: `examples/arduino_lora//:generated_core_up_to_date_test`
  — the checked-in 2.0.14 generated BUILD matches what the tool writes today.
- ✅ **Completed**: `//arduino:board_gen_stm32_test` — the STM32duino
  fixture's `Nucleo_64` BUILD and target snippet equal their golden files
  (the recipe-driven defines/includes, the `-Wl,--default-script`/`-Wl,--script`
  linker scripts and the combine recipe's `-l` libraries; the ESP goldens are
  unchanged, the recipe-driven define quoting is this family's only).
- ✅ **Completed**: `examples/arduino_stm32//:generated_core_up_to_date_test`
  — the checked-in generated BUILD matches what the tool writes today.
- ✅ **Completed**: `examples/arduino_stm32//:sketch_elf_machine_test` /
  `sketch_vectors_test` — the sketch ELF is ARM (machine 40) with vectors at
  0x08000000.
- ✅ **Completed**: `examples/arduino_stm32//:sketch_elf_test` — the ELF's
  symbol table defines the sketch's `setup`/`loop` (C linkage: the
  ArduinoCore-API's `Common.h` declares them inside `extern "C"`), `main` and
  `Reset_Handler`.
- ✅ **Completed**: `examples/arduino_stm32//:sketch_qemu_uart_test` — QEMU's
  `netduinoplus2` prints the sketch's line on USART2 (serial index 1).
- ✅ **Completed**: `examples/arduino_stm32//:sketch_renode_uart_test` —
  Renode's `stm32f412` prints the sketch's line on `usart2`.
- ✅ **Completed**: `examples/arduino_stm32//:sketch_bin_test` — the
  `image_format = "bin"` image `sketch.bin` starts with a valid Cortex-M
  vector table: word 0 the initial stack pointer inside SRAM, word 1 an odd
  (Thumb) reset handler inside flash.
- ✅ **Completed**: `//arduino:board_gen_submodule_test` — the submodule
  mapping maps an empty-in-the-archive submodule directory before the
  existence check, the generated BUILD declares `:core_headers` for the
  mapped library, the legacy-layout bundled libraries are emitted beside the
  1.5-layout ones, a `-l` whose search directory lies under a mapped tool's
  path is provided by the tool's label instead of a broken flag, a linker
  script's `INCLUDE` siblings join the link through the flat `:ld_dir` tree,
  and the single-quote and define-space tokenizing the Adafruit recipes use
  round-trips.
- ✅ **Completed**: `examples/arduino_nrf52//:generated_core_up_to_date_test`
  — the checked-in generated BUILD matches what the tool writes today.
- ✅ **Completed**: `examples/arduino_nrf52//:sketch_elf_machine_test` /
  `sketch_vectors_test` — the sketch ELF is ARM (machine 40) with vectors at
  0x00026000 (the SoftDevice S140 6.1.1 application start), RAM from
  0x20006000.
- ✅ **Completed**: `examples/arduino_nrf52//:sketch_elf_test` — the ELF's
  symbol table defines the sketch's `setup`/`loop` (C linkage: the Adafruit
  core's `Arduino.h` declares them inside `extern "C"`).
- ✅ **Completed**: `examples/arduino_nrf52//:sketch_renode_uart_test` —
  Renode's `nrf52840` prints the sketch's line on `uart0`, with the core's
  bootloader+SoftDevice hex loaded before the app ELF.
- ✅ **Completed**: `examples/arduino_nrf52//:sketch_hex_test` — the
  `image_format = "hex"` image `sketch.hex` is well-formed Intel HEX whose
  first data record addresses the application start above the SoftDevice
  (0x00026000).
- ✅ **Completed**:
  `tests/fixtures/arduino_image_format_without_objcopy` — an
  `image_format = "hex"` sketch on a zig-family target fails at loading
  with a message that names the family (the zig toolchain has no objcopy
  role).
- ✅ **Completed**: `//arduino/sketch:sketch_test` — the merged `.cpp`:
  `#include <Arduino.h>` first; the main file first, the other tabs after
  their `#line 1` lines sorted by base name; prototypes for the functions
  defined at file scope only (none for a function already declared, none
  where the builder gives none — a name in a comment or string, a
  default-argument function, a template, a method, a function in a
  namespace), qualifiers kept; errors when `main` is not among the files or
  a file is not `.ino`.
- ✅ **Completed**: `examples/arduino_stm32//:ino_qemu_uart_test` — QEMU's
  `netduinoplus2` prints the `.ino` sketch's line on USART2 (serial
  index 1).
- ✅ **Completed**: `examples/arduino_stm32//:sketch_ino_elf_machine_test` —
  `arduino_project` with `.ino` `srcs` links an ARM ELF (machine 40).

### Hermeticity

- ✅ **Completed**: the generated BUILD file names no `external/…` path and no
  absolute path; all paths are relative to the core repository.
- ✅ **Completed**: the sketch ELF is built by the registered Xtensa gcc
  toolchain (no host compiler fallback; the examples set
  `--repo_env=BAZEL_DO_NOT_DETECT_CPP_TOOLCHAIN=1`).

## Technical Debt & Production Readiness

- The generated `BUILD` file is checked in; a core version bump means
  re-running the tool (`generated_core_up_to_date_test` fails until then).
- The bundled-library targets `board_gen` writes into generated cores still
  glob only `.h` headers; a bundled library with `.hpp`/`.hh`/`.inl` headers
  builds without them until the renderer catches up with
  `arduino_library_layout`
  (`docs/todo/2026-11-29-boardgen-bundled-library-hpp-headers.md`).
- Real flashing (a physical board) is not tested in CI.
- The 2.x support covers the ESP32, ESP32-S2 and ESP32-S3 (not C3 — that chips have their own
  toolchains and memory-type handling).
- The ESP8266 support is `nodemcuv2`-style boards only (one variant, one
  flash-size menu option tested).
- Non-ESP boards get an image, not a flash path: `image_format = "bin"` /
  `"hex"` / `"none"` create no `_upload` or `_ota` targets — serial upload
  of a raw image and the nRF52 DFU path are out of scope.
- `examples/arduino_nrf52` runs on Linux only (Renode, which publishes no
  macOS build) and stops at `Serial1` (UARTE0): the TinyUSB USB-CDC `Serial`
  path needs a USB device model the emulator lacks. The `Adafruit_nRFCrypto`
  submodule stays pinned-only — nothing the example builds reaches it (only
  the BLE bundled libraries use it); the first BLE sketch wires it with
  `--submodule`, as TinyUSB is
  (`docs/deferred-answers/2026-11-28-arduino-n8-nrfcrypto-pinned-only.md`).
- The emulated radio stops at the SPI register file and FIFO capture: real
  RF behaviour (airtime, range, interrupts) is not tested.
- The `.ino` prototype scanner is not a C++ parser: a function defined
  through unusual syntax (a function pointer as return type, a macro that
  expands to a definition) may get no prototype and fail to compile when
  called before its definition
  (documented as a limit under [.ino sketches](#ino-sketches)).

## Related Documentation

- [Architecture](../architecture.md)
