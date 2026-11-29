// prelink preprocesses one linker script of an Arduino core the way its
// prelink hook does: the toolchain's compiler as `gcc -CC -E -P`, then the
// INCLUDE references the mapping names rewritten to the paths they name.
//
//	prelink --preprocessor <compiler> --src <script> --out <script> \
//	    [--rewrite <include>=<path> ...] [--flag <f> ...]
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/mantasindrasius/bazel-arduino-framework/arduino/prelink"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "prelink:", err)
		os.Exit(1)
	}
}

func run() error {
	rewrites := rewriteFlags{}
	replacements := replacementFlags{}
	flags := flagList{}
	preprocessor := flag.String("preprocessor", "", "the compiler that runs the preprocessing (e.g. the toolchain's gcc)")
	src := flag.String("src", "", "the linker script (or its .ld.h header) to preprocess")
	out := flag.String("out", "", "the preprocessed linker script to write")
	flag.Var(&rewrites, "rewrite", "an INCLUDE reference to rewrite, as <include>=<path> (repeatable)")
	flag.Var(&replacements, "replace", "a textual rewrite of the output, as <line>=<replacement> (repeatable; splits on the first =)")
	flag.Var(&flags, "flag", "a preprocessor flag, in the prelink hook's order (repeatable)")
	flag.Parse()
	if *preprocessor == "" || *src == "" || *out == "" {
		fmt.Fprintln(os.Stderr, "usage: prelink --preprocessor <compiler> --src <script> --out <script> [--rewrite <include>=<path> ...] [--replace <line>=<replacement> ...] [--flag <f> ...]")
		os.Exit(2)
	}
	return prelink.Run(*preprocessor, rewrites, replacements, flags, *src, *out)
}

// rewriteFlags collects the repeated --rewrite <include>=<path> arguments.
type rewriteFlags map[string]string

func (r *rewriteFlags) String() string {
	if r == nil || *r == nil {
		return ""
	}
	var pairs []string
	for include, path := range *r {
		pairs = append(pairs, include+"="+path)
	}
	return fmt.Sprint(pairs)
}

func (r *rewriteFlags) Set(value string) error {
	include, path, found := strings.Cut(value, "=")
	if !found || include == "" || path == "" {
		return fmt.Errorf("--rewrite wants <include>=<path>, got %q", value)
	}
	if *r == nil {
		*r = rewriteFlags{}
	}
	(*r)[include] = path
	return nil
}

// replacementFlags collects the repeated --replace <line>=<replacement>
// arguments, split on the first =.
type replacementFlags []prelink.Replacement

func (r *replacementFlags) String() string {
	if r == nil || *r == nil {
		return ""
	}
	var pairs []string
	for _, replacement := range *r {
		pairs = append(pairs, replacement.From+"="+replacement.To)
	}
	return strings.Join(pairs, ",")
}

func (r *replacementFlags) Set(value string) error {
	from, to, found := strings.Cut(value, "=")
	if !found || from == "" || to == "" {
		return fmt.Errorf("--replace wants <line>=<replacement>, got %q", value)
	}
	*r = append(*r, prelink.Replacement{From: from, To: to})
	return nil
}

// flagList collects the repeated --flag <f> arguments.
type flagList []string

func (f *flagList) String() string { return fmt.Sprint(*f) }

func (f *flagList) Set(value string) error {
	*f = append(*f, value)
	return nil
}
