"""A flat directory tree artifact of files, for linkers that resolve their INCLUDE
directives against the library search path (-L): a linker script's INCLUDE'd siblings
must sit in one directory the link command can name, and `$(location)` can only name a
directory through a tree artifact — a filegroup's `$(execpath)` expands to the files.

The generated core BUILD files (board_gen) use it for a core whose -T linker script
pulls its siblings in with INCLUDE (the Adafruit nRF52 core's
cores/nRF5/linker/nrf52840_s140_v6.ld INCLUDEs nrf52_common.ld): ld searches INCLUDE
files in the current directory and the -L directories only, never the including
script's directory.
"""

def _file_dir_impl(ctx):
    if not ctx.files.srcs:
        fail("%s: no srcs" % ctx.label)
    seen = {}
    for src in ctx.files.srcs:
        if src.basename in seen:
            fail("%s: %s and %s collide on the file name %s" % (ctx.label, seen[src.basename].path, src.path, src.basename))
        seen[src.basename] = src

    tree = ctx.actions.declare_directory(ctx.attr.name + ".dir")
    command = "set -eu\n"
    for src in ctx.files.srcs:
        command += 'cp "%s" "%s/%s"\n' % (src.path, tree.path, src.basename)
    ctx.actions.run_shell(
        inputs = ctx.files.srcs,
        outputs = [tree],
        command = command,
        mnemonic = "FileDir",
        progress_message = "file_dir %s: %d files" % (tree.short_path, len(ctx.files.srcs)),
    )
    return [DefaultInfo(files = depset([tree]))]

file_dir = rule(
    implementation = _file_dir_impl,
    attrs = {
        "srcs": attr.label_list(allow_files = True),
    },
    doc = "Copies its srcs into one flat directory (a tree artifact): the target's $(location)/$(execpath) expands to the directory's path, so a link command can -L it and name the files inside it.",
)