"""Public Arduino rules of bazel_cc_hermetic."""

visibility("public")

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
    fail("arduino_library: not implemented")  # TODO(pr-2): implement
