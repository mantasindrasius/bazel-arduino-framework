package boardgen

import "testing"

// arduino-esp32 1.x layout (tools/sdk/{include,lib,ld}), board esp32, default menu options.
func TestGenerate1x(t *testing.T) {
	res := generate(t, Options{CoreDir: "testdata/core_1x", Board: "esp32"})
	assertGolden(t, "core_1x_esp32.BUILD", res.BuildFile)
	assertGolden(t, "core_1x_esp32.target.txt", res.TargetSnippet)
}
