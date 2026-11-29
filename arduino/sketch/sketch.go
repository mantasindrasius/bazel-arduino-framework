// Package sketch turns the .ino files of an Arduino sketch into one C++ source, the way the
// Arduino builder preprocesses a sketch: the main file first, the other files sorted by base
// name, `#include <Arduino.h>` in front, prototypes for the functions the sketch defines, and
// `#line` directives that point compiler messages back at the .ino files.
package sketch

import (
	"fmt"
	"path"
	"sort"
	"strings"
)

// File is one .ino file of a sketch. Name is the path the `#line` directives carry.
type File struct {
	Name    string
	Content string
}

// Merge returns the C++ source of the sketch whose files are files and whose main file is the
// one named main.
func Merge(files []File, main string) ([]byte, error) {
	if main == "" {
		return nil, fmt.Errorf("sketch.Merge: no main file given")
	}
	var ordered []File
	var rest []File
	for _, f := range files {
		if path.Ext(f.Name) != ".ino" {
			return nil, fmt.Errorf("sketch.Merge: %s is not a .ino file", f.Name)
		}
		if f.Name == main {
			ordered = append(ordered, f)
		} else {
			rest = append(rest, f)
		}
	}
	if len(ordered) == 0 {
		return nil, fmt.Errorf("sketch.Merge: main file %q is not among the sketch's files", main)
	}
	sort.Slice(rest, func(i, j int) bool {
		pi, pj := path.Base(rest[i].Name), path.Base(rest[j].Name)
		if pi != pj {
			return pi < pj
		}
		return rest[i].Name < rest[j].Name
	})
	ordered = append(ordered, rest...)

	// The merged text, one entry per output line, with the file and the line within that file
	// each content line came from (file "" marks a generated line: the #include or a #line
	// directive itself).
	lines := []string{"#include <Arduino.h>"}
	type origin struct {
		file string
		line int
	}
	origins := make([]origin, 1, 16)
	for _, f := range ordered {
		lines = append(lines, fmt.Sprintf("#line 1 %q", f.Name))
		origins = append(origins, origin{})
		content := f.Content
		if !strings.HasSuffix(content, "\n") {
			content += "\n"
		}
		for n, l := range strings.Split(strings.TrimSuffix(content, "\n"), "\n") {
			lines = append(lines, l)
			origins = append(origins, origin{f.Name, n + 1})
		}
	}
	merged := strings.Join(lines, "\n") + "\n"

	// The scanner reads a copy of the merged text in which comments, string and character
	// literals and preprocessor lines are blanked out (same length, newlines kept), so tokens,
	// offsets and line numbers stay aligned with merged.
	clean := blank(merged)

	protos := []string{}
	insert := -1 // index into lines of the first function definition, -1 = none
	var insertOrigin origin
	segStart := 0
	parenDepth, braceDepth := 0, 0
	for i := 0; i < len(clean); {
		c := clean[i]
		switch {
		case isSpace(c):
			i++
		case c == '(':
			parenDepth++
			i++
		case c == ')':
			parenDepth--
			i++
		case c == '{':
			braceDepth++
			segStart = i + 1
			i++
		case c == '}':
			braceDepth--
			segStart = i + 1
			i++
		case c == ';':
			segStart = i + 1
			i++
		case isIdentStart(c):
			j := i
			for j < len(clean) && isIdentChar(clean[j]) {
				j++
			}
			word := clean[i:j]
			k := skipSpace(clean, j)
			// A name followed by `(` at file scope is a function head. Whether it defines a
			// function is decided after its parameter list: a `{` there opens the body;
			// anything else (a `;`, an initializer's continuation) is not a definition.
			if k < len(clean) && clean[k] == '(' && parenDepth == 0 && braceDepth == 0 {
				if close := matchParen(clean, k); close >= 0 {
					params := clean[k+1 : close]
					after := skipSpace(clean, close+1)
					if isDefinition(clean, after) {
						seg := collapseSpace(clean[segStart:i])
						// The name itself sits between the segment and the parameter list;
						// a pointer or reference return type joins it without a space.
						sep := " "
						if seg != "" && !isIdentChar(seg[len(seg)-1]) {
							sep = ""
						}
						proto := seg + sep + word + "(" + collapseSpace(params) + ");"
						worthy := seg != "" &&
							!hasWord(seg, "template") &&
							!strings.ContainsAny(seg, ":~") &&
							!hasWord(word, "if", "for", "while", "switch", "return", "sizeof") &&
							!hasTopLevelAssign(params)
						if worthy && !strings.Contains(clean, proto) {
							protos = append(protos, proto)
						}
						if insert < 0 {
							insert = lineOf(lines, segStart+firstNonSpace(clean[segStart:i]))
							insertOrigin = origins[insert]
						}
					}
				}
			}
			i = j
		default:
			i++
		}
	}

	if insert >= 0 && len(protos) > 0 {
		with := make([]string, 0, len(lines)+len(protos)+1)
		with = append(with, lines[:insert]...)
		with = append(with, protos...)
		with = append(with, fmt.Sprintf("#line %d %q", insertOrigin.line, insertOrigin.file))
		with = append(with, lines[insert:]...)
		lines = with
	}
	return []byte(strings.Join(lines, "\n") + "\n"), nil
}

