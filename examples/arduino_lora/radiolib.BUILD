# RadioLib 8.0.0 — one archive, two builds.
load("@bazel_arduino_framework//arduino:defs.bzl", "arduino_library")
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
cc_library(
    name = "radiolib_host",
    srcs = glob(["src/**/*.cpp"]),
    hdrs = glob(["src/**/*.h"]),
    includes = ["src"],
)
