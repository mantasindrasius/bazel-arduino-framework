# BUILD file for @esp32_core (arduino-esp32 1.0.6, board "ESP32 Dev Module").
#
# The wiring follows the core's own build description: `platform.txt` (the
# compiler and link recipes) and `boards.txt` (the `esp32` board). The
# target-level compile flags of the xtensa build live on the `esp32` target
# in MODULE.bazel; this file holds what belongs to the core: its sources,
# the ESP-IDF SDK headers, defines, prebuilt libraries and linker scripts,
# exactly as platform.txt's `compiler.cpreprocessor.flags` and
# `recipe.c.combine.pattern` name them.

load("@rules_cc//cc:cc_import.bzl", "cc_import")
load("@rules_cc//cc:cc_library.bzl", "cc_library")

package(default_visibility = ["//visibility:public"])

# The SDK component directories `platform.txt` lists in
# `compiler.cpreprocessor.flags` (`-I{compiler.sdk.path}/include/<component>`),
# in its order; `esp-face` is listed twice there and kept once.
_SDK_COMPONENTS = [
    "config",
    "app_trace",
    "app_update",
    "asio",
    "bootloader_support",
    "bt",
    "coap",
    "console",
    "driver",
    "efuse",
    "esp-tls",
    "esp32",
    "esp_adc_cal",
    "esp_event",
    "esp_http_client",
    "esp_http_server",
    "esp_https_ota",
    "esp_https_server",
    "esp_ringbuf",
    "esp_websocket_client",
    "espcoredump",
    "ethernet",
    "expat",
    "fatfs",
    "freemodbus",
    "freertos",
    "heap",
    "idf_test",
    "jsmn",
    "json",
    "libsodium",
    "log",
    "lwip",
    "mbedtls",
    "mdns",
    "micro-ecc",
    "mqtt",
    "newlib",
    "nghttp",
    "nvs_flash",
    "openssl",
    "protobuf-c",
    "protocomm",
    "pthread",
    "sdmmc",
    "smartconfig_ack",
    "soc",
    "spi_flash",
    "spiffs",
    "tcp_transport",
    "tcpip_adapter",
    "ulp",
    "unity",
    "vfs",
    "wear_levelling",
    "wifi_provisioning",
    "wpa_supplicant",
    "xtensa-debug-module",
    "esp-face",
    "esp32-camera",
    "fb_gfx",
]

_SDK_INCLUDES = ["tools/sdk/include/" + c for c in _SDK_COMPONENTS]

# The defines of the build: the SDK's from `compiler.cpreprocessor.flags`,
# then `build.extra_flags` with `boards.txt`'s `build.code_debug` 0 (the
# `esp32` board's default debug level), then the per-board values the
# Arduino build passes for the board (`boards.txt` `esp32.build.*`:
# f_cpu 240000000L, board ESP32_DEV, variant esp32). `ARDUINO` stands for
# platform.txt's `{runtime.ide.version}`, the Arduino IDE version macro —
# 10805 for the Arduino 1.8.x releases this core shipped with.
_SDK_DEFINES = [
    "ESP_PLATFORM",
    "MBEDTLS_CONFIG_FILE=\"mbedtls/esp_config.h\"",
    "HAVE_CONFIG_H",
    "GCC_NOT_5_2_0=0",
    "WITH_POSIX",
    "ESP32",
    "CORE_DEBUG_LEVEL=0",
    "F_CPU=240000000L",
    "ARDUINO=10805",
    "ARDUINO_ESP32_DEV",
    "ARDUINO_ARCH_ESP32",
]

# The quoted defines cannot go through `defines`: Bazel shell-tokenizes
# define values, which eats the quotes a macro used as `#include` needs
# (-DMBEDTLS_CONFIG_FILE). In `copts` the quotes survive with backslash
# escapes.
_QUOTED_DEFINES_COPTS = [
    "-DMBEDTLS_CONFIG_FILE=\\\"mbedtls/esp_config.h\\\"",
    "-DARDUINO_BOARD=\\\"ESP32_DEV\\\"",
    "-DARDUINO_VARIANT=\\\"esp32\\\"",
]

