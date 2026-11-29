package boardgen

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
)

// standardDefines are the defines arduino-cli adds around every recipe: the F_CPU of
// the board (boards that define none — STM32duino computes its clock in code — get
// none), the IDE version (ARDUINO), the board, the architecture, the board name and
// the variant.
func (c *core) standardDefines(boardName, variant, arch string) []string {
	defines := []string{}
	if c.props.ContainsKey("build.f_cpu") {
		defines = append(defines, "F_CPU="+c.prop("build.f_cpu"))
	}
	return append(defines,
		"ARDUINO="+arduinoIDEVersion,
		"ARDUINO_"+boardName,
		"ARDUINO_ARCH_"+arch,
		`ARDUINO_BOARD=\"`+boardName+`\"`,
		`ARDUINO_VARIANT=\"`+variant+`\"`,
	)
}

// dedup removes duplicate values, keeping the first occurrence's position.
func dedup(values []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, value := range values {
		if !seen[value] {
			seen[value] = true
			out = append(out, value)
		}
	}
	return out
}

// link walks the link command of the core's build: an ESP-style core (with
// compiler.c.elf.libs) from its libs line and elf flags, a recipe-driven core
// (STM32duino) from its combine recipe.
func (c *core) link() (linkopts, ldScripts []string, libs []sdkLib, libTokens []libToken, post []string, scriptTargets []ldScriptTarget, err error) {
	if c.props.ContainsKey("compiler.c.elf.libs") {
		linkopts, ldScripts, libs, libTokens, err = c.linkFlags()
		return linkopts, ldScripts, libs, libTokens, nil, nil, err
	}
	return c.recipeLinkFlags()
}

