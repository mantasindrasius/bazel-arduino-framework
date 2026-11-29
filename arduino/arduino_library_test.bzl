"""The test of arduino_library: both layouts, driven by arduino/testdata/libs.

`cc_library` cannot be analysed in this module (no toolchain is registered here, and none
may fall back to the host compiler), so the test drives the macro's layout decision — the
part `arduino_library` computes from the library directory — with the glob results of the
real fixture libraries, exactly as the macro computes them when called in their packages.
"""

load("@bazel_skylib//lib:unittest.bzl", "asserts", "unittest")
load(":defs.bzl", "arduino_library_layout")

# The header extensions the Arduino builder treats as headers (issue #35): everything it does not
# compile (.c, .cpp, .S) that a source can include.
_HEADER_EXTENSIONS = ["h", "hh", "hpp", "inl"]

def _matches(pattern, path):
    """Whether `path` matches a layout glob pattern of the forms the layouts use.

    The layouts only use `<dir>/**/*.<ext>`, `*.<ext>` and `<dir>/**/*.<ext>` at the root, so a
    suffix-and-prefix test is exact for them.
    """
    if "/**/" in pattern:
        prefix, ext = pattern.split("/**/*.")
        return path.startswith(prefix + "/") and path.endswith("." + ext)
    ext = pattern[len("*."):]
    return "/" not in path and path.endswith("." + ext)

def _arduino_library_layout_test_impl(ctx):
    env = unittest.begin(ctx)

    # SrcLayout has a src/ directory: the 1.5 format.
    src_layout = arduino_library_layout(ctx.attr.src_layout_glob, [], [])
    asserts.equals(env, ["src/**/*.S", "src/**/*.c", "src/**/*.cpp"], src_layout.srcs, "SrcLayout srcs")
    asserts.equals(env, ["src/**/*.%s" % e for e in _HEADER_EXTENSIONS], src_layout.hdrs, "SrcLayout hdrs")
    asserts.equals(env, ["src"], src_layout.includes, "SrcLayout includes")

    # FlatLayout has no src/ directory: the legacy flat format with utility/.
    flat_layout = arduino_library_layout([], ctx.attr.flat_root_glob, ctx.attr.flat_utility_glob)
    asserts.equals(env, ["*.S", "*.c", "*.cpp", "utility/**/*.S", "utility/**/*.c", "utility/**/*.cpp"], flat_layout.srcs, "FlatLayout srcs")
    asserts.equals(env, ["*.%s" % e for e in _HEADER_EXTENSIONS] + ["utility/**/*.%s" % e for e in _HEADER_EXTENSIONS], flat_layout.hdrs, "FlatLayout hdrs")
    asserts.equals(env, [".", "utility"], flat_layout.includes, "FlatLayout includes")

    # Libraries whose headers are .hpp / .hh / .inl only (issue #35): every header file of the
    # fixture must match one of the layout's hdrs patterns, or the library builds without it.
    hpp_src = arduino_library_layout(ctx.attr.hpp_src_glob, [], [])
    for path in ctx.attr.hpp_src_glob:
        rel = path.split("testdata/libs/HppSrcLayout/", 1)[1]
        if rel.split(".")[-1] in _HEADER_EXTENSIONS:
            asserts.true(env, [p for p in hpp_src.hdrs if _matches(p, rel)] != [], "HppSrcLayout header %s is in no hdrs pattern" % rel)
    hpp_flat = arduino_library_layout([], ctx.attr.hpp_flat_root_glob, ctx.attr.hpp_flat_utility_glob)
    for path in ctx.attr.hpp_flat_root_glob + ctx.attr.hpp_flat_utility_glob:
        rel = path.split("testdata/libs/HppFlatLayout/", 1)[1]
        if rel.split(".")[-1] in _HEADER_EXTENSIONS:
            asserts.true(env, [p for p in hpp_flat.hdrs if _matches(p, rel)] != [], "HppFlatLayout header %s is in no hdrs pattern" % rel)

    return unittest.end(env)

_arduino_library_layout_test = unittest.make(
    _arduino_library_layout_test_impl,
    attrs = {
        "src_layout_glob": attr.string_list(doc = "glob([\"src/**\"]) of the SrcLayout fixture."),
        "flat_root_glob": attr.string_list(doc = "glob([\"*\"]) of the FlatLayout fixture."),
        "flat_utility_glob": attr.string_list(doc = "glob([\"utility/**\"]) of the FlatLayout fixture."),
        "hpp_src_glob": attr.string_list(doc = "glob([\"src/**\"]) of the HppSrcLayout fixture."),
        "hpp_flat_root_glob": attr.string_list(doc = "glob([\"*\"]) of the HppFlatLayout fixture."),
        "hpp_flat_utility_glob": attr.string_list(doc = "glob([\"utility/**\"]) of the HppFlatLayout fixture."),
    },
)

def arduino_library_test(name):
    """Tests arduino_library_layout against the layouts of arduino/testdata/libs."""
    _arduino_library_layout_test(
        name = name,
        src_layout_glob = native.glob(["testdata/libs/SrcLayout/src/**"]),
        flat_root_glob = native.glob(["testdata/libs/FlatLayout/*"]),
        flat_utility_glob = native.glob(["testdata/libs/FlatLayout/utility/**"]),
        hpp_src_glob = native.glob(["testdata/libs/HppSrcLayout/src/**"]),
        hpp_flat_root_glob = native.glob(["testdata/libs/HppFlatLayout/*"]),
        hpp_flat_utility_glob = native.glob(["testdata/libs/HppFlatLayout/utility/**"]),
    )