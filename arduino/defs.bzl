"""Public Arduino rules of bazel_arduino_framework."""

load("@rules_cc//cc:cc_library.bzl", "cc_library")
load("//arduino:firmware.bzl", _arduino_firmware = "arduino_firmware", _arduino_monitor = "arduino_monitor", _arduino_objcopy_image = "arduino_objcopy_image", _arduino_ota = "arduino_ota", _arduino_project = "arduino_project", _arduino_upload = "arduino_upload", _arduino_upload_monitor = "arduino_upload_monitor")
load("//arduino:sketch.bzl", _arduino_sketch = "arduino_sketch")

visibility("public")

def arduino_library_layout(src_glob, root_glob, utility_glob):
    """The cc_library srcs, hdrs and includes for an Arduino library's layout.

    The layout is detected the way the Arduino builder does it: a library with a `src/`
    directory is the 1.5 format (sources and headers recursively under `src/`, include
    directory `src`); otherwise it is the legacy flat format (sources and headers in the
    library root plus `utility/`, include dirs `.` and `utility`).

    Args:
      src_glob: what `glob(["src/**"])` matches in the library's package.
      root_glob: what `glob(["*"])` matches in the library's package.
      utility_glob: what `glob(["utility/**"])` matches in the library's package.

    Returns:
      A struct with the `srcs`, `hdrs` and `includes` glob patterns for the layout.
    """
    if src_glob:
        return struct(
            srcs = ["src/**/*.S", "src/**/*.c", "src/**/*.cpp"],
            hdrs = ["src/**/*.h", "src/**/*.hh", "src/**/*.hpp", "src/**/*.inl"],
            includes = ["src"],
        )
    return struct(
        srcs = ["*.S", "*.c", "*.cpp", "utility/**/*.S", "utility/**/*.c", "utility/**/*.cpp"],
        hdrs = ["*.h", "*.hh", "*.hpp", "*.inl", "utility/**/*.h", "utility/**/*.hh", "utility/**/*.hpp", "utility/**/*.inl"],
        includes = [".", "utility"],
    )

def arduino_library(name, deps = [], copts = [], defines = [], visibility = None):
    """A third-party Arduino library as a cc_library, following the Arduino library layout.

    Call it from the library repository's BUILD file (for example an http_archive's
    build_file_content). The layout is detected the way the Arduino builder does it:
    - `src/` present (1.5 format): sources and headers recursively under `src/`, include dir `src`;
    - otherwise (legacy flat format): sources and headers in the library root, plus `utility/`,
      include dirs `.` and `utility`.

    Args:
      name: the target name, usually the library name (for example "PubSubClient").
      deps: other libraries and the core (`@<core>//:core`) it needs.
      copts: extra compile options.
      defines: extra defines, propagated to dependents.
      visibility: the target's visibility.
    """
    layout = arduino_library_layout(
        src_glob = native.glob(["src/**"], allow_empty = True),
        root_glob = native.glob(["*"], allow_empty = True),
        utility_glob = native.glob(["utility/**"], allow_empty = True),
    )
    cc_library(
        name = name,
        srcs = native.glob(layout.srcs, allow_empty = True),
        hdrs = native.glob(layout.hdrs, allow_empty = True),
        includes = layout.includes,
        deps = deps,
        copts = copts,
        defines = defines,
        visibility = visibility,
    )

arduino_firmware = _arduino_firmware
arduino_monitor = _arduino_monitor
arduino_objcopy_image = _arduino_objcopy_image
arduino_ota = _arduino_ota
arduino_project = _arduino_project
arduino_sketch = _arduino_sketch
arduino_upload = _arduino_upload
arduino_upload_monitor = _arduino_upload_monitor