// renderBuildFile renders the content of the core repository's BUILD file: the sources,
// headers, defines and include directories of the chosen board's build, the prebuilt SDK
// libraries as cc_imports, the linker scripts and one cc_library per bundled library.
//
// steps are the core's prelink steps (empty when the core has no prelink hooks): the
// generated BUILD carries the prelink rules that produce their outputs and the -T options
// and link inputs that carry them into the link.
func (c *core) renderBuildFile(steps []prelinkStep) (string, error) {
	mcu := c.prop("build.mcu")
	boardName := c.prop("build.board")
	variant := c.prop("build.variant")
	coreName := c.prop("build.core")
	if mcu == "" || boardName == "" || variant == "" || coreName == "" {
		return "", fmt.Errorf("board %q is missing build.mcu, build.board, build.variant or build.core", c.boardID)
	}
	arch := c.prop("build.arch")
	memoryType := c.prop("build.memory_type")
	sdkProp := c.prop("compiler.sdk.path")
	var sdkPath string
	if sdkProp != "" {
		sdkPath = c.rel(sdkProp)
	}

	// The defines and the include directories. An ESP-style core carries them in
	// compiler.cpreprocessor.flags; a recipe-driven core (STM32duino) carries them in
	// its compile recipe's flags section ({build.info.flags},
	// {compiler.stm.extra_include}, {compiler.arm.cmsis.c.flags}) — both get the
	// standard Arduino defines arduino-cli adds around the recipes.
	recipeDriven := !c.props.ContainsKey("compiler.cpreprocessor.flags")
	variantIncludes := []string{"cores/" + coreName, "variants/" + variant}
	var defines, includes, toolLabels []string
	// The headers of the trees the recipe-driven include directories point into — the
	// bundled libraries (SrcWrapper, USBDevice, VirtIO) and the system tree (HAL
	// drivers, CMSIS device files, USB middleware) — declared so Bazel's compiles see
	// them: a compile reads declared headers only. An ESP-style core needs none of
	// this: its include directories live under cores/, variants/ and the SDK tree its
	// hdrs glob already covers.
	var treeHdrs []string
	// The system tree's .c files: the SrcWrapper shims include them textually
	// (system_stm32yyxx.c includes system_stm32f4xx.c, the HAL shims include the HAL
	// driver sources). They are hdrs, not srcs — declared inputs of the shims' compiles
	// without being compiled twice — and a glob of their own, since the main hdrs glob
	// excludes *.c.
	var cTreeHdrs []string
	if !recipeDriven {
		cpDefines, cpIncludes, _, err := c.preprocessorFlags(c.prop("compiler.cpreprocessor.flags"))
		if err != nil {
			return "", err
		}
		defines = append(defines, cpDefines...)
		defines = append(defines, c.standardDefines(boardName, variant, arch)...)
		includes = append(includes, variantIncludes...)
		includes = append(includes, cpIncludes...)
	} else {
		recipeDefines, recipeIncludes, recipeTools, err := c.compileRecipeFlags()
		if err != nil {
			return "", err
		}
		defines = append(defines, c.standardDefines(boardName, variant, arch)...)
		defines = dedup(append(defines, recipeDefines...))
		includes = dedup(append(includes, append(variantIncludes, recipeIncludes...)...))
		toolLabels = recipeTools
		// The headers of the trees the include directories above point into — the
		// bundled libraries (SrcWrapper, USBDevice, VirtIO) and the system tree (HAL
		// drivers, CMSIS device files, USB middleware) — declared so Bazel's compiles
		// see them: a compile reads declared headers only. An ESP-style core needs no
		// of this: its include directories live under cores/, variants/ and the SDK
		// tree its hdrs glob already covers.
		if c.coreDir.Join("libraries").Exist() {
			treeHdrs = append(treeHdrs, "libraries/**/*.h")
		}
		if c.coreDir.Join("system").Exist() {
			// The system tree's .c files too: the SrcWrapper shims include them
			// textually (system_stm32yyxx.c includes system_stm32f4xx.c, the HAL
			// shims include the HAL driver sources) — as hdrs, so they are declared
			// inputs of the shims' compiles without being compiled twice.
			treeHdrs = append(treeHdrs, "system/**/*.h")
			// The .c/.s/.S files too: the startup .S includes the CMSIS startup .s
			// (startup_stm32yyxx.S includes startup_stm32f411xe.s) and the SrcWrapper
			// shims include the driver sources textually — as hdrs, declared inputs of
			// the compiles without being compiled twice.
			cTreeHdrs = append(cTreeHdrs, "system/**/*.c", "system/**/*.s", "system/**/*.S")
		}
	}
	for _, token := range splitFlags(c.prop("build.extra_flags"), recipeDriven) {
		if define, ok := strings.CutPrefix(token, "-D"); ok && define != "" {
			if recipeDriven {
				// The recipe-driven macro values keep their quotes and are re-escaped
				// for Bazel; the ESP family's defines go through as its goldens pin
				// them.
				define = escapeDefineQuotes(define)
			}
			defines = append(defines, define)
		}
	}

	// The compile recipe's own defines, not already listed: the ESP8266 core
	// compiles with -D{build.sdk}=1 and the lwip menu's flags, which name
	// neither the preprocessor flags nor the board's own properties. A
	// recipe-driven core's compile recipe defines are compileRecipeFlags's
	// already — and its macro values keep their quotes (the recipe-driven
	// tokenizing), which this ESP-family tokenizer would drop.
	if !recipeDriven {
		recipeDefines, err := c.recipeDefines("recipe.c.o.pattern")
		if err != nil {
			return "", err
		}
		seen := map[string]bool{}
		for _, define := range defines {
			seen[define] = true
		}
		for _, define := range recipeDefines {
			if !seen[define] {
				seen[define] = true
				defines = append(defines, define)
			}
		}
	}

	// An include directory the core does not ship (the Arduino builder's
	// {build.path}/core, the generated core sources) is no directory Bazel
	// can name: the core's own headers reach the compile as hdrs.
	var usableIncludes []string
	for _, dir := range includes {
		if c.resolve(dir).Exist() {
			usableIncludes = append(usableIncludes, dir)
		}
	}
	includes = usableIncludes

	linkopts, ldScripts, libs, libTokens, postLinkopts, scriptTargets, err := c.link()
	if err != nil {
		return "", err
	}

	// A -T option naming a prelink output names the generated target, not a
	// file of the core: the link carries it as a Bazel location expression.
	prelinkOutputs := map[string]bool{}
	for _, step := range steps {
		prelinkOutputs[step.output] = true
	}
	for i := 0; i+1 < len(linkopts); i++ {
		if linkopts[i] == "-T" && prelinkOutputs[linkopts[i+1]] {
			linkopts[i+1] = "$(execpath :" + linkopts[i+1] + ")"
		}
	}

	// The link inputs the prelink adds: the generated scripts and every core
	// file an INCLUDE reference names.
	var prelinkFiles []string
	addPrelinkFile := func(path string) {
		for _, existing := range prelinkFiles {
			if existing == path {
				return
			}
		}
		prelinkFiles = append(prelinkFiles, path)
	}
	for _, step := range steps {
		addPrelinkFile(step.output)
		for _, target := range step.rewrites {
			if !strings.HasPrefix(target, ":") {
				addPrelinkFile(target)
			}
		}
	}
	sort.Strings(prelinkFiles)
	ldScripts = append(ldScripts, prelinkFiles...)

	// A linker script may pull its siblings in with INCLUDE ("nrf52_common.ld"): they
	// must be link inputs next to it, so they join the :ld_scripts filegroup. Resolved
	// next to the including script — where the linker searches them.
	ldScripts = c.includeScripts(ldScripts)

	// The INCLUDE'd scripts: a script the -T options do not name but another script
	// pulls in with INCLUDE. The linker searches INCLUDE files in the current
	// directory and the -L directories only — never the including script's — so the
	// generated BUILD file copies every script into one flat directory (file_dir's
	// tree artifact, the only thing $(execpath) can name a directory through): the
	// link command -Ls it and takes the -T script out of it.
	referenced := map[string]bool{}
	for _, linkopt := range linkopts {
		name := scriptRef(linkopt)
		if name == "" {
			continue
		}
		for _, target := range scriptTargets {
			if target.name == name {
				referenced[target.rel] = true // the recipe-driven per-script target
			}
		}
		referenced[name] = true // the raw path the reference names directly
	}
	// The prelink's outputs and the core files its rewrites resolve are carried by
	// the prelink action itself: they never join the :ld_dir tree.
	for _, step := range steps {
		referenced[step.output] = true
	}
	for _, file := range prelinkFiles {
		referenced[file] = true
	}
	var includedScripts []string
	for _, script := range ldScripts {
		if !referenced[script] {
			includedScripts = append(includedScripts, script)
		}
	}
	useLdDir := len(includedScripts) > 0

	b := &strings.Builder{}
	fmt.Fprintf(b, "# Generated by @bazel_arduino_framework//arduino:board_gen. Do not edit: re-run the tool to update.\n")
	b.WriteString("#\n")
	b.WriteString("#   bazel run @bazel_arduino_framework//arduino:board_gen -- --core <core dir> --out <this file> \\\n")
	fmt.Fprintf(b, "#   --board %s\n", c.boardID)
	if arch := c.props.Get("build.arch"); arch != "" && arch != strings.ToUpper(c.prop("build.mcu")) {
		fmt.Fprintf(b, "#   --arch %s\n", arch)
	}
	tools := make([]string, 0, len(c.tools))
	for tool := range c.tools {
		tools = append(tools, tool)
	}
	sort.Strings(tools)
	for _, tool := range tools {
		fmt.Fprintf(b, "#   --tool %s=%s\n", tool, c.tools[tool])
	}
	submodules := make([]string, 0, len(c.submodules))
	for submodule := range c.submodules {
		submodules = append(submodules, submodule)
	}
	sort.Strings(submodules)
	for _, submodule := range submodules {
		fmt.Fprintf(b, "#   --submodule %s=%s\n", submodule, c.submodules[submodule])
	}
	for _, menu := range c.menus {
		fmt.Fprintf(b, "#   --menu %s=%s\n", menu.Menu, menu.Option)
	}
	if c.ccTarget != "" {
		fmt.Fprintf(b, "#   --cc-target %s\n", c.ccTarget)
	}
	b.WriteString("#\n")
	fmt.Fprintf(b, "# Core: %s %s\n", c.core.Get("name"), c.core.Get("version"))
	if partitions, ok := c.get("build.partitions"); ok && partitions != "" {
		fmt.Fprintf(b, "# Board property build.partitions: %s\n", partitions)
	}
	b.WriteString("\n")

	b.WriteString("load(\"@rules_cc//cc:cc_import.bzl\", \"cc_import\")\n")
	b.WriteString("load(\"@rules_cc//cc:cc_library.bzl\", \"cc_library\")\n")
	if len(steps) > 0 {
		b.WriteString("load(\"@bazel_arduino_framework//arduino:prelink.bzl\", \"prelink_ld\")\n")
	}
	if useLdDir {
		b.WriteString("load(\"@bazel_arduino_framework//arduino:file_dir.bzl\", \"file_dir\")\n")
	}
	b.WriteString("\npackage(default_visibility = [\"//visibility:public\"])\n\n")

	// The whole extracted core: what a tool that reads the core's own build description
	// needs in its runfiles (board_gen's up-to-date test re-runs the generator over it).
	b.WriteString("filegroup(\n    name = \"core_dir\",\n    srcs = glob([\"**\"]),\n)\n\n")

	for _, lib := range libs {
		fmt.Fprintf(b, "cc_import(\n    name = \"sdk_%s\",\n    static_library = \"%s\",\n)\n\n", lib.name, strLit(lib.archive))
	}

	sortedScripts := append([]string{}, ldScripts...)
	sort.Strings(sortedScripts)
	scriptData := sortedScripts
	if useLdDir {
		b.WriteString("filegroup(\n    name = \"ld_scripts\",\n    srcs = [\n        \":ld_dir\",\n    ],\n)\n\n")
		b.WriteString("file_dir(\n    name = \"ld_dir\",\n    srcs = [\n")
		for _, script := range sortedScripts {
			fmt.Fprintf(b, "        \"%s\",\n", strLit(script))
		}
		b.WriteString("    ],\n)\n\n")
		scriptData = []string{":ld_dir"}
	} else {
		b.WriteString("filegroup(\n    name = \"ld_scripts\",\n    srcs = [\n")
		for _, script := range sortedScripts {
			fmt.Fprintf(b, "        \"%s\",\n", strLit(script))
		}
		b.WriteString("    ],\n)\n\n")
	}

	// The linker scripts as their own targets, when the linkopts reference them by
	// label (a recipe-driven core does — a script path with parentheses, e.g. one of
	// STM32duino's variant directories, would end a $(execpath <path>) expression
	// early). Sorted by path, matching the :ld_scripts filegroup.
	if !useLdDir && len(scriptTargets) > 0 {
		sortedTargets := append([]ldScriptTarget{}, scriptTargets...)
		sort.Slice(sortedTargets, func(i, j int) bool { return sortedTargets[i].rel < sortedTargets[j].rel })
		scriptData = make([]string, 0, len(sortedTargets))
		for _, target := range sortedTargets {
			fmt.Fprintf(b, "filegroup(\n    name = \"%s\",\n    srcs = [\"%s\"],\n)\n\n", target.name, strLit(target.rel))
			scriptData = append(scriptData, ":"+target.name)
		}
	}

	// The prebuilt SDK libraries as one filegroup: the link group of the combine recipe
	// (recipe.c.combine.pattern wraps {compiler.c.elf.libs} in -Wl,--start-group /
	// -Wl,--end-group — the ESP-IDF libraries are circular and no single-pass archive
	// order resolves a cycle) carries them with $(locations :sdk_libs) after the -u
	// anchors, where the linker can close the cycle.
	// The legacy-layout bundled libraries, when the core has mapped submodules (a
	// submodule library depends on them and :core's own link pulls their members):
	// emitted as cc_libraries further down, after :core.
	var legacyLibraries []string
	if len(c.submodules) > 0 {
		legacyLibraries = c.legacyLibraries()
	}

	sdkArchivePaths := make([]string, 0, len(libs))
	seenArchives := map[string]bool{}
	for _, lib := range libs {
		if !seenArchives[lib.archive] {
			seenArchives[lib.archive] = true
			sdkArchivePaths = append(sdkArchivePaths, lib.archive)
		}
	}
	sort.Strings(sdkArchivePaths)
	if len(sdkArchivePaths) > 0 {
		b.WriteString("filegroup(\n    name = \"sdk_libs\",\n    srcs = [\n")
		for _, archive := range sdkArchivePaths {
			fmt.Fprintf(b, "        \"%s\",\n", strLit(archive))
		}
		b.WriteString("    ],\n)\n\n")
	}

	// The core's prelink hooks: the linker scripts the real build preprocesses
	// with the toolchain's compiler (`gcc -CC -E -P`), generated as targets so
	// the link carries them like the core's own scripts.
	if len(steps) > 0 {
		if err := c.renderPrelink(b, steps); err != nil {
			return "", err
		}
	}

	// The SDK headers: the compiler's SDK tree, and the per-memory-type SDK tree of a
	// 2.x/3.x core. A core without a compiler.sdk.path (STM32duino) ships no SDK tree.
	var sdkHdrs []string
	if sdkPath != "" {
		sdkHdrs = append(sdkHdrs, sdkPath+"/include/**/*.h")
		if memoryType != "" {
			sdkHdrs = append(sdkHdrs, sdkPath+"/"+memoryType+"/include/**/*.h")
		}
	}
	// The mapped submodule libraries compile against the core's headers (and the
	// core's sources call into them): the headers-only view of the core is what
	// their cc_libraries depend on — :core itself depends on them, so depending
	// :core back would be a cycle.
	if len(c.submodules) > 0 {
		submoduleLabels := map[string]bool{}
		for _, label := range c.submodules {
			submoduleLabels[label] = true
		}
		// The bundled libraries' headers too: a submodule library's sources
		// include them by bare name (TinyUSB's host layer includes <SPI.h>), the
		// way the Arduino builder resolves a library's dependencies' include
		// roots for its compile. A legacy-layout library's include root is its
		// own directory.
		coreHeadersIncludes := includes
		if c.coreDir.Join("libraries").Exist() {
			coreHeadersIncludes = append(append([]string{}, includes...), "libraries")
			for _, library := range c.legacyLibraries() {
				coreHeadersIncludes = append(coreHeadersIncludes, "libraries/"+library)
			}
		}
		b.WriteString("cc_library(\n    name = \"core_headers\",\n")
		writeHdrs(b, coreName, variant, sdkHdrs, treeHdrs, cTreeHdrs)
		writeDefinesIncludes(b, defines, coreHeadersIncludes)
		writeTargetCompat(b, c.ccTarget)
		b.WriteString("    deps = [\n")
		for _, label := range toolLabels {
			if submoduleLabels[label] {
				continue
			}
			fmt.Fprintf(b, "        \"%s\",\n", strLit(label))
		}
		b.WriteString("    ],\n)\n\n")
	}
	// The core's headers: every .h the core ships, wherever it sits — the
	// ESP8266 core includes headers that leave the core and variant trees
	// (bootloaders/eboot/spi_vendors.h) and keeps the lwip and libc headers
	// in trees of their own — and the sources its sources include
	// (umm_malloc.cpp includes umm_integrity.c and friends). An included
	// file must be declared, or it never reaches the compile action: the
	// compile of one source does not receive the target's other sources.
	//
	// An ESP-style core takes the broad glob: every header of the core tree
	// plus its own .c sources as hdrs. A recipe-driven core (STM32duino)
	// declares the headers per tree instead — the core, the SDK, the bundled
	// libraries and the system tree — with the sources excluded and the
	// system tree's .c/.s/.S files, which the SrcWrapper shims include
	// textually, as hdrs of a glob of their own.
	if recipeDriven {
		fmt.Fprintf(b, `cc_library(
    name = "core",
    srcs = glob([
        "cores/%[1]s/**/*.S",
        "cores/%[1]s/**/*.c",
        "cores/%[1]s/**/*.cpp",
        "variants/%[2]s/**/*.c",
        "variants/%[2]s/**/*.cpp",
    ], allow_empty = True),
`, coreName, variant)
		writeHdrs(b, coreName, variant, sdkHdrs, treeHdrs, cTreeHdrs)
		fmt.Fprintf(b, "    data = [\n")
	} else {
		fmt.Fprintf(b, `cc_library(
    name = "core",
    srcs = glob([
        "cores/%[1]s/**/*.S",
        "cores/%[1]s/**/*.c",
        "cores/%[1]s/**/*.cpp",
        "variants/%[2]s/**/*.c",
        "variants/%[2]s/**/*.cpp",
    ], allow_empty = True),
    hdrs = glob(
        [
            "**/*.h",
            "cores/%[1]s/**/*.c",
        ],
        allow_empty = True,
    ),
    data = [
`, coreName, variant)
	}
	// The declared prerequisites the linkopts' $(locations) and $(execpath)
	// expressions need: the SDK archives through the filegroup, the linker
	// scripts — as the raw file paths the -T options name, or as the per-script
	// targets the label form references.
	if len(sdkArchivePaths) > 0 {
		b.WriteString("        \":sdk_libs\",\n")
	}
	for _, script := range scriptData {
		fmt.Fprintf(b, "        \"%s\",\n", strLit(script))
	}
	b.WriteString("    ],\n")
	writeDefinesIncludes(b, defines, includes)
	b.WriteString("    linkopts = [\n")
	ldDirEmitted := false
	for _, linkopt := range linkopts {
		// With INCLUDE'd scripts, the -T scripts live in the flat :ld_dir tree
		// artifact and the link -Ls it (the linker searches INCLUDE files in the
		// -L directories).
		if useLdDir && strings.HasPrefix(linkopt, "-T$(execpath :") {
			target := strings.TrimSuffix(strings.TrimPrefix(linkopt, "-T$(execpath :"), ")")
			basename := ""
			for _, script := range scriptTargets {
				if script.name == target {
					basename = filepath.Base(script.rel)
				}
			}
			if basename == "" {
				fmt.Fprintf(b, "        \"%s\",\n", strLit(linkopt))
				continue
			}
			if !ldDirEmitted {
				b.WriteString("        \"-L$(execpath :ld_dir)\",\n")
				ldDirEmitted = true
			}
			fmt.Fprintf(b, "        \"-T$(execpath :ld_dir)/%s\",\n", strLit(basename))
			continue
		}
		fmt.Fprintf(b, "        \"%s\",\n", strLit(linkopt))
	}
	// The recipe's link group around the SDK libraries: the archives join it through
	// $(locations :sdk_libs) at the position of the first resolved -l, the flags the
	// core does not ship (-lgcc, -lstdc++) keep their recipe positions. A library a
	// mapped tool provides emits no flag of its own: its label's cc_library joins the
	// link through :core's deps.
	b.WriteString("        \"-Wl,--start-group\",\n")
	groupBlobEmitted := false
	toolLibLabels := []string{}
	toolLibSeen := map[string]bool{}
	for _, token := range libTokens {
		if token.lib != nil {
			if !groupBlobEmitted && len(sdkArchivePaths) > 0 {
				b.WriteString("        \"$(locations :sdk_libs)\",\n")
				groupBlobEmitted = true
			}
			continue
		}
		if token.tool != "" {
			if !toolLibSeen[token.tool] {
				toolLibSeen[token.tool] = true
				toolLibLabels = append(toolLibLabels, token.tool)
			}
			continue
		}
		fmt.Fprintf(b, "        \"%s\",\n", strLit(token.raw))
	}
	b.WriteString("        \"-Wl,--end-group\",\n")
	// The linkopts after the recipe's link group — what a recipe-driven core closes
	// the group before (-lm, -lgcc, -lstdc++ in STM32duino's recipe).
	for _, linkopt := range postLinkopts {
		fmt.Fprintf(b, "        \"%s\",\n", strLit(linkopt))
	}
	b.WriteString("    ],\n    alwayslink = True,\n")
	writeTargetCompat(b, c.ccTarget)
	b.WriteString("    deps = [\n")
	for _, lib := range libs {
		fmt.Fprintf(b, "        \":sdk_%s\",\n", lib.name)
	}
	// The mapped tool packages: their cc_libraries carry the include directories the
	// core's compilation needs from outside its repository, and the archives of the
	// libraries resolved under their paths. The legacy bundled libraries join for
	// the submodule stack's references.
	seenDeps := map[string]bool{}
	for _, label := range append(append([]string{}, toolLabels...), toolLibLabels...) {
		if seenDeps[label] {
			continue
		}
		seenDeps[label] = true
		fmt.Fprintf(b, "        \"%s\",\n", strLit(label))
	}
	for _, library := range legacyLibraries {
		fmt.Fprintf(b, "        \":%s\",\n", library)
	}
	b.WriteString("    ],\n)\n")

	// One cc_library per bundled library with the 1.5 src/ layout.
	libraries, err := c.bundledLibraries()
	if err != nil {
		return "", err
	}
	// A recipe-driven core's bundled libraries are alwayslink: Bazel orders a
	// dependent's archive before its dependencies' (SrcWrapper before :core), so a
	// plain SrcWrapper archive is scanned before the alwayslink :core pulls in the core
	// sources that call into it — and nothing after :core would pull its members. With
	// alwayslink the wrapper's members join the link at their own position and
	// --gc-sections drops the unused ones.
	for _, library := range libraries {
		alwayslink := ""
		if recipeDriven {
			alwayslink = "    alwayslink = True,\n"
		}
		fmt.Fprintf(b, "\ncc_library(\n    name = \"%s\",\n    srcs = glob([\n        \"libraries/%s/src/**/*.c\",\n        \"libraries/%s/src/**/*.cpp\",\n    ], allow_empty = True),\n    hdrs = glob([\n        \"libraries/%s/src/**/*.h\",\n    ], allow_empty = True),\n    includes = [\n        \"libraries/%s/src\",\n    ],\n%s    deps = [\":core\"],\n)\n", library, library, library, library, library, alwayslink)
	}

	// The legacy-layout bundled libraries (headers at the library root, no src/):
	// emitted when the core has mapped submodules — a submodule library depends on
	// them (TinyUSB's host layer calls into SPI), the way the Arduino builder links
	// a library's dependencies. Legacy layout: sources and headers at the library
	// root plus utility/, include directories . and utility — the layout
	// arduino_library detects. Their deps is :core_headers, not :core: the submodule
	// library sits under :core (which calls into it), so a dep back on :core would
	// close a cycle (:core → submodule → SPI → :core); the submodule labels carry
	// the headers the legacy library's compile reaches through the core's
	// Arduino.h.
	if len(legacyLibraries) > 0 {
		submoduleLabelsSorted := make([]string, 0, len(c.submodules))
		for _, label := range c.submodules {
			submoduleLabelsSorted = append(submoduleLabelsSorted, label)
		}
		sort.Strings(submoduleLabelsSorted)
		for _, library := range legacyLibraries {
			alwayslink := ""
			if recipeDriven {
				alwayslink = "    alwayslink = True,\n"
			}
			fmt.Fprintf(b, "\ncc_library(\n    name = \"%s\",\n    srcs = glob([\n        \"libraries/%s/*.c\",\n        \"libraries/%s/*.cpp\",\n        \"libraries/%s/utility/**/*.c\",\n        \"libraries/%s/utility/**/*.cpp\",\n    ], allow_empty = True),\n    hdrs = glob([\n        \"libraries/%s/*.h\",\n        \"libraries/%s/utility/*.h\",\n    ], allow_empty = True),\n    includes = [\n        \"libraries/%s\",\n        \"libraries/%s/utility\",\n    ],\n%s    deps = [\n        \":core_headers\",\n", library, library, library, library, library, library, library, library, library, alwayslink)
			for _, label := range submoduleLabelsSorted {
				fmt.Fprintf(b, "        \"%s\",\n", strLit(label))
			}
			b.WriteString("    ],\n)\n")
		}
	}

	// The core's own build description, exported for the tools and tests that read it
	// (board_gen's up-to-date test re-runs the generator over the core archive's
	// boards.txt and platform.txt), plus the firmware inputs the consumers pass to
	// arduino_project.
	fmt.Fprintf(b, "\nexports_files([\n    \"boards.txt\",\n    \"platform.txt\",\n")
	for _, input := range c.firmwareInputs() {
		fmt.Fprintf(b, "    \"%s\",\n", strLit(input))
	}
	fmt.Fprintf(b, "])\n")

	return b.String(), nil
}

