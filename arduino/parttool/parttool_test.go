package parttool

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// The golden .bin files were produced by arduino-esp32 1.0.6's tools/gen_esp32part.py from the
// .csv files next to them (`python3 gen_esp32part.py -q default.csv default.bin`).
func TestFromCSVMatchesGenEsp32part(t *testing.T) {
	for _, name := range []string{"default", "min_spiffs"} {
		t.Run(name, func(t *testing.T) {
			csv, err := os.ReadFile(filepath.Join("testdata", name+".csv"))
			if err != nil {
				t.Fatal(err)
			}
			want, err := os.ReadFile(filepath.Join("testdata", name+".bin"))
			if err != nil {
				t.Fatal(err)
			}
			got, err := FromCSV(csv)
			if err != nil {
				t.Fatalf("FromCSV: %v", err)
			}
			if !bytes.Equal(got, want) {
				t.Fatalf("table differs from gen_esp32part.py output: got %d bytes, want %d; first difference at byte %d", len(got), len(want), firstDiff(got, want))
			}
		})
	}
}

func TestFromCSVRejectsOverlap(t *testing.T) {
	csv := []byte("nvs, data, nvs, 0x9000, 0x5000,\nbad, data, nvs, 0xa000, 0x1000,\n")
	if _, err := FromCSV(csv); err == nil {
		t.Fatal("FromCSV accepted overlapping partitions")
	}
}

func firstDiff(a, b []byte) int {
	for i := 0; i < len(a) && i < len(b); i++ {
		if a[i] != b[i] {
			return i
		}
	}
	if len(a) < len(b) {
		return len(a)
	}
	return len(b)
}
