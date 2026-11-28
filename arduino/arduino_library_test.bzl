"""The test of arduino_library: both layouts, driven by arduino/testdata/libs.

`cc_library` cannot be analysed in this module (no toolchain is registered here, and none
may fall back to the host compiler), so the test drives the macro's layout decision — the
part `arduino_library` computes from the library directory — with the glob results of the
real fixture libraries, exactly as the macro computes them when called in their packages.
"""

load("@bazel_skylib//lib:unittest.bzl", "asserts", "unittest")
load(":defs.bzl", "arduino_library_layout")

def _arduino_library_layout_test_impl(ctx):
    env = unittest.begin(ctx)

    # SrcLayout has a src/ directory: the 1.5 format.
    src_layout = arduino_library_layout(ctx.attr.src_layout_glob, [], [])
    asserts.equals(env, ["src/**/*.S", "src/**/*.c", "src/**/*.cpp"], src_layout.srcs, "SrcLayout srcs")
    asserts.equals(env, ["src/**/*.h"], src_layout.hdrs, "SrcLayout hdrs")
    asserts.equals(env, ["src"], src_layout.includes, "SrcLayout includes")

    # FlatLayout has no src/ directory: the legacy flat format with utility/.
    flat_layout = arduino_library_layout([], ctx.attr.flat_root_glob, ctx.attr.flat_utility_glob)
    asserts.equals(env, ["*.S", "*.c", "*.cpp", "utility/**/*.S", "utility/**/*.c", "utility/**/*.cpp"], flat_layout.srcs, "FlatLayout srcs")
    asserts.equals(env, ["*.h", "utility/**/*.h"], flat_layout.hdrs, "FlatLayout hdrs")
    asserts.equals(env, [".", "utility"], flat_layout.includes, "FlatLayout includes")

    return unittest.end(env)

_arduino_library_layout_test = unittest.make(
    _arduino_library_layout_test_impl,
    attrs = {
        "src_layout_glob": attr.string_list(doc = "glob([\"src/**\"]) of the SrcLayout fixture."),
        "flat_root_glob": attr.string_list(doc = "glob([\"*\"]) of the FlatLayout fixture."),
        "flat_utility_glob": attr.string_list(doc = "glob([\"utility/**\"]) of the FlatLayout fixture."),
    },
)

def arduino_library_test(name):
    """Tests arduino_library_layout against the layouts of arduino/testdata/libs."""
    _arduino_library_layout_test(
        name = name,
        src_layout_glob = native.glob(["testdata/libs/SrcLayout/src/**"]),
        flat_root_glob = native.glob(["testdata/libs/FlatLayout/*"]),
        flat_utility_glob = native.glob(["testdata/libs/FlatLayout/utility/**"]),
    )