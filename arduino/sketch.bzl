"""arduino_sketch: the .ino files of an Arduino sketch as one C++ source (issue #13).

The Arduino builder does not compile .ino files as they are: it concatenates them (the main
file first, the others sorted by name), puts `#include <Arduino.h>` in front, adds prototypes
for the functions the sketch defines and `#line` directives back to the .ino files. This rule
runs the same conversion (//arduino/sketch/cmd/ino_to_cpp) and gives the `.cpp` to compile.
"""

visibility("public")

def _arduino_sketch_impl(ctx):
    srcs = ctx.files.srcs
    if not srcs:
        fail("%s: srcs must name at least one .ino file" % ctx.label)
    main = ctx.file.main
    if main == None:
        want = ctx.label.name + ".ino"
        for src in srcs:
            if src.basename == want:
                main = src
                break
        if main == None:
            main = srcs[0]
    if main not in srcs:
        fail("%s: main %s is not one of srcs" % (ctx.label, main.short_path))

    out = ctx.actions.declare_file(ctx.label.name + ".cpp")
    args = ctx.actions.args()
    args.add("--main", main.path)
    args.add("--out", out.path)
    args.add_all([src.path for src in srcs])
    ctx.actions.run(
        inputs = srcs,
        outputs = [out],
        executable = ctx.executable._tool,
        arguments = [args],
        mnemonic = "InoToCpp",
        progress_message = "ino_to_cpp: %s" % out.short_path,
    )
    return [DefaultInfo(files = depset([out]))]

arduino_sketch = rule(
    implementation = _arduino_sketch_impl,
    doc = """The C++ source (`<name>.cpp`) of an Arduino sketch's .ino files, for a cc_binary's srcs.

`main` is the sketch's main file; it defaults to the `srcs` entry named `<name>.ino`, else the
first entry.""",
    attrs = {
        "srcs": attr.label_list(
            allow_files = [".ino"],
            mandatory = True,
            doc = "The sketch's .ino files.",
        ),
        "main": attr.label(
            allow_single_file = [".ino"],
            doc = "The main .ino file; one of `srcs`. Default: `<name>.ino` in `srcs`, else the first.",
        ),
        "_tool": attr.label(
            default = "//arduino/sketch/cmd/ino_to_cpp",
            executable = True,
            cfg = "exec",
        ),
    },
)
