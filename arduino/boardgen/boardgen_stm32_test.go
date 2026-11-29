package boardgen

import "testing"

// STM32duino 3.x: a recipe-driven core. It defines no compiler.cpreprocessor.flags and
// no compiler.c.elf.libs — its defines and include directories live in the compile
// recipe's flags section ({build.info.flags}, {compiler.stm.extra_include},
// {compiler.arm.cmsis.c.flags}) and its link command (the linker scripts as
// -Wl,--default-script and -Wl,--script, the libraries as -l) in
// recipe.c.combine.pattern. The board's mcu and variant come from the pnum menu, and
// the platform's architecture is not its mcu (cortex-m4 boards, architecture stm32):
// passed with --arch. The CMSIS include directories live in tool packages outside the
// core ({runtime.tools.CMSIS-6.3.0.path}…), mapped to BUILD labels with --tool.
func TestGenerateStm32(t *testing.T) {
	res := generate(t, Options{
		CoreDir: "testdata/core_stm32",
		Board:   "Nucleo_64",
		Menu:    map[string]string{"pnum": "NUCLEO_F411RE"},
		Arch:    "STM32",
		Tools: map[string]string{
			"CMSIS-6.3.0":      "@cmsis_6//:cmsis",
			"CMSIS_DSP-1.17.0": "@cmsis_dsp//:cmsis",
			// cores/arduino/api is a git submodule of the core, empty in the release
			// archive: its include directories are mapped by path prefix.
			"cores/arduino/api": "@arduino_api//:api",
		},
	})
	assertGolden(t, "core_stm32_nucleo_f411re.BUILD", res.BuildFile)
	assertGolden(t, "core_stm32_nucleo_f411re.target.txt", res.TargetSnippet)
}

// An include directory under a tool package that no --tool maps is an error naming the
// tool, not a broken include path in the generated BUILD file.
func TestGenerateStm32UnmappedTool(t *testing.T) {
	_, err := Generate(Options{
		CoreDir: "testdata/core_stm32",
		Board:   "Nucleo_64",
		Menu:    map[string]string{"pnum": "NUCLEO_F411RE"},
		Arch:    "STM32",
	})
	if err == nil {
		t.Fatal("Generate without --tool mappings: want an error naming the unmapped tool, got none")
	}
}
