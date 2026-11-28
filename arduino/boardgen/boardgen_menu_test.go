package boardgen

import (
	"strings"
	"testing"
)

// --menu picks an option that is not the first one listed (woodstalk always took options[0]).
func TestGenerateMenuOption(t *testing.T) {
	res := generate(t, Options{
		CoreDir: "testdata/core_1x",
		Board:   "esp32",
		Menu:    map[string]string{"PartitionScheme": "min_spiffs"},
	})
	assertGolden(t, "core_1x_esp32_min_spiffs.BUILD", res.BuildFile)
}

// An unset menu takes its default (the first listed option) and records it in the header.
func TestGenerateMenuDefaultIsRecorded(t *testing.T) {
	res := generate(t, Options{CoreDir: "testdata/core_1x", Board: "esp32"})
	if !strings.Contains(res.BuildFile, "#   --menu PartitionScheme=default") {
		t.Fatalf("an unset menu must record its default option:\n%s", res.BuildFile)
	}
}

func TestGenerateUnknownMenuOptionFails(t *testing.T) {
	_, err := Generate(Options{
		CoreDir: "testdata/core_1x",
		Board:   "esp32",
		Menu:    map[string]string{"PartitionScheme": "no_such_option"},
	})
	if err == nil || !strings.Contains(err.Error(), "no_such_option") {
		t.Fatalf("an unknown option must fail naming it, got %v", err)
	}
}