// writeTargetCompat renders the target_compatible_with attribute that binds a
// generated core to its cc.target: the hub's constraint value for that target
// (@cc_toolchains//:target_<name>, cc/private/hub_repo.bzl). Every library
// that depends on the core is then incompatible with a platform built for
// another target — skipped there instead of failing under the wrong
// toolchain. Nothing renders when the core was generated without --cc-target.
func writeTargetCompat(b *strings.Builder, ccTarget string) {
	if ccTarget == "" {
		return
	}
	fmt.Fprintf(b, "    target_compatible_with = [\n        \"@cc_toolchains//:target_%s\",\n    ],\n", ccTarget)
}

// writeHdrs renders the hdrs attribute body of the core's cc_libraries (the generated
// :core and, for a core with mapped submodules, :core_headers): the header globs of the
// core, the SDK tree and the recipe-driven trees, with the .c/.s/.S textual includes of
// a system tree appended as globs of their own.
func writeHdrs(b *strings.Builder, coreName, variant string, sdkHdrs, treeHdrs, cTreeHdrs []string) {
	fmt.Fprintf(b, `    hdrs = glob(
        [
            "cores/%[1]s/**/*.h",
`, coreName)
	for _, glob := range sdkHdrs {
		fmt.Fprintf(b, "            \"%s\",\n", glob)
	}
	for _, glob := range treeHdrs {
		fmt.Fprintf(b, "            \"%s\",\n", glob)
	}
	fmt.Fprintf(b, `            "variants/%[1]s/**",
        ],
        exclude = [
            "**/*.S",
            "**/*.c",
            "**/*.cpp",
        ],
        allow_empty = True,
    )`, variant)
	if len(cTreeHdrs) == 0 {
		fmt.Fprintf(b, ",\n")
	}
	for _, glob := range cTreeHdrs {
		fmt.Fprintf(b, " + glob([\n        \"%s\",\n    ], allow_empty = True)", glob)
	}
	if len(cTreeHdrs) > 0 {
		fmt.Fprintf(b, ",\n")
	}
}

