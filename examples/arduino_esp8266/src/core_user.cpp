// A firmware-only library: it includes the core and is useless on the host (issue #34). It carries
// no target_compatible_with of its own — the generated core's compatibility must reach it, so a
// host `bazel build //...` skips it instead of compiling it with the host toolchain.
#include <Arduino.h>

int core_user_millis_since(unsigned long start) { return static_cast<int>(millis() - start); }
