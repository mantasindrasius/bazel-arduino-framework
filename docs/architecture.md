# Architecture

How `bazel_arduino_framework` works inside: the board generator, the Arduino
rules and their Go tools, the prelink step, and how the module consumes the
`@cc_toolchains` hub that `bazel_cc_hermetic` generates. The consumer-facing
API is documented in [`README.md`](README.md) and
[`docs/features/arduino.md`](docs/features/arduino.md).

The C/C++ toolchains themselves are not this module's concern: they live in
[bazel_cc_hermetic](https://github.com/mantasindrasius/bazel-cc-hermetic)
(see its [`docs/architecture.md`](https://github.com/mantasindrasius/bazel-cc-hermetic/blob/main/docs/architecture.md)
for the `cc` module extension, the generated archive repositories and the hub).

## The module and its dependency

`MODULE.bazel` declares `bazel_arduino_framework` and depends on
`bazel_cc_hermetic` through a `git_override` (the module is not on the BCR;
the override applies only in the root module, so every example workspace and
test fixture repeats it in its own `MODULE.bazel`). The module declares no
`cc.*` tags of its own — toolchain declarations belong to the consuming
workspace — it only `use_repo`s the hub the extension generates:

```python
cc = use_extension("@bazel_cc_hermetic//cc:extensions.bzl", "cc")
use_repo(cc, "cc_toolchains")
```

Every rule that reads the hub does so through this module's own repository
mapping, which is why `arduino/firmware.bzl` can load
`@cc_toolchains//:targets.bzl` wherever the rules are used.

## board_gen: the board generator

`arduino/boardgen/` is a Go library; `arduino/cmd/board_gen` is the
`bazel run` tool (`//arduino:board_gen` is an alias). It reads a core's
`boards.txt` and `platform.txt` exactly as arduino-cli does and writes:

- the core's `BUILD.bazel`: a `cc_library` `:core` of the core's and
  variant's sources, the include directories, and the per-menu-option
  defines; for cores whose linker hooks preprocess their scripts, one
  `prelink_ld` target per preprocessed script (see below); for cores with
  submodule headers, a `:core_headers` headers-only view (see
  [`docs/features/arduino.md`](docs/features/arduino.md) for the shapes);
- the matching `cc.target` flags file, rendered as a commented block the
  consumer pastes into (or generates around) its `MODULE.bazel`.

The generation is a tool the developer runs, not a repository rule: its
output is reviewed and checked in, so builds never parse Arduino files.
The rendered header names `@bazel_arduino_framework//arduino:board_gen`
and the generated BUILD loads `prelink_ld`/`file_dir` from
`@bazel_arduino_framework//arduino`, so a generated core carries no
reference into the toolchain module.

The golden files under `arduino/testdata/golden/` pin what `render.go`
produces for every core layout (`boardgen/*_test.go` run the generator on
the fixtures under `arduino/testdata/` and compare). The examples' checked-in
generated core BUILD files are pinned the same way by each example's
`core_up_to_date_test`.

## The rules and their Go tools

`arduino/defs.bzl` is the public entry point; the rules live beside the Go
tools they drive (`cfg = "exec"` tool labels, all inside this module):

- `arduino_sketch` (`arduino/sketch.bzl`) merges the `.ino` files of a
  sketch into one C++ source (main file first, prototypes, `#line`
  directives back) — the same conversion the Arduino builder does, run by
  `arduino/sketch/cmd/ino_to_cpp`.
- `arduino_library` wraps a third-party library as a `cc_library`,
  deciding the layout (1.5 `src/` vs legacy flat with `utility/`) from the
  library directory itself; `arduino/arduino_library_test.bzl` pins the
  layout decision against the fixture libraries under `arduino/testdata/libs/`.
- `arduino_firmware` (`arduino/firmware.bzl`) turns a sketch ELF into a
  flashable image with esptool v5.7.0 (`arduino/ota/cmd/arduino_ota`,
  `arduino/parttool/cmd/gen_esp32part`, `arduino/elf2bin/cmd/elf2bin` are
  the Go helpers the rules run). The esptool binary is selected per **exec
  platform** by `arduino/private:esptool` over the three `http_archive`s
  the root `MODULE.bazel` declares (linux-x86_64, macos-aarch64,
  macos-x86_64, each pinned with `sha256`) — a host downloads only its own
  archive, and no host `esptool` is ever used.
- `arduino_objcopy_image` writes a plain bin/hex image with the **target
  toolchain's own objcopy**: the caller passes
  `@cc_toolchains//:objcopy_<target>`, the per-target alias the hub
  generates (it `select`s the family's `cc_tool` for that role on the host
  the build runs on). A family whose tool table carries no `objcopy` role
  (zig) gets no alias — `arduino_project` reads the hub's
  `FAMILIES_WITH_OBJCOPY` and fails at loading with a message that names
  the family, instead of a missing-label error deep in the build.
- `arduino_project` is the thin macro that wires all of the above into
  individually usable targets (`<name>_sketch`, `<name>_elf` via
  `cc_target_binary`, the image by `image_format`, the `_upload`/`_ota`
  launchers), and `arduino_upload`/`arduino_ota` generate the runnable
  launcher scripts.

## prelink: the linker-script preprocessing

`arduino/prelink.bzl` implements the ESP8266 shape of an Arduino core: the
core's `recipe.hooks.linking.prelink.*` preprocess its linker scripts with
the toolchain's compiler (`gcc -CC -E -P`). A Bazel link action has neither
the Arduino build directory nor the combine recipe's `-L` search paths, so
the `prelink_ld` rule runs the toolchain's compiler (its `preprocessor` is
a `cc_tool`, so it is the target family's own compiler, never a host gcc)
on the script, then rewrites every `INCLUDE` reference it can resolve —
another prelink output or a file of the core — to that file's actual path.
board_gen records the mapping it found in the core in the rule's
`rewrites` attribute.

## Hermeticity

Nothing in the module reaches for a host compiler, host headers or a host
libc: every tool the rules run comes from a pinned archive (the toolchains
through the `@cc_toolchains` hub, esptool through the per-host archives)
and every example and fixture keeps
`--repo_env=BAZEL_DO_NOT_DETECT_CPP_TOOLCHAIN=1` in its `.bazelrc`. The
root module registers no toolchain at all — its tests are analysis-time
(golden, layout) and Go tests, so nothing can silently compile with the
host.

## Test infrastructure

- `arduino/boardgen/*_test.go` + `arduino/testdata/golden/` — the Go
  golden tests of the generator (`bazel test //arduino/...`).
- `tests/run_examples.sh` runs `bazel test //...` in each example workspace
  under `examples/` (one per argument, all without) in the modes its
  `run_examples.modes` lists (default: fastbuild, `-c opt`, and a
  `--force_pic` build where the target allows it); it takes extra Bazel
  startup options from `BAZEL_STARTUP_OPTS`.
- `tests/extension_errors_test.sh` runs `bazel query` in each fixture under
  `tests/fixtures/` and asserts the expected `fail()` message — a fixture
  whose misuse fails at loading (the image-format-without-objcopy case)
  names the query that reaches it in its `query.txt`.

## CI checks

`.github/workflows/ci.yml` (Linux) runs on pushes to `main` and on every
pull request: the extension-error fixture, the root module's build + test,
and one check per example workspace — the `discover examples` job lists
`examples/*/MODULE.bazel`, so a new example becomes a check with no
workflow edit. `.github/workflows/ci-macos.yml` runs the arduino examples
on `macos-latest` in one check, `bazel clean --expunge` after each
example; `arduino_esp32` is skipped there (its xtensa toolchain has no
macOS archive). Both workflows are least-privilege (`permissions: contents:
read`), cancel superseded runs, and install Bazelisk v1.31.0 pinned and
checksum-verified only when the runner has no `bazel`.