// writeDefinesIncludes renders the defines and includes attributes' bodies shared by
// the core's cc_libraries.
func writeDefinesIncludes(b *strings.Builder, defines, includes []string) {
	b.WriteString("    defines = [\n")
	for _, define := range defines {
		fmt.Fprintf(b, "        \"%s\",\n", strLit(define))
	}
	b.WriteString("    ],\n    includes = [\n")
	for _, include := range includes {
		fmt.Fprintf(b, "        \"%s\",\n", strLit(include))
	}
	b.WriteString("    ],\n")
}

// legacyLibraries lists the names of the bundled libraries that follow the legacy flat
// layout (headers at the library root, no src/ directory), sorted by name.
func (c *core) legacyLibraries() []string {
	dir := c.coreDir.Join("libraries")
	if !dir.Exist() {
		return nil
	}
	entries, err := dir.ReadDir()
	if err != nil {
		return nil
	}
	var names []string
	for _, entry := range entries {
		if !entry.IsDir() || entry.Join("src").IsDir() {
			continue
		}
		headers, err := entry.ReadDir()
		if err != nil {
			continue
		}
		for _, header := range headers {
			if strings.HasSuffix(header.Base(), ".h") {
				names = append(names, entry.Base())
				break
			}
		}
	}
	sort.Strings(names)
	return names
}

