package boardgen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/arduino/go-paths-helper"
)

// The tests of the mappings a submodule-carrying core needs: include directories under
// the submodule's directory map to the label pinned at its commit even though the empty
// directory exists in the release archive; the generated BUILD file declares
// :core_headers for the mapped library to compile against (the core's sources call into
// it, so the full :core depends on the label and a dep back would be a cycle); a -l the
// search directories cannot resolve inside the core but whose directory names a mapped
// tool is provided by that tool; and the recipes' single-quoted tokens
// ('-DUSB_MANUFACTURER="…"') tokenize like the double-quoted ones.

// writeSubmoduleFixture writes a minimal recipe-driven core whose flags exercise the
// submodule mapping, the tool-resolved library, the single-quoted recipe tokens and the
// INCLUDE'd linker script.
func writeSubmoduleFixture(t *testing.T) string {
	t.Helper()
	dir := paths.New(t.TempDir())
	write := func(rel, content string) {
		path := dir.Join(rel)
		if err := os.MkdirAll(path.Parent().String(), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", path.Parent(), err)
		}
		if err := path.WriteFile([]byte(content)); err != nil {
			t.Fatalf("write %s: %v", path, err)
		}
	}
	write("platform.txt", `name=Test Core
version=1.0.0

compiler.c.flags=-c {build.float_flags} -std=gnu11
compiler.cpp.flags=-c {build.float_flags} -std=gnu++11
build.float_flags=-mfloat-abi=hard -u _printf_float
compiler.ldflags=-Wl,--gc-sections
compiler.arm.cmsis.c.flags="-I{runtime.tools.CMSIS-5.7.0.path}/CMSIS/Core/Include/"
compiler.arm.cmsis.ldflags="-L{runtime.tools.CMSIS-5.7.0.path}/CMSIS/DSP/Lib/GCC/" -larm_math
build.flags.nrf=-DSOFTDEVICE_PRESENT {compiler.arm.cmsis.c.flags} "-I{runtime.platform.path}/libraries/Sub/src/arduino"

recipe.c.o.pattern="{compiler.path}{compiler.c.cmd}" {compiler.c.flags} '-DUSB_MANUFACTURER="Adafruit"' {build.extra_flags} {build.flags.nrf} {includes} "{source_file}" -o "{object_file}"

recipe.c.combine.pattern="{compiler.path}{compiler.c.elf.cmd}" "-L{build.core.path}/linker" "-T{build.ldscript}" {compiler.ldflags} -o "{build.path}/{build.project_name}.elf" {object_files} -Wl,--start-group {compiler.arm.cmsis.ldflags} -lm "{build.path}/{archive_file}" -Wl,--end-group
`)
	write("boards.txt", `test.name=Test Board
test.build.mcu=cortex-m4
test.build.f_cpu=64000000
test.build.board=TEST_BOARD
test.build.core=nRF5
test.build.variant=test_variant
test.build.extra_flags=-DNRF_XXAA
test.build.ldscript=test.ld
`)
	write("cores/nRF5/core.c", "int core_var;\n")
	write("cores/nRF5/core.h", "#pragma once\n")
	write("variants/test_variant/variant.c", "int variant_var;\n")
	// The submodule's directory exists in the release archive but is empty.
	if err := os.MkdirAll(dir.Join("libraries/Sub/src/arduino").String(), 0o755); err != nil {
		t.Fatalf("mkdir submodule dir: %v", err)
	}
	write("cores/nRF5/linker/test.ld", `MEMORY
{
  FLASH (rx) : ORIGIN = 0x26000, LENGTH = 0xED000 - 0x26000
}

INCLUDE "nrf52_common.ld"
`)
	write("cores/nRF5/linker/nrf52_common.ld", `SECTIONS
{
  .text : { *(.text*) }
}
`)
	return dir.String()
}

func generateSubmoduleFixture(t *testing.T) Result {
	t.Helper()
	res, err := Generate(Options{
		CoreDir: writeSubmoduleFixture(t),
		Board:   "test",
		Arch:    "NRF52",
		Tools:   map[string]string{"CMSIS-5.7.0": "@cmsis//:cmsis"},
		Submodules: map[string]string{
			"libraries/Sub": "@sub//:lib",
		},
	})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	return res
}

func TestGenerateSubmoduleCoreHeaders(t *testing.T) {
	res := generateSubmoduleFixture(t)

	// The headers-only view exists for the mapped library and carries the core's
	// headers, defines and include directories — but not the mapped library itself
	// (it depends on :core_headers, not the other way).
	if !strings.Contains(res.BuildFile, `name = "core_headers"`) {
		t.Fatalf("generated BUILD file has no :core_headers:\n%s", res.BuildFile)
	}
	deps := depsOf(t, res.BuildFile, "core_headers")
	if len(deps) != 1 || deps[0] != "@cmsis//:cmsis" {
		t.Fatalf(":core_headers deps = %v, want [@cmsis//:cmsis]", deps)
	}
	if includes := attrList(t, res.BuildFile, "core_headers", "includes"); !contains(includes, "cores/nRF5") {
		t.Fatalf(":core_headers includes = %v, want the core's include directories", includes)
	}
}

