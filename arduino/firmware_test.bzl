"""The test of the chip-dependent image layout of arduino_firmware."""

load("@bazel_skylib//lib:unittest.bzl", "asserts", "unittest")
load(":firmware.bzl", "CHIPS", "esp32_offsets")

def _esp32_offsets_test_impl(ctx):
    env = unittest.begin(ctx)

    asserts.equals(env, [
        ("0x1000", "bootloader"),
        ("0x8000", "partitions"),
        ("0xe000", "boot_app0"),
        ("0x10000", "app"),
    ], esp32_offsets("esp32"), "esp32 puts the bootloader at 0x1000")
    asserts.equals(env, [
        ("0x0", "bootloader"),
        ("0x8000", "partitions"),
        ("0xe000", "boot_app0"),
        ("0x10000", "app"),
    ], esp32_offsets("esp32s3"), "esp32s3 puts the bootloader at 0x0")
    asserts.equals(env, [
        ("0x1000", "bootloader"),
        ("0x8000", "partitions"),
        ("0xe000", "boot_app0"),
        ("0x10000", "app"),
    ], esp32_offsets("esp32s2"), "esp32s2 puts the bootloader at 0x1000")
    asserts.true(env, "esp32s2" in CHIPS, "esp32s2 is an accepted chip")
    asserts.true(env, "esp32s3" in CHIPS, "esp32s3 is an accepted chip")

    return unittest.end(env)

_esp32_offsets_test = unittest.make(_esp32_offsets_test_impl)

def firmware_test(name):
    """Tests the merged-image offsets of each esp32-family chip."""
    _esp32_offsets_test(name = name)
