"""The prelink step of an Arduino core's linker scripts (#arduino n5).

The ESP8266 core's `recipe.hooks.linking.prelink.*` preprocess its linker
scripts with the toolchain's compiler (`gcc -CC -E -P`): `eagle.flash.<size>.ld`
into `local.eagle.flash.ld` and `eagle.app.v6.common.ld.h` into
`local.eagle.app.v6.common.ld`. The generated BUILD file board_gen writes
declares one `prelink_ld` per output.

A Bazel link action has neither the Arduino build directory nor the combine
recipe's -L search paths to resolve the scripts' INCLUDE references through, so
the prelink action rewrites every reference it can resolve — another prelink
output or a file of the core — to that file's actual path (board_gen records
the mapping it found in the core in the `rewrites` attribute).
"""

visibility("public")

def _prelink_ld_impl(ctx):
    out = ctx.actions.declare_file(ctx.label.name)
    args = ctx.actions.args()
    args.add("--preprocessor", ctx.executable.preprocessor.path)
    files = []
    for key, include in ctx.attr.rewrites.items():
        # The keys of a label_keyed_string_dict are the labelled targets.
        file = key[DefaultInfo].files.to_list()[0]
        args.add("--rewrite", "%s=%s" % (include, file.path))
        files.append(file)
    args.add("--src", ctx.file.src.path)
    args.add("--out", out.path)
    for flag in ctx.attr.flags:
        args.add("--flag", flag)
    for include in ctx.attr.includes:
        files.append(include[DefaultInfo].files.to_list()[0])
    for replaced, line in ctx.attr.replacements.items():
        args.add("--replace", "%s=%s" % (replaced, line))
    ctx.actions.run(
        inputs = depset([ctx.file.src] + files, transitive = [ctx.attr.preprocessor[DefaultInfo].default_runfiles.files]),
        outputs = [out],
        executable = ctx.executable._tool,
        arguments = [args],
        mnemonic = "PrelinkLd",
        progress_message = "prelink %s" % ctx.label.name,
    )
    return [DefaultInfo(files = depset([out]))]

prelink_ld = rule(
    implementation = _prelink_ld_impl,
    doc = """Preprocesses one linker script of an Arduino core the way its prelink hook does.

The output file is named after the target. The rule runs the toolchain's
compiler (`preprocessor`, a `cc_tool` selected per exec host) as
`<preprocessor> <flags> <src> -o <out>`, then rewrites the INCLUDE references
`rewrites` maps: the reference `INCLUDE "<name>"` becomes `INCLUDE "<the mapped
file's path>"`.""",
    attrs = {
        "src": attr.label(
            mandatory = True,
            allow_single_file = True,
            doc = "The linker script (or its .ld.h header) to preprocess.",
        ),
        "preprocessor": attr.label(
            mandatory = True,
            executable = True,
            cfg = "exec",
            doc = "The preprocessor: the cc tool that runs the preprocessing (a cc_tool of the target's toolchain, selected per exec host).",
        ),
        "flags": attr.string_list(
            doc = "The preprocessor's flags, in the prelink hook's order (e.g. -CC, -E, -P and the hook's defines).",
        ),
        "includes": attr.label_list(
            allow_files = True,
            doc = "The core files the src's quoted C-preprocessor #includes read: extra inputs of the prelink action.",
        ),
        "rewrites": attr.label_keyed_string_dict(
            allow_files = True,
            doc = "INCLUDE references to rewrite: the file the reference names, keyed to the reference as the script writes it.",
        ),
        "replacements": attr.string_dict(
            doc = "Textual rewrites of the preprocessed script: the replacement line, keyed to the line it replaces (the object-name rules of the irom0.text section, which key on the Arduino builder's object file names).",
        ),
        "_tool": attr.label(
            default = "//arduino/prelink/cmd/prelink",
            executable = True,
            cfg = "exec",
        ),
    },
)