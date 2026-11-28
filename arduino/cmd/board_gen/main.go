// Command board_gen writes the BUILD file of an Arduino core for one board.
//
//	bazel run @bazel_cc_hermetic//arduino:board_gen -- --core <dir> --board <id> \
//	    [--menu <menu>=<option> ...] [--list-boards] --out <file>
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/mantasindrasius/bazel-cc-hermetic/arduino/boardgen"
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
	core := flag.String("core", "", "the extracted core package's directory (holds boards.txt and platform.txt)")
	board := flag.String("board", "", "the boards.txt board id to generate for")
	ccTarget := flag.String("cc-target", "", "the cc.target whose toolchain runs the core's prelink hooks (required when the core preprocesses linker scripts)")
	listBoards := flag.Bool("list-boards", false, "list the boards of --core instead of generating")
	out := flag.String("out", "", "the BUILD file to write (required unless --list-boards)")
	flag.Var(&menus, "menu", "a menu option to select, as <menu>=<option> (repeatable)")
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
		CoreDir:  *core,
		Board:    *board,
		Menu:     menus,
		CcTarget: *ccTarget,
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
