package boardgen

import "testing"

// The ESP8266 core's prelink shape as 3.0.2 ships it: recipe.hooks.linking.prelink
// copies {build.flash_ld} into the build directory and preprocesses it and
// eagle.app.v6.common.ld.h with the toolchain's compiler (`gcc -CC -E -P`, the
// vtable and mmu flags). The generated BUILD carries the prelink targets, and the
// -T option that names the flash script carries it as a Bazel location expression.
func TestGeneratePrelink(t *testing.T) {
	res := generate(t, Options{CoreDir: "testdata/core_prelink", Board: "boardA", CcTarget: "esp8266"})
	assertGolden(t, "core_prelink_boardA.BUILD", res.BuildFile)
}

// The prelink tool is the cc tool of a cc.target of the consumer: a core with
// prelink hooks cannot be generated without one.
func TestGeneratePrelinkRequiresCcTarget(t *testing.T) {
	if _, err := Generate(Options{CoreDir: "testdata/core_prelink", Board: "boardA"}); err == nil {
		t.Fatal("Generate without --cc-target: want an error, got none")
	}
}
