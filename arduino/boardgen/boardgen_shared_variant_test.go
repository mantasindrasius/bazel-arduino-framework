package boardgen

import (
	"strings"
	"testing"
)

// Two boards.txt boards that share one variants/ folder are distinct boards (woodstalk keyed
// boards by folder name and could not tell them apart).
func TestSharedVariantBoardsDiffer(t *testing.T) {
	a := generate(t, Options{CoreDir: "testdata/core_1x", Board: "boardA"})
	b := generate(t, Options{CoreDir: "testdata/core_1x", Board: "boardB"})
	assertGolden(t, "core_1x_boardA.BUILD", a.BuildFile)
	assertGolden(t, "core_1x_boardB.BUILD", b.BuildFile)
	for _, res := range []Result{a, b} {
		if !strings.Contains(res.BuildFile, `"variants/shared_variant/**"`) {
			t.Fatalf("both boards must use variants/shared_variant:\n%s", res.BuildFile)
		}
	}
}
