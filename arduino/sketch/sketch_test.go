package sketch

import (
	"regexp"
	"strings"
	"testing"
)

func merge(t *testing.T, main string, files ...File) []string {
	t.Helper()
	out, err := Merge(files, main)
	if err != nil {
		t.Fatalf("Merge: %v", err)
	}
	return strings.Split(string(out), "\n")
}

// index returns the index of the first line equal to want at or after from, or fails.
func index(t *testing.T, lines []string, from int, want string) int {
	t.Helper()
	for i := from; i < len(lines); i++ {
		if lines[i] == want {
			return i
		}
	}
	t.Fatalf("line %q not found after line %d in:\n%s", want, from, strings.Join(lines, "\n"))
	return -1
}

func count(lines []string, pattern string) int {
	re := regexp.MustCompile(pattern)
	n := 0
	for _, l := range lines {
		if re.MatchString(l) {
			n++
		}
	}
	return n
}

func TestMergeOrdersTabs(t *testing.T) {
	lines := merge(t, "main.ino",
		File{"b.ino", "int b_value() { return 2; }\n"},
		File{"main.ino", "void setup() {}\nvoid loop() {}\n"},
		File{"a.ino", "int a_value() { return 1; }\n"},
	)
	if lines[0] != "#include <Arduino.h>" {
		t.Fatalf("first line = %q, want #include <Arduino.h>", lines[0])
	}
	m := index(t, lines, 1, "void setup() {}")
	a := index(t, lines, m, "#line 1 \"a.ino\"")
	if lines[a+1] != "int a_value() { return 1; }" {
		t.Errorf("a.ino does not follow its #line: %q", lines[a+1])
	}
	b := index(t, lines, a, "#line 1 \"b.ino\"")
	if lines[b+1] != "int b_value() { return 2; }" {
		t.Errorf("b.ino does not follow its #line: %q", lines[b+1])
	}
}

func TestPrototypeForForwardCall(t *testing.T) {
	src := "// A sketch whose setup() calls a function defined below it.\n" +
		"#include <Wire.h>\n" +
		"\n" +
		"void setup() {\n" +
		"  report();\n" +
		"}\n" +
		"\n" +
		"void loop() {}\n" +
		"\n" +
		"void report() {\n" +
		"  Serial.println(\"x\");\n" +
		"}\n"
	lines := merge(t, "main.ino", File{"main.ino", src})
	include := index(t, lines, 0, "#include <Wire.h>")
	proto := index(t, lines, include, "void report();")
	index(t, lines, include, "void setup();")
	index(t, lines, include, "void loop();")
	def := index(t, lines, proto, "void setup() {")
	if lines[def-1] != "#line 4 \"main.ino\"" {
		t.Errorf("line before the first definition = %q, want #line 4 \"main.ino\"", lines[def-1])
	}
}

func TestNoPrototypeForDeclaredFunction(t *testing.T) {
	src := "int add(int a, int b);\n" +
		"void setup() { add(1, 2); }\n" +
		"void loop() {}\n" +
		"int add(int a, int b) { return a + b; }\n"
	lines := merge(t, "main.ino", File{"main.ino", src})
	if n := count(lines, `^int add\(int a, int b\);$`); n != 1 {
		t.Errorf("found %d declarations of add, want the hand-written one only", n)
	}
}

func TestPrototypeKeepsQualifiers(t *testing.T) {
	src := "void setup() { twice(2); }\n" +
		"void loop() {}\n" +
		"static inline int twice(int a) { return 2 * a; }\n"
	lines := merge(t, "main.ino", File{"main.ino", src})
	index(t, lines, 0, "static inline int twice(int a);")
}

func TestNoPrototypeWhereTheBuilderGivesNone(t *testing.T) {
	src := "// void in_comment() {}\n" +
		"/* void in_block_comment() {} */\n" +
		"const char *text = \"void in_string() {}\";\n" +
		"void defaulted(int a = 1) {}\n" +
		"template <typename T> T identity(T v) { return v; }\n" +
		"struct Counter {\n" +
		"  void bump() { n++; }\n" +
		"  int n;\n" +
		"};\n" +
		"namespace util {\n" +
		"void helper() {}\n" +
		"}\n" +
		"void setup() {}\n" +
		"void loop() {}\n"
	lines := merge(t, "main.ino", File{"main.ino", src})
	index(t, lines, 0, "void setup();")
	for _, name := range []string{"in_comment", "in_block_comment", "in_string", "defaulted", "identity", "bump", "helper"} {
		if n := count(lines, `^[^/"]*\b`+name+`\([^)]*\);$`); n != 0 {
			t.Errorf("found %d prototypes of %s, want none", n, name)
		}
	}
}

func TestMergeErrors(t *testing.T) {
	if _, err := Merge([]File{{"a.ino", "void setup() {}\n"}}, "main.ino"); err == nil {
		t.Error("Merge with a main file that is not among the files: want an error")
	}
	if _, err := Merge([]File{{"main.ino", "void setup() {}\n"}, {"util.cpp", "int x;\n"}}, "main.ino"); err == nil {
		t.Error("Merge with a non-.ino file: want an error")
	}
}
