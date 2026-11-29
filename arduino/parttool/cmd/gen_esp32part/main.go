// gen_esp32part converts a partition table CSV to its binary form: gen_esp32part <in.csv> <out.bin>.
package main

import (
	"fmt"
	"os"

	"github.com/mantasindrasius/bazel-arduino-framework/arduino/parttool"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: gen_esp32part <in.csv> <out.bin>")
		os.Exit(2)
	}
	csv, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	table, err := parttool.FromCSV(csv)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := os.WriteFile(os.Args[2], table, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
