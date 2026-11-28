// Package boardgen reads an Arduino core's boards.txt and platform.txt (with the arduino-cli
// parser, github.com/arduino/go-properties-orderedmap) and renders the core's BUILD file.
package boardgen

import "errors"

// Options select what to generate.
type Options struct {
	// CoreDir is the root of the extracted core package (the dir holding platform.txt).
	CoreDir string
	// Board is a board id from boards.txt (not a variants/ folder name).
	Board string
	// Menu maps a boards.txt menu id (e.g. "PartitionScheme") to an option id. A menu not set
	// here takes its default, which in Arduino is the first option listed for the board — the
	// same rule arduino-cli applies. An unknown menu or option is an error.
	Menu map[string]string
}

// Result is what one generation produces.
type Result struct {
	// BuildFile is the content of the core repository's BUILD file.
	BuildFile string
	// TargetSnippet is the cc.target(copts/cxxopts) block for the consumer's MODULE.bazel,
	// derived from platform.txt's compiler.c.flags and compiler.cpp.flags.
	TargetSnippet string
}

// Board is one entry of ListBoards.
type Board struct {
	ID      string // boards.txt id, e.g. "esp32"
	Name    string // <id>.name
	Variant string // <id>.build.variant
}

// Generate renders the BUILD file and the target snippet for opts.
func Generate(opts Options) (Result, error) {
	return Result{}, errors.New("not implemented") // TODO(pr-2): implement
}

// ListBoards returns every board defined in coreDir/boards.txt, in file order.
func ListBoards(coreDir string) ([]Board, error) {
	return nil, errors.New("not implemented") // TODO(pr-2): implement
}
