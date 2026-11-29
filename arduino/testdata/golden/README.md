# Golden outputs of `board_gen`

Each `*.BUILD` file is what `boardgen.Generate` must return for one fixture core and board;
each `*.target.txt` is the matching `cc.target` snippet. They define the output format.

| Golden | Core | Board | Menus |
|---|---|---|---|
| `core_1x_esp32.BUILD`, `.target.txt` | `testdata/core_1x` (arduino-esp32 1.x layout) | `esp32` | none set → `PartitionScheme=default` (first listed) |
| `core_1x_esp32_min_spiffs.BUILD` | `core_1x` | `esp32` | `PartitionScheme=min_spiffs` (not the first option) |
| `core_1x_boardA.BUILD`, `core_1x_boardB.BUILD` | `core_1x` | `boardA` / `boardB` | — (both use `variants/shared_variant`) |
| `core_2x_esp32.BUILD`, `.target.txt` | `testdata/core_2x` (2.x layout, 2.0.14: flags inline in platform.txt as chip keys `….esp32`, `build.memory_type = {build.boot}_qspi` → `dio_qspi`) | `esp32` | none set → `PartitionScheme=default` |
| `core_2x_recipe_esp32.BUILD`, `.target.txt` | `testdata/core_2x_recipe` (2.x with the `-L` search directories only in `recipe.c.combine.pattern`, as arduino-esp32 2.0.14 ships — the chip-suffixed `compiler.c.elf.flags` carry the `-T`/`-l` names bare) | `esp32` | none set → `PartitionScheme=default` |
| `core_3x_esp32.BUILD`, `.target.txt` | `testdata/core_3x` (3.x layout, `@{compiler.sdk.path}/flags/*` response files) | `esp32` | none set → `PartitionScheme=default` |
| `core_stm32_nucleo_f411re.BUILD`, `.target.txt` | `testdata/core_stm32` (STM32duino 3.1.0: a **recipe-driven core** — no `compiler.cpreprocessor.flags`, no `compiler.c.elf.libs`; the defines and include directories come from the compile recipe's flags section, the linker scripts from `-Wl,--default-script` / `-Wl,--script` and the libraries from the combine recipe; the board's `build.mcu`/`build.variant` come from the `pnum` menu) | `Nucleo_64` | `pnum=NUCLEO_F411RE` · `--arch STM32` (the architecture is not the mcu) · `--tool CMSIS-6.3.0=@cmsis_6//:cmsis --tool CMSIS_DSP-1.17.0=@cmsis_dsp//:cmsis --tool cores/arduino/api=@arduino_api//:api` (the CMSIS and the ArduinoCore-API include directories live outside the core — the API is a git submodule the release archive ships empty — each is carried as a dep on the mapped label, not as an include directory) |

## The BUILD file

1. **Header comment** — the arguments that reproduce the file (`--board`, one `--menu` line per
   menu, chosen or defaulted, in `boards.txt` order), the core's `name version`, and the board
   properties other rules need (`build.partitions`, used by `arduino_firmware`).
2. **`cc_import`** — one per prebuilt library a `-l<name>` in the link recipe resolves to inside the
   core (searched in the recipe's `-L` directories, in order, deduplicated by name); named
   `sdk_<name>`. They stay deps of `:core`, so the archives are real inputs of the link actions of
   everything that depends on the core. `-l` options that do not resolve inside the core (`-lgcc`,
   `-lstdc++`) stay as link options.
3. **`:ld_scripts`** — every linker script a `-T` names, resolved through the recipe's `-L`
   directories; sorted by path.
4. **`:sdk_libs`** — the resolved SDK archives as one filegroup, sorted by path. This is what the
   recipe's link group carries (see `:core`'s `linkopts`).
