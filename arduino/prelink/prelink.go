// Package prelink preprocesses an Arduino core's linker scripts the way its
// prelink hooks do: the toolchain's compiler runs as `gcc -CC -E -P <flags>
// <src> -o <out>` (the shape of the ESP8266 core's
// recipe.hooks.linking.prelink.* patterns), then the INCLUDE references the
// mapping names are rewritten to the paths of the files they name.
package prelink

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// Run preprocesses src into out with the preprocessor and rewrites the mapped
// INCLUDE references of the output.
//
// The preprocessing runs as `<preprocessor> <flags> -x c <src> -o <out>`: the
// `-x c` makes the preprocessor treat every input as C, the way the Arduino
// builder's prelink hooks preprocess a `.ld` file through its `.ld.h` copy.
func Run(preprocessor string, rewrites map[string]string, replacements []Replacement, flags []string, src, out string) error {
	args := append(append(append([]string{}, flags...), "-x", "c"), src, "-o", out)
	command := exec.Command(preprocessor, args...)
	command.Stderr = os.Stderr
	if err := command.Run(); err != nil {
		return fmt.Errorf("%s %s: %w", preprocessor, strings.Join(args, " "), err)
	}
	content, err := os.ReadFile(out)
	if err != nil {
		return fmt.Errorf("reading %s: %w", out, err)
	}
	text := string(content)
	for _, replacement := range replacements {
		text = strings.ReplaceAll(text, replacement.From, replacement.To)
	}
	text = rewriteIncludes(text, rewrites)
	if err := os.WriteFile(out, []byte(text), 0o644); err != nil {
		return fmt.Errorf("writing %s: %w", out, err)
	}
	return nil
}

// Replacement is one textual rewrite of a prelink output: every occurrence of
// From becomes To.
type Replacement struct {
	From, To string
}

// rewriteIncludes rewrites the INCLUDE references of the linker script text:
// a line holding only `INCLUDE "<name>"` (or the bare form), where name is in
// rewrites, becomes `INCLUDE "<the mapped path>"`. References the mapping
// does not name are left alone — they resolve the way the core expects them
// to.
func rewriteIncludes(text string, rewrites map[string]string) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		rest, ok := strings.CutPrefix(trimmed, "INCLUDE")
		if !ok {
			continue
		}
		name := strings.Trim(strings.TrimSpace(rest), `"`)
		to, mapped := rewrites[name]
		if !mapped {
			continue
		}
		lines[i] = fmt.Sprintf("INCLUDE %q", to)
	}
	return strings.Join(lines, "\n")
}