func TestGenerateSubmoduleIncludeMapped(t *testing.T) {
	res := generateSubmoduleFixture(t)

	// The submodule's include directory is a dep on the label, not an include
	// directory of the core (the directory in the core package is empty).
	for _, include := range attrList(t, res.BuildFile, "core", "includes") {
		if strings.Contains(include, "libraries/Sub") {
			t.Fatalf(":core includes name the empty submodule directory: %v", include)
		}
	}
	deps := depsOf(t, res.BuildFile, "core")
	if !contains(deps, "@sub//:lib") {
		t.Fatalf(":core deps = %v, want the mapped submodule label", deps)
	}
}

func TestGenerateToolLibraryDroppedFromLinkopts(t *testing.T) {
	res := generateSubmoduleFixture(t)

	// The CMSIS math library's archive lives under the mapped tool's path: no -l
	// flag names it (the linker would not find it); the tool's label — a dep of
	// :core — provides it.
	for _, linkopt := range attrList(t, res.BuildFile, "core", "linkopts") {
		if strings.Contains(linkopt, "arm_math") {
			t.Fatalf(":core linkopts keep the tool-resolved -l: %v", linkopt)
		}
	}
	deps := depsOf(t, res.BuildFile, "core")
	if !contains(deps, "@cmsis//:cmsis") {
		t.Fatalf(":core deps = %v, want the tool label that provides -larm_math", deps)
	}
}

func TestGenerateSingleQuotedDefineKeepsValueQuotes(t *testing.T) {
	res := generateSubmoduleFixture(t)

	// The recipe's single-quoted '-DUSB_MANUFACTURER="Adafruit"' reaches the
	// compiler with the value's quotes in place, escaped for the BUILD file.
	defines := attrList(t, res.BuildFile, "core", "defines")
	if !contains(defines, `USB_MANUFACTURER=\\\"Adafruit\\\"`) {
		t.Fatalf(":core defines = %v, want the single-quoted recipe define", defines)
	}
}

func TestGenerateIncludeLinkerScriptDir(t *testing.T) {
	res := generateSubmoduleFixture(t)

	// The linker searches INCLUDE files in the current directory and the -L
	// directories only: the scripts sit in the flat :ld_dir tree artifact, the
	// linkopts -L it and take the -T script out of it.
	if srcs := filegroupSrcs(t, res.BuildFile, "ld_scripts"); len(srcs) != 1 || srcs[0] != ":ld_dir" {
		t.Fatalf(":ld_scripts srcs = %v, want [:ld_dir]", srcs)
	}
	dirSrcs := filegroupSrcs(t, res.BuildFile, "ld_dir")
	if !contains(dirSrcs, "cores/nRF5/linker/test.ld") || !contains(dirSrcs, "cores/nRF5/linker/nrf52_common.ld") {
		t.Fatalf(":ld_dir srcs = %v, want both linker scripts", dirSrcs)
	}
	linkopts := attrList(t, res.BuildFile, "core", "linkopts")
	if !contains(linkopts, "-L$(execpath :ld_dir)") {
		t.Fatalf(":core linkopts = %v, want the -L of the scripts' directory", linkopts)
	}
	if !contains(linkopts, "-T$(execpath :ld_dir)/test.ld") {
		t.Fatalf(":core linkopts = %v, want the -T from the scripts' directory", linkopts)
	}
}

func TestGenerateTargetSnippetDropsLinkOnlyFlags(t *testing.T) {
	res := generateSubmoduleFixture(t)

	// -u _printf_float is a link flag the compile and link recipes share through
	// build.float_flags: the target snippet's copts carry no -u (the generated
	// :core's linkopts carry it from the link recipe).
	if strings.Contains(res.TargetSnippet, "_printf_float") {
		t.Fatalf("target snippet keeps the link-only -u argument:\n%s", res.TargetSnippet)
	}
	if !strings.Contains(res.TargetSnippet, "-mfloat-abi=hard") {
		t.Fatalf("target snippet lost the compile flags of build.float_flags:\n%s", res.TargetSnippet)
	}
}

