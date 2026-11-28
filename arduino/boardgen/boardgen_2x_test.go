package boardgen

import "testing"

// arduino-esp32 2.x layout (2.0.14): the SDK under tools/sdk/esp32 and the flags INLINE in
// platform.txt as chip-suffixed keys (compiler.cpreprocessor.flags.esp32, compiler.c.elf.libs.esp32,
// …) selected through {build.mcu}; build.memory_type = {build.boot}_qspi (esp32: dio_qspi).
func TestGenerate2x(t *testing.T) {
	res := generate(t, Options{CoreDir: "testdata/core_2x", Board: "esp32"})
	assertGolden(t, "core_2x_esp32.BUILD", res.BuildFile)
	assertGolden(t, "core_2x_esp32.target.txt", res.TargetSnippet)
}