// scriptRef returns the script a link option names through $(execpath …): the -T
// options of an ESP-style core name the raw path, the recipe-driven
// -Wl,--default-script/-Wl,--script name the per-script target. "" when the option
// names no script.
func scriptRef(linkopt string) string {
	for _, prefix := range []string{"-T$(execpath ", "-Wl,--default-script=$(execpath :", "-Wl,--script=$(execpath :"} {
		if name, ok := strings.CutPrefix(linkopt, prefix); ok {
			return strings.TrimSuffix(name, ")")
		}
	}
	return ""
}

// includeScripts returns the linker scripts with their INCLUDE files: a script may pull
// its siblings in with `INCLUDE "nrf52_common.ld"` — the linker searches them next to
// the including script, so they must be link inputs too. Each INCLUDE is resolved
// relative to the including script's directory; a script already in the list is not
// added twice.
func (c *core) includeScripts(scripts []string) []string {
	seen := map[string]bool{}
	var out []string
	var visit func(script string)
	visit = func(script string) {
		if seen[script] {
			return
		}
		seen[script] = true
		out = append(out, script)
		content, err := c.resolve(script).ReadFile()
		if err != nil {
			return
		}
		for _, line := range strings.Split(string(content), "\n") {
			line = strings.TrimSpace(strings.SplitN(line, "/*", 2)[0])
			fields := strings.Fields(line)
			if len(fields) < 2 || fields[0] != "INCLUDE" {
				continue
			}
			name := strings.Trim(fields[1], `"`)
			candidate := filepath.ToSlash(filepath.Join(filepath.Dir(script), name))
			if c.resolve(candidate).Exist() {
				visit(c.rel(candidate))
			}
		}
	}
	for _, script := range scripts {
		visit(script)
	}
	return out
}

