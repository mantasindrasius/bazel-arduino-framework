# RadioLib 8.0.0 — one archive, two builds.
load("@bazel_cc_hermetic//arduino:defs.bzl", "arduino_library")
load("@rules_cc//cc:cc_library.bzl", "cc_library")

package(default_visibility = ["//visibility:public"])

# For the ESP32 sketch: the Arduino library layout (src/), compiled against the core.
# RadioLib's Module.h includes SPI.h (the core's bundled SPI library).
arduino_library(
    name = "radiolib",
    deps = [
        "@esp32_core//:SPI",
        "@esp32_core//:core",
    ],
)

# For the host toolchain: RadioLib's generic (non-Arduino) build — no ARDUINO define, so
# BuildOpt.h selects the "Generic" platform and the caller supplies a RadioLibHal.
# The zig family carries no date redaction of its own (the clang and gcc families do), and
# Module.cpp embeds __DATE__/__TIME__ in RADIOLIB_INFO, which zig's driver rejects in opt —
# so the redaction the toolchain applies elsewhere is applied here, on the consumer side.
cc_library(
    name = "radiolib_host",
    srcs = glob(["src/**/*.cpp"]),
    hdrs = glob(["src/**/*.h"]),
    includes = ["src"],
    copts = [
        "-Wno-builtin-macro-redefined",
        "-D__DATE__=\"redacted\"",
        "-D__TIME__=\"redacted\"",
        "-D__TIMESTAMP__=\"redacted\"",
    ],
)
