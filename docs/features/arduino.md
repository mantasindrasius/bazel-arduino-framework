# Arduino

## Overview

The module ships a generator for Arduino cores and a rule for third-party
Arduino libraries. `board_gen` reads a core's `boards.txt` and `platform.txt`
exactly as arduino-cli does and writes the core's `BUILD` file plus the
matching `cc.target` flags, for any board id and any menu option, in the 1.x,
2.x and 3.x core layouts. `arduino_library` wraps a third-party library as a
`cc_library` following the Arduino library layout. The generation is a tool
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
- `arduino_library` detects the library layout the Arduino builder does:
  `src/` present (1.5 format: recursive under `src/`, include dir `src`),
  otherwise the legacy flat layout (root plus `utility/`, include dirs `.`
  and `utility`).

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
bazel run @bazel_cc_hermetic//arduino:board_gen -- \
    --core <dir> --board <id> [--menu <menu>=<option> ...] \
    [--list-boards] --out <file>
```

- `--core` — the extracted core package's directory (holds `boards.txt` and
  `platform.txt`).
- `--board` — a `boards.txt` board id.
- `--menu` — a menu option to select, as `<menu>=<option>`, repeatable.
- `--list-boards` — list the boards of `--core` instead of generating.
- `--out` — the `BUILD` file to write (required unless `--list-boards`).

The generated `BUILD` file contains `:core` (core + variant sources, SDK
headers, the recipe's defines and includes, the recipe's link group over the
SDK archives, `alwayslink`), `:ld_scripts`, `:sdk_libs`, one `cc_import` per
resolved prebuilt SDK library, and one `cc_library` per bundled
`libraries/<name>`.

### The rule

- `arduino_library(name, deps, copts, defines, visibility)` — the library
  repository's `BUILD` file (e.g. an `http_archive`'s
  `build_file_content`), layout detected as above; `deps` names other
  libraries and the core (`@<core>//:core`).

### Module dependencies this feature adds

`rules_go` and `gazelle` are public `bazel_dep`s of `bazel_cc_hermetic`;
`go_deps` pulls the two Arduino Go modules (pinned in `go.sum`).

## Integration Example

```sh
# once, in the workspace that vendors the core:
bazel run @bazel_cc_hermetic//arduino:board_gen -- \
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

A worked example lives in [`examples/arduino_esp32`](../../examples/arduino_esp32):
its `esp32_core.generated.BUILD` is checked in and an `sh_test` fails when it
drifts from what the tool would write today.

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
  (1.5 `src/` and legacy flat) produce the right `srcs`/`hdrs`/`includes`.

### Hermeticity

- ✅ **Completed**: the generated BUILD file names no `external/…` path and no
  absolute path; all paths are relative to the core repository.
- ✅ **Completed**: the sketch ELF is built by the registered Xtensa gcc
  toolchain (no host compiler fallback; the examples set
  `--repo_env=BAZEL_DO_NOT_DETECT_CPP_TOOLCHAIN=1`).

## Technical Debt & Production Readiness

- The generated `BUILD` file is checked in; a core version bump means
  re-running the tool (`generated_core_up_to_date_test` fails until then).
- Firmware generation and upload are separate capabilities (later nodes of
  the `#arduino` stack).

## Related Documentation

- [Architecture](../architecture.md)
