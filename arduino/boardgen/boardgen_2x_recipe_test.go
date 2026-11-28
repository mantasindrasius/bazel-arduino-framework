package boardgen

import "testing"

// arduino-esp32 2.0.14 as it actually ships: the chip-suffixed flags carry the -T and -l
// names bare and the -L search directories (the SDK lib, ld and memory-type dirs) live
// only in recipe.c.combine.pattern — not, as the core_2x fixture models, in a
// compiler.c.elf.flags wrapper.
func TestGenerate2xRecipeSearchDirs(t *testing.T) {
	res := generate(t, Options{CoreDir: "testdata/core_2x_recipe", Board: "esp32"})
	assertGolden(t, "core_2x_recipe_esp32.BUILD", res.BuildFile)
	assertGolden(t, "core_2x_recipe_esp32.target.txt", res.TargetSnippet)
}
