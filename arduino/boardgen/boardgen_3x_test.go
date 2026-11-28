package boardgen

import "testing"

// arduino-esp32 3.x layout: the flags live in response files (@{compiler.sdk.path}/flags/*:
// defines, includes, c_flags, cpp_flags, ld_flags, ld_scripts, ld_libs) that platform.txt
// references; their contents must be expanded (-iprefix + -iwithprefixbefore for includes).
func TestGenerate3x(t *testing.T) {
	res := generate(t, Options{CoreDir: "testdata/core_3x", Board: "esp32"})
	assertGolden(t, "core_3x_esp32.BUILD", res.BuildFile)
	assertGolden(t, "core_3x_esp32.target.txt", res.TargetSnippet)
}