// firmwareInputs lists the prebuilt files the flashable image assembles, relative to the
// core, sorted: the partition tables and the OTA data (boot_app0) of tools/partitions, and
// the prebuilt bootloaders of the SDK's bin directory (a 1.x core ships them as .bin, a 2.x
// core as .elf). Consumers pass them to arduino_project; in a generated core they are
// reachable only when the BUILD file exports them.
func (c *core) firmwareInputs() []string {
	var inputs []string
	add := func(dir, name string) {
		inputs = append(inputs, filepath.ToSlash(filepath.Join(dir, name)))
	}
	for _, entry := range c.entries("tools/partitions") {
		switch {
		case strings.HasSuffix(entry, ".csv"), entry == "boot_app0.bin":
			add("tools/partitions", entry)
		}
	}
	binDir := filepath.Join(c.rel(c.prop("compiler.sdk.path")), "bin")
	for _, entry := range c.entries(binDir) {
		if strings.HasPrefix(entry, "bootloader_") &&
			(strings.HasSuffix(entry, ".bin") || strings.HasSuffix(entry, ".elf")) {
			add(binDir, entry)
		}
	}
	// The ESP8266 core's bootloader (eboot), the file its
	// runtime.tools.eboot property names.
	if eboot := c.prop("runtime.tools.eboot"); eboot != "" {
		if rel := c.rel(eboot); c.resolve(rel).Exist() {
			add("", rel)
		}
	}
	sort.Strings(inputs)
	return inputs
}