# The prebuilt SDK libraries `recipe.c.combine.pattern` links inside its
# `-Wl,--start-group ... -Wl,--end-group` (`compiler.c.elf.libs`): every
# archive under tools/sdk/lib. Each archive is a `cc_import` so it is a real
# input of the link actions of everything that depends on the core; the
# ESP-IDF libraries are circular, so the group in `linkopts` below wraps them
# again and the linker picks the members it needs.
_SDK_LIBS = glob(["tools/sdk/lib/*.a"], allow_empty = False)

# The same archives as a filegroup: the `$(locations)` reference in the
# link group below must name a declared prerequisite of the core.
filegroup(
    name = "sdk_libs",
    srcs = _SDK_LIBS,
)

[cc_import(
    name = "sdk_" + lib[len("lib"):-len(".a")],
    static_library = lib,
) for lib in _SDK_LIBS]

_SDK_DEPS = [":sdk_" + lib[len("lib"):-len(".a")] for lib in _SDK_LIBS]

# The linker scripts of `compiler.c.elf.flags`, in its order.
_LD_SCRIPTS = [
    "esp32_out.ld",
    "esp32.project.ld",
    "esp32.rom.ld",
    "esp32.peripherals.ld",
    "esp32.rom.libgcc.ld",
    "esp32.rom.spiram_incompatible_fns.ld",
]

# The linker scripts as a filegroup: the `-T` flags in the core's linkopts
# reference these files, and the linking cc_binary declares them as its
# additional linker inputs (a dep's linkopts do not add link inputs; only
# the binary's own attributes do).
filegroup(
    name = "ld_scripts",
    srcs = ["tools/sdk/ld/" + s for s in _LD_SCRIPTS],
)

# The whole extracted core: what a tool that reads the core's own build
# description needs (board_gen's up-to-date test re-runs the generator over
# it and diffs against the checked-in generated BUILD file).
filegroup(
    name = "core_dir",
    srcs = glob(["**"]),
)

cc_library(
    name = "core",
    srcs = glob(
        ["cores/esp32/*.c", "cores/esp32/*.cpp", "cores/esp32/libb64/*.c"],
        allow_empty = False,
    ),
    hdrs = glob(
        ["cores/esp32/**/*.h", "variants/esp32/*.h", "tools/sdk/include/**/*.h"],
        allow_empty = False,
    ),
    copts = _QUOTED_DEFINES_COPTS,
    includes = ["cores/esp32", "variants/esp32"] + _SDK_INCLUDES,
    defines = _SDK_DEFINES,
    deps = _SDK_DEPS,
    data = [":sdk_libs"] + ["tools/sdk/ld/" + s for s in _LD_SCRIPTS],
    linkopts = [
        # `compiler.c.elf.flags`: the linker scripts (-T) and the anchor
        # symbols (-u, --undefined) that pull the ROM and SDK entry points
        # into the link.
    ] + ["-T$(execpath tools/sdk/ld/%s)" % s for s in _LD_SCRIPTS] + [
        "-u esp_app_desc",
        "-u ld_include_panic_highint_hdl",
        "-u call_user_start_cpu0",
        "-Wl,--undefined=uxTopUsedPriority",
        "-u __cxa_guard_dummy",
        "-u __cxx_fatal_exception",
        "-Wl,--gc-sections",
        "-Wl,-static",
        # `recipe.c.combine.pattern`: the link group around the SDK
        # libraries; -lgcc and -lstdc++ come with them (-nostdlib links no
        # default library, so libgcc is named here like the recipe does, and
        # the gcc driver still finds both in its own archive).
        "-Wl,--start-group",
        "-lgcc",
        "$(locations :sdk_libs)",
        "-lstdc++",
        "-Wl,--end-group",
    ],
)
# --- n3: the firmware inputs arduino_project needs, from the 1.0.6 package -----------------------
exports_files([
    "tools/sdk/bin/bootloader_dio_40m.bin",
    "tools/partitions/default.csv",
    "tools/partitions/boot_app0.bin",
])