// blank returns src with every character of its comments, string and character literals and
// preprocessor lines replaced by a space (newlines kept), so the result has the same length
// and the same line structure and a scanner over it sees no tokens from those regions.
func blank(src string) string {
	out := []byte(src)
	atLineStart := true
	i := 0
	for i < len(src) {
		c := src[i]
		switch {
		case c == '\n':
			atLineStart = true
			i++
		case isSpace(c):
			i++
		case c == '#' && atLineStart:
			for i < len(src) && src[i] != '\n' {
				out[i] = ' '
				i++
			}
		case c == '/' && i+1 < len(src) && src[i+1] == '/':
			for i < len(src) && src[i] != '\n' {
				out[i] = ' '
				i++
			}
		case c == '/' && i+1 < len(src) && src[i+1] == '*':
			end := strings.Index(src[i+2:], "*/")
			stop := len(src)
			if end >= 0 {
				stop = i + 2 + end + 2
			}
			for k := i; k < stop && k < len(src); k++ {
				if src[k] != '\n' {
					out[k] = ' '
				}
			}
			atLineStart = false
			i = stop
		case c == '"' || c == '\'':
			quote := c
			out[i] = ' '
			i++
			for i < len(src) {
				if src[i] == '\\' && i+1 < len(src) {
					out[i] = ' '
					out[i+1] = ' '
					i += 2
					continue
				}
				if src[i] == quote {
					out[i] = ' '
					i++
					break
				}
				if src[i] == '\n' {
					break // an unterminated literal stops at the end of its line
				}
				out[i] = ' '
				i++
			}
			atLineStart = false
		default:
			atLineStart = false
			i++
		}
	}
	return string(out)
}

func isSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\r' || c == '\n' || c == '\v' || c == '\f'
}

func isIdentStart(c byte) bool {
	return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isIdentChar(c byte) bool {
	return isIdentStart(c) || (c >= '0' && c <= '9')
}

func skipSpace(s string, i int) int {
	for i < len(s) && isSpace(s[i]) {
		i++
	}
	return i
}

// matchParen returns the index of the `)` closing the `(` at open, or -1.
func matchParen(s string, open int) int {
	depth := 0
	for i := open; i < len(s); i++ {
		switch s[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

// hasTopLevelAssign reports whether the parameter list contains a `=` outside nested
// parentheses — a default argument.
func hasTopLevelAssign(params string) bool {
	depth := 0
	for i := 0; i < len(params); i++ {
		switch params[i] {
		case '(':
			depth++
		case ')':
			depth--
		case '=':
			if depth == 0 {
				return true
			}
		}
	}
	return false
}

// isDefinition reports whether the tokens after a parameter list's closing `)` open a function
// body: a `{`, possibly after cv-qualifiers (`const`, `noexcept`, ...).
func isDefinition(s string, i int) bool {
	for i < len(s) {
		if isSpace(s[i]) {
			i++
			continue
		}
		if isIdentStart(s[i]) {
			j := i
			for j < len(s) && isIdentChar(s[j]) {
				j++
			}
			switch s[i:j] {
			case "const", "noexcept", "override", "final":
				i = j
				continue
			}
			return false
		}
		return s[i] == '{'
	}
	return false
}

// collapseSpace replaces every run of whitespace with one space and trims the ends, turning a
// declaration's prefix (`static inline\nint  twice`) into the text a prototype carries.
func collapseSpace(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// hasWord reports whether s contains any of the words as a whole word (s may be a declaration
// prefix with spaces, or a single word).
func hasWord(s string, words ...string) bool {
	f := " " + s + " "
	for _, w := range words {
		if strings.Contains(f, " "+w+" ") {
			return true
		}
	}
	return false
}

// lineOf returns the index of the line containing byte offset off.
func lineOf(lines []string, off int) int {
	seen := 0
	for i, l := range lines {
		if off < seen+len(l)+1 {
			return i
		}
		seen += len(l) + 1
	}
	return len(lines) - 1
}

// firstNonSpace returns the offset of the first non-whitespace byte of s, or len(s).
func firstNonSpace(s string) int {
	for i := 0; i < len(s); i++ {
		if !isSpace(s[i]) {
			return i
		}
	}
	return len(s)
}