// entries lists a directory of the core, or nothing when it does not exist.
func (c *core) entries(dir string) []string {
	entries, err := c.resolve(dir).ReadDir()
	if err != nil {
		return nil
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Base())
	}
	return names
}

// renderTargetSnippet renders the cc.target(copts/cxxopts) block for the consumer's
// MODULE.bazel, from compiler.c.flags and compiler.cpp.flags.
func (c *core) renderTargetSnippet() (string, error) {
	common, cxxOnly, cOnly, err := c.compileFlags()
	if err != nil {
		return "", err
	}
	b := &strings.Builder{}
	fmt.Fprintf(b, "# cc.target flags for board %s, generated by @bazel_arduino_framework//arduino:board_gen.\n", c.boardID)
	b.WriteString("# Paste into the board's cc.target(...) in MODULE.bazel. Optimisation and debug flags (-O*, -g*)\n")
	b.WriteString("# are left to Bazel's compilation mode.\n")
	if len(cOnly) > 0 {
		fmt.Fprintf(b, "# C-only flags (cc.target has no C-only attribute): %s\n", strings.Join(cOnly, " "))
	}
	b.WriteString("    copts = [\n")
	for _, flag := range common {
		fmt.Fprintf(b, "        \"%s\",\n", strLit(flag))
	}
	b.WriteString("    ],\n    cxxopts = [\n")
	for _, flag := range cxxOnly {
		fmt.Fprintf(b, "        \"%s\",\n", strLit(flag))
	}
	b.WriteString("    ],\n")
	return b.String(), nil
}

