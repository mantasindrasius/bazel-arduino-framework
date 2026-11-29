// Command board_gen writes the BUILD file of an Arduino core for one board.
//
//	bazel run @bazel_arduino_framework//arduino:board_gen -- --core <dir> --board <id> \
//	    [--menu <menu>=<option> ...] [--arch <arch>] [--tool <name>=<label> ...] \
//	    [--list-boards] --out <file>
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/mantasindrasius/bazel-arduino-framework/arduino/boardgen"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "board_gen:", err)
		os.Exit(1)
	}
}

func run() error {
	// Under `bazel run` the arguments are relative to the invoking workspace; a plain
	// run's working directory already is.
	if wd := os.Getenv("BUILD_WORKING_DIRECTORY"); wd != "" {
		if err := os.Chdir(wd); err != nil {
			return fmt.Errorf("chdir to %s: %w", wd, err)
		}
	}

	menus := menuFlags{}
	tools := toolFlags{}
	submodules := toolFlags{}
	core := flag.String("core", "", "the extracted core package's directory (holds boards.txt and platform.txt)")
	board := flag.String("board", "", "the boards.txt board id to generate for")
	ccTarget := flag.String("cc-target", "", "the cc.target whose toolchain runs the core's prelink hooks (required when the core preprocesses linker scripts)")
	arch := flag.String("arch", "", "the platform's architecture (the ARDUINO_ARCH_<arch> define); default: the upper-cased build.mcu")
	listBoards := flag.Bool("list-boards", false, "list the boards of --core instead of generating")
	out := flag.String("out", "", "the BUILD file to write (required unless --list-boards)")
	flag.Var(&menus, "menu", "a menu option to select, as <menu>=<option> (repeatable)")
	flag.Var(&tools, "tool", "the BUILD label providing a tool package's headers, as <name>=<label> (repeatable): an include directory under {runtime.tools.<name>.path} is outside the core and is carried as a dep on the label")
	flag.Var(&submodules, "submodule", "the BUILD label pinned at a git submodule of the core, as <dir>=<label> (repeatable): the submodule's directory is empty in the release archive; include directories under it are carried as a dep on the label, and the generated BUILD file declares :core_headers for the label's cc_library to depend on")
	flag.Parse()

	if *core == "" {
		return fmt.Errorf("--core is required")
	}

	if *listBoards {
		boards, err := boardgen.ListBoards(*core)
		if err != nil {
			return err
		}
		for _, b := range boards {
			fmt.Printf("%s\t%s\t%s\n", b.ID, b.Name, b.Variant)
		}
		return nil
	}

	if *board == "" {
		return fmt.Errorf("--board is required")
	}
	if *out == "" {
		return fmt.Errorf("--out is required")
	}

	res, err := boardgen.Generate(boardgen.Options{
		CoreDir:    *core,
		Board:      *board,
		Menu:       menus,
		CcTarget:   *ccTarget,
		Arch:       *arch,
		Tools:      tools,
		Submodules: submodules,
	})
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
		return fmt.Errorf("creating %s: %w", filepath.Dir(*out), err)
	}
	if err := os.WriteFile(*out, []byte(res.BuildFile), 0o644); err != nil {
		return fmt.Errorf("writing %s: %w", *out, err)
	}
	fmt.Print(res.TargetSnippet)
	return nil
}

// menuFlags collects the repeated --menu <menu>=<option> arguments.
type menuFlags map[string]string

func (m *menuFlags) String() string {
	if m == nil || *m == nil {
		return ""
	}
	var pairs []string
	for menu, option := range *m {
		pairs = append(pairs, menu+"="+option)
	}
	sort.Strings(pairs)
	return strings.Join(pairs, ",")
}

func (m *menuFlags) Set(value string) error {
	menu, option, found := strings.Cut(value, "=")
	if !found || menu == "" || option == "" {
		return fmt.Errorf("--menu wants <menu>=<option>, got %q", value)
	}
	if *m == nil {
		*m = menuFlags{}
	}
	(*m)[menu] = option
	return nil
}

// toolFlags collects the repeated --tool <name>=<label> arguments.
type toolFlags map[string]string

func (t *toolFlags) String() string {
	if t == nil || *t == nil {
		return ""
	}
	var pairs []string
	for tool, label := range *t {
		pairs = append(pairs, tool+"="+label)
	}
	sort.Strings(pairs)
	return strings.Join(pairs, ",")
}

func (t *toolFlags) Set(value string) error {
	tool, label, found := strings.Cut(value, "=")
	if !found || tool == "" || label == "" {
		return fmt.Errorf("--tool wants <name>=<label>, got %q", value)
	}
	if *t == nil {
		*t = toolFlags{}
	}
	(*t)[tool] = label
	return nil
}