5. **`:core`** — `cores/<build.core>` and `variants/<build.variant>` sources (`*.S`, `*.c`, `*.cpp`)
   and headers; the SDK headers; `defines` in recipe order: `compiler.cpreprocessor.flags` `-D`s
   (chip-key values `….{build.mcu}` resolved in 2.x, response files expanded in 3.x), then `F_CPU`, `ARDUINO` (`runtime.ide.version`, fixed at `10607` as
   arduino-cli does), `ARDUINO_<build.board>`, `ARDUINO_ARCH_<build.arch>` (`build.arch` is the
   upper-cased `build.mcu`), `ARDUINO_BOARD`, `ARDUINO_VARIANT`, then `build.extra_flags` `-D`s,
   then the compile recipe's own `-D`s not already listed (the ESP8266 core compiles with
   `-D{build.sdk}=1` and the lwip menu's flags);
   `includes`: the core, the variant, then the recipe's `-I` / `-iprefix`+`-iwithprefixbefore`
   directories in order (a directory the core does not ship is dropped); `hdrs`: every `.h` the
   core ships, wherever it sits, plus the core's own `.c` sources (the compile of one source
   does not receive the target's other sources, and the core includes them
   — `umm_malloc.cpp` includes `umm_integrity.c`);
   `data`: the `:sdk_libs` filegroup and the linker scripts as raw paths —
   the declared prerequisites the linkopts' `$(locations)` and `$(execpath)` expressions need (a
   filegroup label does not satisfy Bazel's check for a file label);
   `target_compatible_with` (a core generated with `--cc-target <name>`, the
   prelink section's fixture cores):
   `["@cc_toolchains//:target_<name>"]` — the hub's per-target constraint value
   (`cc/private/hub_repo.bzl`), so every library that depends on the core is
   skipped as incompatible on a platform built for another target. `:core_headers`
   (a core with mapped submodules) carries it too;
   `linkopts`: `compiler.c.elf.flags` with `-L`
   dropped (directories are resolved at generation time), `-T <script>` →
   `-T$(execpath <path>)`, `-u <sym>` → `-Wl,-u,<sym>`, then the recipe's
   link group around `compiler.c.elf.libs`: `-Wl,--start-group`, the unresolved `-l`s at their
   positions with `$(locations :sdk_libs)` at the first resolved one, `-Wl,--end-group` — the
   group is what `recipe.c.combine.pattern` wraps around `{compiler.c.elf.libs}`: the ESP-IDF
   libraries are circular, and no single-pass archive order resolves a cycle (the recipe order and
   its reverse each leave members undefined); `alwayslink = True` (the core's startup code is
   reached only from the linker scripts).
6. **One `cc_library` per `libraries/<name>`** (bundled libraries), `src/` layout, depending on `:core`.
7. **`exports_files`** — `boards.txt` and `platform.txt` (the core's own build description, for
   the tools and tests that read it) and the firmware inputs: the partition tables and
   `boot_app0.bin` of `tools/partitions`, the prebuilt bootloaders of the SDK's `bin` directory
   (`bootloader_*.bin` or `bootloader_*.elf`), and the file `runtime.tools.eboot` names (the
   ESP8266 core's eboot) — what consumers pass to `arduino_project`.

All paths are relative to the core repository; nothing names `external/…`.

## The prelink section (a core whose prelink hooks preprocess linker scripts)

A core whose `recipe.hooks.linking.prelink.*` preprocess linker scripts with the toolchain's
compiler (the ESP8266 core's `-CC -E -P` over `{build.flash_ld}` and
`eagle.app.v6.common.ld.h`) carries, before `:core`:

1. **`config_setting`s and the `prelink_tool` alias** — the preprocessor tool of the consumer's
   `cc.target` (`--cc-target <name>`, required for such a core), selected per exec host from
   the `@cc_toolchains` hub's `cc_tool`s; a host without an archive variant fails the select
   with `no_match_error`.
2. **One `prelink_ld` per prelink output** (`arduino/prelink.bzl`): runs the toolchain's
   compiler (`gcc -CC -E -P`, the hook's flags), then rewrites the INCLUDE references the
   generator could resolve — another prelink output (`:<name>`) or a file of the core — to the
   file's actual path (a Bazel link action has neither the Arduino build directory nor the
   combine recipe's -L search paths), and replaces the `*.cpp.o`-style object-name rules of
   `eagle.app.v6.common.ld` with a wildcard that keeps the rule's own EXCLUDE_FILE objects and
   the link's SDK and toolchain archives out of the flash (Bazel names its objects
   `<basename>.o`, not `<source>.cpp.o`).
3. **`:core`'s linkopts** carry the prelink output as `-T$(execpath :<name>)`; its `data` and
   `:ld_scripts` carry the prelink outputs and every core file a rewritten INCLUDE names.

## The target snippet

`copts` = flags common to `compiler.c.flags` and `compiler.cpp.flags`; `cxxopts` = the C++-only
ones; C-only flags are listed in a comment (`cc.target` has no C-only attribute). `-c`, `-MMD`,
`-O*` and `-g*` are dropped: Bazel owns them (`-O`/`-g` through the compilation mode).