// bundledLibraries lists the names of the bundled libraries that follow the 1.5 src/
// layout, sorted by name.
func (c *core) bundledLibraries() ([]string, error) {
	dir := c.coreDir.Join("libraries")
	if !dir.Exist() {
		return nil, nil
	}
	entries, err := dir.ReadDir()
	if err != nil {
		return nil, fmt.Errorf("listing %s: %w", dir, err)
	}
	var names []string
	for _, entry := range entries {
		if !entry.IsDir() || !entry.Join("src").IsDir() {
			continue
		}
		names = append(names, entry.Base())
	}
	sort.Strings(names)
	return names, nil
}

// strLit renders a value as a Starlark string literal: the recipes quote macro values
// with backslash-escaped quotes and those must survive into the BUILD file.
func strLit(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, `\`, `\\`), `"`, `\"`)
}

// prelinkHost is one exec host the generated BUILD's prelink-tool select knows: the
// host's config setting and the constraint values that match it (the same values the
// hub's toolchains carry as exec_compatible_with).
var prelinkHosts = []struct {
	setting string
	host    string
	os      string
	cpu     string
}{
	{"linux_x86_64", "linux-x86_64", "linux", "x86_64"},
	{"linux_aarch64", "linux-aarch64", "linux", "aarch64"},
	{"macos_x86_64", "macos-x86_64", "macos", "x86_64"},
	{"macos_aarch64", "macos-aarch64", "macos", "aarch64"},
}

// renderPrelink emits the prelink section of the generated BUILD file: the exec-host
// select of the preprocessor tool, and one prelink_ld target per step.
//
// The tool labels follow the @cc_toolchains hub's naming for a prefixed family
// (cc/private/hub_repo.bzl): `tool_<target>_<hostsuffix>_<role>`, the host suffix the
// underscored host name — hence the double underscore.
func (c *core) renderPrelink(b *strings.Builder, steps []prelinkStep) error {
	b.WriteString("# The core's prelink hooks (recipe.hooks.linking.prelink.*): the linker scripts the\n")
	b.WriteString("# real build preprocesses with the toolchain's compiler (`gcc -CC -E -P`, the hooks'\n")
	b.WriteString("# flags). The prelink tool is the cc tool of the consumer's cc.target")
	fmt.Fprintf(b, " (%s),\n", c.ccTarget)
	b.WriteString("# selected per exec host. A Bazel link action has neither the build directory nor the\n")
	b.WriteString("# combine recipe's -L search paths to resolve the scripts' INCLUDE references\n")
	b.WriteString("# through, so the prelink action rewrites every reference it can resolve to the\n")
	b.WriteString("# file's actual path.\n\n")

	for _, host := range prelinkHosts {
		fmt.Fprintf(b, "config_setting(\n    name = \"exec_%s\",\n    constraint_values = [\n        \"@platforms//os:%s\",\n        \"@platforms//cpu:%s\",\n    ],\n)\n\n", host.setting, host.os, host.cpu)
	}

	b.WriteString("alias(\n    name = \"prelink_tool\",\n    actual = select({\n")
	for _, host := range prelinkHosts {
		fmt.Fprintf(b, "        \":exec_%s\": \"@cc_toolchains//:tool_%s__%s_cc\",\n", host.setting, strLit(c.ccTarget), host.setting)
	}
	b.WriteString("    }, no_match_error = \"no prelink tool for this exec host: the cc.target's compiler archive has no variant for it\"),\n)\n\n")

	for _, step := range steps {
		fmt.Fprintf(b, "prelink_ld(\n    name = \"%s\",\n    src = \"%s\",\n    preprocessor = \":prelink_tool\",\n    flags = [\n",
			strLit(step.output), strLit(step.src))
		for _, flag := range step.flags {
			fmt.Fprintf(b, "        \"%s\",\n", strLit(flag))
		}
		if len(step.includes) > 0 {
			b.WriteString("    ],\n    includes = [\n")
			for _, include := range step.includes {
				fmt.Fprintf(b, "        \"%s\",\n", strLit(include))
			}
		}
		b.WriteString("    ],\n    rewrites = {\n")
		names := make([]string, 0, len(step.rewrites))
		for name := range step.rewrites {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			fmt.Fprintf(b, "        \"%s\": \"%s\",\n", strLit(step.rewrites[name]), strLit(name))
		}
		b.WriteString("    },\n")
		if len(step.replacements) > 0 {
			b.WriteString("    replacements = {\n")
			for _, r := range step.replacements {
				fmt.Fprintf(b, "        \"%s\": \"%s\",\n", strLit(r.from), strLit(r.to))
			}
			b.WriteString("    },\n")
		}
		b.WriteString(")\n\n")
	}
	return nil
}
