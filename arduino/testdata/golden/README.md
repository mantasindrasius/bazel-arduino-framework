# Golden outputs of `board_gen`

Each `*.BUILD` file is what `boardgen.Generate` must return for one fixture core and board;
each `*.target.txt` is the matching `cc.target` snippet. They define the output format.

| Golden | Core | Board | Menus |
|---|---|---|---|
| `core_1x_esp32.BUILD`, `.target.txt` | `testdata/core_1x` (arduino-esp32 1.x layout) | `esp32` | none set → `PartitionScheme=default` (first listed) |
| `core_1x_esp32_min_spiffs.BUILD` | `core_1x` | `esp32` | `PartitionScheme=min_spiffs` (not the first option) |
| `core_1x_boardA.BUILD`, `core_1x_boardB.BUILD` | `core_1x` | `boardA` / `boardB` | — (both use `variants/shared_variant`) |
| `core_2x_esp32.BUILD`, `.target.txt` | `testdata/core_2x` (2.x layout, 2.0.14: flags inline in platform.txt as chip keys `….esp32`, `build.memory_type = {build.boot}_qspi` → `dio_qspi`) | `esp32` | none set → `PartitionScheme=default` |
| `core_3x_esp32.BUILD`, `.target.txt` | `testdata/core_3x` (3.x layout, `@{compiler.sdk.path}/flags/*` response files) | `esp32` | none set → `PartitionScheme=default` |

## The BUILD file

1. **Header comment** — the arguments that reproduce the file (`--board`, one `--menu` line per
   menu, chosen or defaulted, in `boards.txt` order), the core's `name version`, and the board
   properties other rules need (`build.partitions`, used by `arduino_firmware`).
2. **`cc_import`** — one per prebuilt library a `-l<name>` in the link recipe resolves to inside the
   core (searched in the recipe's `-L` directories, in order); named `sdk_<name>`. `-l` options that
   do not resolve inside the core (`-lgcc`, `-lstdc++`) stay as link options.
3. **`:ld_scripts`** — every linker script a `-T` names, resolved through the recipe's `-L`
   directories; sorted by path.
4. **`:core`** — `cores/<build.core>` and `variants/<build.variant>` sources (`*.S`, `*.c`, `*.cpp`)
   and headers; the SDK headers; `defines` in recipe order: `compiler.cpreprocessor.flags` `-D`s
   (chip-key values `….{build.mcu}` resolved in 2.x, response files expanded in 3.x), then `F_CPU`, `ARDUINO` (`runtime.ide.version`, fixed at `10607` as
   arduino-cli does), `ARDUINO_<build.board>`, `ARDUINO_ARCH_<build.arch>` (`build.arch` is the
   upper-cased `build.mcu`), `ARDUINO_BOARD`, `ARDUINO_VARIANT`, then `build.extra_flags` `-D`s;
   `includes`: the core, the variant, then the recipe's `-I` / `-iprefix`+`-iwithprefixbefore`
   directories in order; `linkopts`: `compiler.c.elf.flags` and `compiler.c.elf.libs` with `-L`
   dropped (directories are resolved at generation time), `-T <script>` →
   `-T$(execpath <path>)`, `-u <sym>` → `-Wl,-u,<sym>`, resolved `-l`s replaced by the `cc_import`
   deps; `alwayslink = True` (the core's startup code is reached only from the linker scripts).
5. **One `cc_library` per `libraries/<name>`** (bundled libraries), `src/` layout, depending on `:core`.

All paths are relative to the core repository; nothing names `external/…`.

## The target snippet

`copts` = flags common to `compiler.c.flags` and `compiler.cpp.flags`; `cxxopts` = the C++-only
ones; C-only flags are listed in a comment (`cc.target` has no C-only attribute). `-c`, `-MMD`,
`-O*` and `-g*` are dropped: Bazel owns them (`-O`/`-g` through the compilation mode).
