// Command board_gen writes the BUILD file of an Arduino core for one board.
//
//	bazel run @bazel_cc_hermetic//arduino:board_gen -- --core <dir> --board <id> \
//	    [--menu <menu>=<option> ...] [--list-boards] --out <file>
package main

import (
	"fmt"
	"os"

	_ "github.com/mantasindrasius/bazel-cc-hermetic/arduino/boardgen"
)

func main() {
	// TODO(pr-2): implement — parse flags, call boardgen.ListBoards / boardgen.Generate, write --out
	// (relative paths resolve against BUILD_WORKING_DIRECTORY under `bazel run`).
	fmt.Fprintln(os.Stderr, "board_gen: not implemented")
	os.Exit(1)
}