// TestEscapeDefineQuotes covers the escaping directly: a quoted value keeps its quotes
// (escaped) and its spaces (escaped — the definition must stay one token), and a value
// already escaped in the recipe is not escaped twice.
func TestEscapeDefineQuotes(t *testing.T) {
	cases := [][2]string{
		{`USB_PRODUCT="Feather nRF52840 Express"`, `USB_PRODUCT=\"Feather\ nRF52840\ Express\"`},
		{`VARIANT_H=\"stm32f4xx.h\"`, `VARIANT_H=\"stm32f4xx.h\"`},
		{`BOARD_NAME="NUCLEO_F411RE"`, `BOARD_NAME=\"NUCLEO_F411RE\"`},
	}
	for _, want := range cases {
		if got := escapeDefineQuotes(want[0]); got != want[1] {
			t.Fatalf("escapeDefineQuotes(%q) = %q, want %q", want[0], got, want[1])
		}
	}
}

// TestSplitFlagsSingleQuotes covers the tokenizer directly: a single-quoted run is one
// token whose enclosing quotes are dropped and whose double-quoted interior keeps its
// quotes with keepQuotes.
func TestSplitFlagsSingleQuotes(t *testing.T) {
	got := splitFlags(`a '-DNAME="value"' b`, true)
	want := []string{"a", `-DNAME="value"`, "b"}
	if len(got) != len(want) {
		t.Fatalf("splitFlags keepQuotes: got %q, want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("splitFlags keepQuotes: got %q, want %q", got, want)
		}
	}

	got = splitFlags(`a '-DNAME="value"' b`, false)
	want = []string{"a", "-DNAME=value", "b"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("splitFlags plain: got %q, want %q", got, want)
		}
	}

	// A double-quoted run enclosing a single-quoted interior keeps the interior's
	// quotes with keepQuotes.
	got = splitFlags(`"-DNAME='value'"`, true)
	if len(got) != 1 || got[0] != `-DNAME='value'` {
		t.Fatalf("splitFlags nested: got %q, want [-DNAME='value']", got)
	}
}

// TestGenerateIncludeTargetNormalizesAbsoluteDirs covers the absolute include
// directories ({runtime.platform.path}/…): the mapped prefixes are core-relative, so an
// absolute directory is judged after it is made relative to the core.
func TestGenerateIncludeTargetNormalizesAbsoluteDirs(t *testing.T) {
	dir := writeSubmoduleFixture(t)
	c, err := load(Options{
		CoreDir: dir,
		Board:   "test",
		Arch:    "NRF52",
		Tools:   map[string]string{"CMSIS-5.7.0": "@cmsis//:cmsis"},
		Submodules: map[string]string{
			"libraries/Sub": "@sub//:lib",
		},
	})
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	abs := filepath.Join(dir, "libraries", "Sub", "src", "arduino")
	_, label, err := c.includeTarget(abs)
	if err != nil {
		t.Fatalf("includeTarget(%s): %v", abs, err)
	}
	if label != "@sub//:lib" {
		t.Fatalf("includeTarget(%s) label = %q, want @sub//:lib", abs, label)
	}
}

// --- small readers over a generated BUILD file's text ---

func blockOf(t *testing.T, buildFile, name string) string {
	t.Helper()
	marker := `name = "` + name + `"`
	index := strings.Index(buildFile, marker)
	if index < 0 {
		t.Fatalf("generated BUILD file has no %s target:\n%s", name, buildFile)
	}
	// The target's text runs to the closing parenthesis at the top level: the
	// generated file closes every rule with a ")" in column 0.
	end := strings.Index(buildFile[index:], "\n)\n")
	if end < 0 {
		t.Fatalf("unbalanced BUILD file text at %s", name)
	}
	return buildFile[index : index+end]
}

// attrList returns the string list of one attribute of one target.
func attrList(t *testing.T, buildFile, name, attr string) []string {
	t.Helper()
	block := blockOf(t, buildFile, name)
	marker := attr + " = ["
	start := strings.Index(block, marker)
	if start < 0 {
		t.Fatalf("%s has no %s attribute:\n%s", name, attr, block)
	}
	end := strings.Index(block[start:], "],")
	if end < 0 {
		t.Fatalf("%s's %s list is not closed:\n%s", name, attr, block)
	}
	var out []string
	for _, line := range strings.Split(block[start:start+end], "\n")[1:] {
		line = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(line), ","))
		line = strings.TrimPrefix(line, "\"")
		line = strings.TrimSuffix(line, "\"")
		if line != "" {
			out = append(out, line)
		}
	}
	return out
}

// depsOf returns the deps of one target.
func depsOf(t *testing.T, buildFile, name string) []string {
	t.Helper()
	return attrList(t, buildFile, name, "deps")
}

// filegroupSrcs returns the srcs of one filegroup.
func filegroupSrcs(t *testing.T, buildFile, name string) []string {
	t.Helper()
	return attrList(t, buildFile, name, "srcs")
}

func contains(list []string, want string) bool {
	for _, item := range list {
		if item == want {
			return true
		}
	}
	return false
}
