// Package boardgen reads an Arduino core's boards.txt and platform.txt (with the arduino-cli
// parser, github.com/arduino/go-properties-orderedmap) and renders the core's BUILD file.
package boardgen

import (
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/arduino/go-paths-helper"
	"github.com/arduino/go-properties-orderedmap"
)

// arduinoIDEVersion is the value board_gen pins for the recipes' {runtime.ide.version}: the
// macro ARDUINO is defined with it, exactly as arduino-cli does with its own version.
const arduinoIDEVersion = "10607"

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
	// CcTarget is the name of the consumer's cc.target whose toolchain runs the
	// core's prelink hooks (the `-CC -E -P` preprocessing of the linker scripts).
	// Required when the core declares linking.prelink hooks, unused otherwise:
	// the generated BUILD selects the tool of that target per exec host from the
	// `@cc_toolchains` hub.
	CcTarget string
	// Arch is the platform's architecture (the ARDUINO_ARCH_<arch> define and
	// build.info.flags' -DARDUINO_ARCH_{build.arch}). Empty: derived from build.mcu,
	// upper-cased — the ESP cores' convention (their build.arch is the mcu). A platform
	// whose architecture is not its mcu (STM32duino: cortex-m4 boards, architecture
	// stm32) passes it, as arduino-cli does from the platform's architecture directory.
	Arch string
	// Tools maps a tool package name to the BUILD label that provides its headers.
	// platform.txt properties reference tool packages with {runtime.tools.<name>.path};
	// an include directory under such a path is outside the core's repository, so it is
	// not an include directory of the generated BUILD file — it is carried as a dep on
	// the label (a cc_library of the tool's repository that declares its include
	// directories). Includes that name an unmapped tool are an error.
	Tools map[string]string
	// Submodules maps a directory relative to the core (a git submodule of the core,
	// empty in the release archive) to the BUILD label of the repository pinned at
	// the submodule's commit. Include directories under the directory are carried as
	// a dep on the label — before the existence check, since the empty directory
	// exists in the core package. Because the mapped library compiles against the
	// core's headers (and the core's sources call into it), the generated BUILD file
	// also declares :core_headers, the core's headers-only view, for the label's
	// cc_library to depend on.
	Submodules map[string]string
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

// chosenMenu is one menu of a board with the option that was applied to it.
type chosenMenu struct {
	Menu   string
	Option string
}

// core is the parsed input of one generation: the property maps of platform.txt and
// boards.txt with the selected board's properties (menus applied) overlaying the
// platform's, so property references like {build.variant} or {compiler.sdk.path} expand
// the way arduino-cli expands them inside the recipes.
type core struct {
	coreDir    *paths.Path       // absolute
	props      *properties.Map   // expanded-property lookup: platform.txt + boards.txt + runtime
	boardID    string            // boards.txt id, e.g. "esp32"
	menus      []chosenMenu      // every menu of the board, boards.txt order, chosen or defaulted
	core       *properties.Map   // platform.txt alone: the core's own name and version
	boards     *properties.Map   // boards.txt alone, for file-order iteration
	ccTarget   string            // the consumer's cc.target whose toolchain runs the prelink hooks
	tools      map[string]string // tool package name -> the BUILD label providing its headers
	submodules map[string]string // core-relative submodule dir -> the BUILD label pinned at its commit
}

// Generate renders the BUILD file and the target snippet for opts.
func Generate(opts Options) (Result, error) {
	c, err := load(opts)
	if err != nil {
		return Result{}, err
	}
	steps, err := c.prelinkSteps()
	if err != nil {
		return Result{}, err
	}
	if len(steps) > 0 && c.ccTarget == "" {
		return Result{}, fmt.Errorf(
			"the prelink hooks of %s preprocess linker scripts with the toolchain's compiler; "+
				"give --cc-target <name>, the cc.target whose toolchain runs them", opts.Board)
	}
	buildFile, err := c.renderBuildFile(steps)
	if err != nil {
		return Result{}, err
	}
	target, err := c.renderTargetSnippet()
	if err != nil {
		return Result{}, err
	}
	return Result{BuildFile: buildFile, TargetSnippet: target}, nil
}

// ListBoards returns every board defined in coreDir/boards.txt, in file order.
func ListBoards(coreDir string) ([]Board, error) {
	dir := paths.New(coreDir)
	boards, err := properties.LoadFromPath(dir.Join("boards.txt"))
	if err != nil {
		return nil, err
	}
	var out []Board
	for _, key := range boards.Keys() {
		if !strings.HasSuffix(key, ".name") || strings.Contains(strings.TrimSuffix(key, ".name"), ".") {
			continue
		}
		id := strings.TrimSuffix(key, ".name")
		out = append(out, Board{
			ID:      id,
			Name:    boards.Get(key),
			Variant: boards.Get(id + ".build.variant"),
		})
	}
	return out, nil
}

// load parses the core's properties and resolves the board and its menus.
func load(opts Options) (*core, error) {
	if opts.CoreDir == "" {
		return nil, fmt.Errorf("no core directory given (--core)")
	}
	if opts.Board == "" {
		return nil, fmt.Errorf("no board id given (--board)")
	}
	dir, err := paths.New(opts.CoreDir).Abs()
	if err != nil {
		return nil, fmt.Errorf("resolving core directory %q: %w", opts.CoreDir, err)
	}
	platformProps, err := properties.LoadFromPath(dir.Join("platform.txt"))
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", dir.Join("platform.txt"), err)
	}
	boardsProps, err := properties.LoadFromPath(dir.Join("boards.txt"))
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", dir.Join("boards.txt"), err)
	}

	props := platformProps.Clone()
	props.Merge(boardsProps)
	props.Set("runtime.platform.path", dir.String())
	props.Set("runtime.ide.version", arduinoIDEVersion)

	if !boardsProps.ContainsKey(opts.Board + ".name") && !boardsProps.ContainsKey(opts.Board+".build.mcu") {
		return nil, fmt.Errorf("unknown board %q: not in %s/boards.txt", opts.Board, opts.CoreDir)
	}

	// The board's own properties, unprefixed, with the chosen menu options applied — the
	// same overlay arduino-cli builds before expanding the recipes.
	board := props.SubTree(opts.Board)
	menus, err := chooseMenus(boardsProps, opts.Board, opts.Menu, board)
	if err != nil {
		return nil, err
	}
	// The recipe-expansion view: the platform's and the board's properties share one
	// namespace, the board winning (as when a menu option overrides a compiler flag).
	props.Merge(board)

	// The paths arduino-cli provides around the platform: the core's and the variant's
	// own directories and the platform's system tree. Relative to the core directory —
	// the generated BUILD file lives in the core's repository, so nothing may name the
	// extraction path.
	if core := board.Get("build.core"); core != "" {
		props.Set("build.core.path", filepath.ToSlash(filepath.Join("cores", core)))
		props.Set("build.system.path", "system")
	}
	if variant := board.Get("build.variant"); variant != "" {
		props.Set("build.variant.path", filepath.ToSlash(filepath.Join("variants", variant)))
	}
	// The architecture: the platform's, or the mcu upper-cased (the ESP cores', where
	// arduino-cli's architecture directory name happens to be the mcu).
	arch := opts.Arch
	if arch == "" {
		arch = strings.ToUpper(board.Get("build.mcu"))
	}
	props.Set("build.arch", arch)

	return &core{
		coreDir:    dir,
		props:      props,
		boardID:    opts.Board,
		menus:      menus,
		core:       platformProps,
		boards:     boardsProps,
		ccTarget:   opts.CcTarget,
		tools:      opts.Tools,
		submodules: opts.Submodules,
	}, nil
}

// chooseMenus resolves every menu of the board in boards.txt order: an option from opts.Menu
// or, unset, the first option listed (Arduino's default). Unknown menus and options are
// errors naming them.
func chooseMenus(boards *properties.Map, boardID string, requested map[string]string, board *properties.Map) ([]chosenMenu, error) {
	var order []string             // menus in first-appearance order
	options := map[string][]string{} // menu id -> option ids in file order
	for _, key := range boards.Keys() {
		rest, ok := strings.CutPrefix(key, boardID+".menu.")
		if !ok {
			continue
		}
		menu, option, found := strings.Cut(rest, ".")
		if !found {
			continue
		}
		if _, seen := options[menu]; !seen {
			order = append(order, menu)
		}
		options[menu] = append(options[menu], option)
	}

	var chosen []chosenMenu
	for _, menu := range order {
		want, requestedHere := requested[menu]
		if !requestedHere {
			want = options[menu][0]
		} else {
			known := false
			for _, option := range options[menu] {
				if option == want {
					known = true
					break
				}
			}
			if !known {
				return nil, fmt.Errorf("unknown option %q for menu %q of board %q (options: %s)",
					want, menu, boardID, strings.Join(options[menu], ", "))
			}
		}
		chosen = append(chosen, chosenMenu{Menu: menu, Option: want})
		// The option's build.* properties override the board's.
		for _, key := range board.Keys() {
			rest, ok := strings.CutPrefix(key, "menu."+menu+"."+want+".")
			if !ok {
				continue
			}
			board.Set(rest, board.Get(key))
		}
	}

	for menu := range requested {
		known := false
		for _, m := range order {
			if m == menu {
				known = true
				break
			}
		}
		if !known {
			return nil, fmt.Errorf("unknown menu %q for board %q", menu, boardID)
		}
	}
	return chosen, nil
}

// get returns an expanded property of the merged platform/board view.
func (c *core) get(key string) (string, bool) {
	value, ok := c.props.GetOk(key)
	if !ok {
		return "", false
	}
	return c.props.ExpandPropsInString(value), true
}

// get returns an expanded property or "" when absent.
func (c *core) prop(key string) string {
	value, _ := c.get(key)
	return value
}

// rel makes an expanded path relative to the core directory: the BUILD file lives in the
// core's repository, so nothing may name the absolute extraction path.
func (c *core) rel(path string) string {
	if !filepath.IsAbs(path) {
		return filepath.Clean(path)
	}
	rel, err := filepath.Rel(c.coreDir.String(), path)
	if err != nil {
		return path
	}
	return rel
}

// splitFlags splits a command line into tokens the way the Arduino recipes and response
// files are written: whitespace-separated, with quoted runs as one token. An escaped
// quote (\") is a literal backslash-quote pair wherever it stands — the recipes and the
// 3.x response files quote macro values with it and the define must reach the compiler
// with the quotes in place. A run opens with either quote character and closes with the
// same one; the other quote character inside a run is part of the value.
//
// A quoted run enclosing a whole token ("-I…", or the recipes' '-DUSB_MANUFACTURER="…"')
// loses its enclosing quotes in both modes. With keepQuotes, a quoted run inside a token
// keeps its quotes: a recipe-driven core writes its macro values plainly quoted
// (-DVARIANT_H="…", -DBOARD_NAME="…") and a #include macro needs its quotes; with plain
// tokenizing (the ESP cores') an interior quoted run's quotes are dropped, the behaviour
// the ESP goldens pin.
func splitFlags(line string, keepQuotes bool) []string {
	var tokens []string
	var token strings.Builder
	quoted := false  // inside a quoted run
	quote := byte(0) // the character that opened the run
	singles, doubles := 0, 0
	flush := func() {
		if token.Len() == 0 {
			singles, doubles = 0, 0
			return
		}
		tok := token.String()
		// A token one quoted run encloses loses the enclosing quotes in both
		// modes: they are the tokenization's, not the value's — the recipes
		// quote whole tokens with single quotes ('-DNAME="value"') and whole
		// paths with double quotes ("-I…").
		if singles == 2 && tok[0] == '\'' && tok[len(tok)-1] == '\'' {
			tok = tok[1 : len(tok)-1]
		} else if doubles == 2 && tok[0] == '"' && tok[len(tok)-1] == '"' {
			tok = tok[1 : len(tok)-1]
		}
		if tok != "" {
			tokens = append(tokens, tok)
		}
		token.Reset()
		singles, doubles = 0, 0
	}
	for i := 0; i < len(line); i++ {
		r := line[i]
		switch {
		case r == '\\' && i+1 < len(line) && line[i+1] == '"':
			token.WriteString(`\"`)
			i++
		case r == '"' || r == '\'':
			if quoted && r != quote {
				// The other quote character inside a run is part of the value.
				if keepQuotes {
					token.WriteByte(r)
				}
			} else {
				quoted = !quoted
				if quoted {
					quote = r
				}
				if keepQuotes {
					token.WriteByte(r)
				}
			}
			if r == '\'' {
				singles++
			} else {
				doubles++
			}
		case (r == ' ' || r == '\t' || r == '\n' || r == '\r') && !quoted:
			flush()
		default:
			token.WriteByte(r)
		}
	}
	flush()
	return tokens
}

// flagTokens expands a recipe's flag string into tokens: splitFlags plus the expansion of
// response files (@path — a 3.x core keeps its flags in tools/sdk/<mcu>/flags/*), whose
// contents are tokens too.
func (c *core) flagTokens(line string, depth int, keepQuotes bool) ([]string, error) {
	if depth > 4 {
		return nil, fmt.Errorf("response files nested too deep at %s", line)
	}
	var tokens []string
	for _, token := range splitFlags(line, keepQuotes) {
		path, ok := strings.CutPrefix(token, "@")
		if !ok {
			tokens = append(tokens, token)
			continue
		}
		if strings.ContainsRune(path, '{') {
			// A response file whose path still holds an unexpanded builder
			// placeholder ({build.path}/build_opt.h of the 2.x cores: the
			// Arduino builder writes it when it runs the recipe; STM32duino's
			// @{build.opt.path} lives in the sketch's build directory, written
			// by the platform's prebuild hook), so the file it names does not
			// exist in the core to read. The token passes through unexpanded —
			// the readers that care about the tokens' content (the recipe
			// defines) filter placeholder tokens out.
			tokens = append(tokens, token)
			continue
		}
		file := c.resolve(path)
		content, err := file.ReadFile()
		if err != nil {
			return nil, fmt.Errorf("reading response file %s: %w", c.rel(path), err)
		}
		expanded, err := c.flagTokens(string(content), depth+1, keepQuotes)
		if err != nil {
			return nil, err
		}
		tokens = append(tokens, expanded...)
	}
	return tokens, nil
}

// resolve makes a path from an expanded property usable for file access: absolute paths
// (they carry the expanded {runtime.platform.path}) stay absolute, relative ones are
// resolved against the core directory.
func (c *core) resolve(path string) *paths.Path {
	if filepath.IsAbs(path) {
		return paths.New(path)
	}
	return c.coreDir.Join(path)
}

// toolOf returns the tool package a path references, when it names one: a
// {runtime.tools.<name>.path}… property that arduino-cli resolves to the installed
// tool package, which lives outside the core's repository.
func toolOf(path string) (string, bool) {
	const marker = "{runtime.tools."
	i := strings.Index(path, marker)
	if i < 0 {
		return "", false
	}
	name, _, _ := strings.Cut(path[i+len(marker):], ".path")
	return name, true
}

// preprocessorFlags walks the tokens of compiler.cpreprocessor.flags (with response
// files expanded) and returns the defines (-D), the include directories (-I,
// -iprefix + -iwithprefixbefore, relative to the core, in flag order) and the BUILD
// labels of the mapped tool packages whose include directories live outside the core.
func (c *core) preprocessorFlags(line string) (defines, includes, toolLabels []string, err error) {
	tokens, err := c.flagTokens(line, 0, false)
	if err != nil {
		return nil, nil, nil, err
	}
	return c.flagsFromTokens(tokens, false)
}

// compileRecipeFlags walks the flags section of recipe.c.o.pattern — everything before
// its {includes} placeholder. A recipe-driven core (STM32duino) carries its defines and
// include directories there ({build.info.flags}, {compiler.stm.extra_include},
// {compiler.arm.cmsis.c.flags}); it defines no compiler.cpreprocessor.flags.
func (c *core) compileRecipeFlags() (defines, includes, toolLabels []string, err error) {
	tokens, err := c.flagTokens(c.prop("recipe.c.o.pattern"), 0, true)
	if err != nil {
		return nil, nil, nil, err
	}
	for i, token := range tokens {
		if token == "{includes}" {
			tokens = tokens[:i]
			break
		}
	}
	return c.flagsFromTokens(tokens, true)
}

// flagsFromTokens walks a token stream for the -D and -I flags (with -iprefix +
// -iwithprefixbefore) of a compile: the defines in flag order, the include directories
// that live inside the core (relative, in flag order), and the BUILD labels of the
// mapped tool packages whose include directories live outside it. keepQuotes marks the
// recipe-driven tokenizing: its define values keep their quotes and are re-escaped for
// Bazel (see escapeDefineQuotes); the ESP tokenizing drops them, the behaviour its
// goldens pin.
func (c *core) flagsFromTokens(tokens []string, keepQuotes bool) (defines, includes, toolLabels []string, err error) {
	prefix := ""
	seenTools := map[string]bool{}
	for i := 0; i < len(tokens); i++ {
		token := tokens[i]
		switch {
		case strings.HasPrefix(token, "-I"):
			dir := token[2:]
			if dir == "" && i+1 < len(tokens) {
				i++
				dir = tokens[i]
			}
			if dir == "" {
				continue
			}
			include, label, err := c.includeTarget(dir)
			if err != nil {
				return nil, nil, nil, err
			}
			if label != "" {
				if !seenTools[label] {
					seenTools[label] = true
					toolLabels = append(toolLabels, label)
				}
				continue
			}
			if include != "" {
				includes = append(includes, include)
			}
		case strings.HasPrefix(token, "-iprefix"):
			prefix = token[len("-iprefix"):]
		case strings.HasPrefix(token, "-iwithprefixbefore"):
			dir := token[len("-iwithprefixbefore"):]
			if dir == "" && i+1 < len(tokens) {
				i++
				dir = tokens[i]
			}
			if dir == "" {
				continue
			}
			include, label, err := c.includeTarget(filepath.Join(prefix, dir))
			if err != nil {
				return nil, nil, nil, err
			}
			if label != "" {
				if !seenTools[label] {
					seenTools[label] = true
					toolLabels = append(toolLabels, label)
				}
				continue
			}
			if include != "" {
				includes = append(includes, include)
			}
		case strings.HasPrefix(token, "-D"):
			if define := token[2:]; define != "" {
				if keepQuotes {
					define = escapeDefineQuotes(define)
				}
				defines = append(defines, define)
			}
		}
	}
	return defines, includes, toolLabels, nil
}

// escapeDefineQuotes escapes the plain double quotes of a define's value — and the
// spaces inside the quoted value. Bazel unquotes a cc define's value the way a shell
// would (a backslash-escaped quote reaches the compiler as a quote, a plain quote is
// eaten as a delimiter, an unescaped space splits the definition into tokens), so a
// macro value that must carry quotes — STM32duino's build.info.flags write
// -DVARIANT_H="…" for the #include VARIANT_H — goes to the compiler in the escaped form
// the recipes themselves use, and a quoted value with spaces in it
// (-DUSB_PRODUCT="Feather nRF52840 Express") stays one definition.
func escapeDefineQuotes(define string) string {
	if !strings.Contains(define, `"`) {
		return define
	}
	var b strings.Builder
	inQuotes := false
	for i := 0; i < len(define); i++ {
		switch ch := define[i]; {
		case ch == '\\' && i+1 < len(define) && define[i+1] == '"':
			// Already escaped in the recipe: it reaches the compiler as is.
			b.WriteString(`\"`)
			i++
		case ch == '"':
			inQuotes = !inQuotes
			b.WriteString(`\"`)
		case ch == ' ' && inQuotes:
			b.WriteString(`\ `)
		default:
			b.WriteByte(ch)
		}
	}
	return b.String()
}

// includeTarget classifies an include directory of a compile: the include path relative
// to the core when it lives inside it (the directory exists in the core package), the
// BUILD label of a mapped submodule or tool when it lives under one, or "" (skipped)
// when it is the sketch's own directory ({build.source.path} — the consumer's package,
// not the core's).
//
// A directory the core package does not carry is outside it even when its path lies
// under the core — STM32duino's cores/arduino/api is a git submodule, empty in the
// release archive — and must be mapped: --tool and --submodule keys are either tool
// package names ({runtime.tools.<name>.path}…) or path prefixes relative to the core.
// The longest matching prefix wins. A directory that is neither is an error: an include
// directory nothing provides would only fail the compile later, with less to go on.
func (c *core) includeTarget(dir string) (include, label string, err error) {
	if strings.Contains(dir, "{build.source.path}") {
		return "", "", nil
	}
	if name, ok := toolOf(dir); ok {
		label, mapped := c.tools[name]
		if !mapped {
			return "", "", fmt.Errorf(
				"include directory %s names tool package %q: pass --tool %s=<label>, the cc_library of the tool's repository that declares its include directories",
				dir, name, name)
		}
		return "", label, nil
	}
	// An absolute directory ({runtime.platform.path}/libraries/…) is judged
	// core-relative: the submodule and tool paths the mappings name are relative
	// to the core.
	dir = c.rel(dir)
	// A mapped submodule wins before the existence check: its directory exists in
	// the core package but is empty (the submodule's content is not in the
	// release archive).
	for key, label := range c.submodules {
		if dir == key || strings.HasPrefix(dir, key+"/") {
			return "", label, nil
		}
	}
	if !strings.Contains(dir, "{") {
		// A relative directory may climb out and back (…/cores/arduino/../../libraries):
		// judge and emit the cleaned path.
		dir = filepath.Clean(dir)
	}
	if c.resolve(dir).Exist() {
		return dir, "", nil
	}
	best := ""
	for key := range c.tools {
		if strings.HasPrefix(key, "{runtime.tools.") {
			continue // tool package names are matched above, through toolOf
		}
		if !strings.HasPrefix(dir, key) {
			continue
		}
		if key == dir || (len(key) > len(best) && strings.HasPrefix(dir[len(key):], "/")) {
			best = key
		}
	}
	if best != "" {
		return "", c.tools[best], nil
	}
	return "", "", nil
}

// compileFlags splits compiler.c.flags and compiler.cpp.flags into the three groups the
// cc.target snippet needs: the flags common to both languages (in the C recipe's order),
// the C++-only ones, and the C-only ones. -O*, -g*, -MMD and -c are dropped: Bazel owns
// them through the compilation mode.
func (c *core) compileFlags() (common, cxxOnly, cOnly []string, err error) {
	cppTokens, err := c.flagTokens(c.prop("compiler.cpp.flags"), 0, false)
	if err != nil {
		return nil, nil, nil, err
	}
	cppSet := map[string]bool{}
	for _, token := range cppTokens {
		cppSet[token] = true
	}
	cTokens, err := c.flagTokens(c.prop("compiler.c.flags"), 0, false)
	if err != nil {
		return nil, nil, nil, err
	}
	inCpp := map[string]bool{}
	for i := 0; i < len(cTokens); i++ {
		token := cTokens[i]
		if dropped(token) || includeFlag(token) || placeholderFlag(token) {
			continue
		}
		if linkOnly(token) {
			i++ // the flag's argument is skipped with it
			continue
		}
		if cppSet[token] {
			common = append(common, token)
			inCpp[token] = true
		} else {
			cOnly = append(cOnly, token)
		}
	}
	for i := 0; i < len(cppTokens); i++ {
		token := cppTokens[i]
		if dropped(token) || inCpp[token] || linkOnly(token) || includeFlag(token) || placeholderFlag(token) {
			if linkOnly(token) {
				i++ // the flag's argument is skipped with it
			}
			continue
		}
		cxxOnly = append(cxxOnly, token)
	}
	return common, cxxOnly, cOnly, nil
}

// placeholderFlag is a token that still holds an unexpanded builder placeholder
// ({build.path}/sketch/build.opt of the recipe-driven cores: the Arduino builder
// writes the file when it runs the recipe). Nothing of it exists at generation
// time, and the cc.target snippet must not carry a literal placeholder as a copt —
// the flagTokens passthrough keeps such a token in the stream for the readers
// that filter placeholders themselves (the recipe defines); the target snippet
// drops it here.
func placeholderFlag(flag string) bool {
	return strings.ContainsRune(flag, '{')
}

func dropped(flag string) bool {
	return strings.HasPrefix(flag, "-O") || strings.HasPrefix(flag, "-g") ||
		flag == "-MMD" || flag == "-c"
}

// linkOnly is a link-only flag of the compile flags' line (-u _printf_float of the
// Adafruit nRF52 core's build.float_flags, which its compile and link recipes share):
// the compile does not use it, the generated :core's linkopts carry it from the link
// recipe. It takes an argument, which the caller skips with it.
func linkOnly(token string) bool {
	return token == "-u"
}

// includeFlag is a compile flag that names an include directory (-I, -iprefix,
// -iwithprefixbefore): the generated core declares its include directories itself
// (the :core target's includes), not in the cc.target snippet.
func includeFlag(token string) bool {
	return strings.HasPrefix(token, "-I") || strings.HasPrefix(token, "-iprefix") ||
		strings.HasPrefix(token, "-iwithprefixbefore")
}

// sdkLib is a prebuilt SDK library a -l option resolved to inside the core.
type sdkLib struct {
	name    string // the -l name, e.g. "foo" for libfoo.a
	archive string // the archive path relative to the core, e.g. "tools/sdk/lib/libfoo.a"
}

// libToken is one token of compiler.c.elf.libs (or of a combine recipe's link group) in
// recipe order: a prebuilt SDK library the -L search path resolved to inside the core, a
// library a mapped tool provides (its archive lives under the tool's path, outside the
// core — the label's cc_library carries it), or a flag kept as a link option (the -lgcc
// and -lstdc++ the core does not ship).
type libToken struct {
	lib  *sdkLib
	tool string
	raw  string
}

// searchDirs extracts a token stream's -L options (the library and linker-script search
// directories, relative to the core), in order, without duplicates.
func (c *core) searchDirs(tokens []string) []string {
	var dirs []string
	seen := map[string]bool{}
	for i := 0; i < len(tokens); i++ {
		if !strings.HasPrefix(tokens[i], "-L") {
			continue
		}
		dir := tokens[i][2:]
		if dir == "" && i+1 < len(tokens) {
			i++
			dir = tokens[i]
		}
		if dir == "" {
			continue
		}
		dir = c.rel(dir)
		if !seen[dir] {
			seen[dir] = true
			dirs = append(dirs, dir)
		}
	}
	return dirs
}

// linkFlags walks the tokens of the combine recipe's flags (compiler.c.elf.flags and
// compiler.c.elf.extra_flags, response files expanded) against the -L search path and
// returns the linkopts, the linker scripts the -T options name (relative, in flag order)
// and the libs sequence of the recipe's link group: its -l options resolved to the
// prebuilt SDK libraries where it could, kept as flags where it could not.
//
// The -L search path starts with the -L options of recipe.c.combine.pattern itself: a
// 2.x core (arduino-esp32 2.0.14) names the SDK lib, ld and memory-type directories only
// there (`-L{compiler.sdk.path}/lib -L{compiler.sdk.path}/ld
// -L{compiler.sdk.path}/{build.memory_type}`), while its chip-suffixed
// compiler.c.elf.flags carry the -T and -l names bare. Cores that keep the -L options in
// compiler.c.elf.flags instead (1.x, the fixture forms) resolve the same way — the
// recipe repeats those directories.
func (c *core) linkFlags() (linkopts, ldScripts []string, libs []sdkLib, libTokens []libToken, err error) {
	var searchDirs []string
	for _, source := range []string{
		c.prop("recipe.c.combine.pattern"),
		c.prop("compiler.c.elf.flags"),
	} {
		tokens, err := c.flagTokens(source, 0, false)
		if err != nil {
			return nil, nil, nil, nil, err
		}
		searchDirs = append(searchDirs, c.searchDirs(tokens)...)
	}
	if extra, ok := c.get("compiler.c.elf.extra_flags"); ok && extra != "" {
		tokens, err := c.flagTokens(extra, 0, false)
		if err != nil {
			return nil, nil, nil, nil, err
		}
		searchDirs = append(searchDirs, c.searchDirs(tokens)...)
	}
	tokens, err := c.flagTokens(c.prop("compiler.c.elf.flags"), 0, false)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	for i := 0; i < len(tokens); i++ {
		token := tokens[i]
		switch {
		case strings.HasPrefix(token, "-L"):
			// Already collected into searchDirs above.
			if token == "-L" {
				i++
			}
		case strings.HasPrefix(token, "-T"):
			name := token[2:]
			if name == "" && i+1 < len(tokens) {
				i++
				name = tokens[i]
			}
			if name == "" {
				continue
			}
			script := c.resolveIn(searchDirs, name)
			if script == "" {
				linkopts = append(linkopts, "-T", name)
				continue
			}
			ldScripts = append(ldScripts, script)
			linkopts = append(linkopts, "-T$(execpath "+script+")")
		case strings.HasPrefix(token, "-u"):
			symbol := token[2:]
			if symbol == "" && i+1 < len(tokens) {
				i++
				symbol = tokens[i]
			}
			if symbol != "" {
				linkopts = append(linkopts, "-Wl,-u,"+symbol)
			}
		default:
			linkopts = append(linkopts, token)
		}
	}

	libsLine := c.prop("compiler.c.elf.libs")
	libsTokens, err := c.flagTokens(libsLine, 0, false)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	seen := map[string]bool{} // a -l resolved twice is one library
	for _, token := range libsTokens {
		name, ok := strings.CutPrefix(token, "-l")
		if !ok || name == "" {
			libTokens = append(libTokens, libToken{raw: token})
			continue
		}
		archive := c.resolveIn(searchDirs, "lib"+name+".a")
		if archive == "" {
			if label := c.toolLibProvider(searchDirs); label != "" {
				// The library's search directory lies under a mapped tool's
				// path: the tool's cc_library provides it.
				libTokens = append(libTokens, libToken{tool: label})
				continue
			}
			libTokens = append(libTokens, libToken{raw: token})
			continue
		}
		if !seen[name] {
			seen[name] = true
			libs = append(libs, sdkLib{name: name, archive: archive})
		}
		libTokens = append(libTokens, libToken{lib: &sdkLib{name: name, archive: archive}})
	}
	return linkopts, ldScripts, libs, libTokens, nil
}

// toolLibProvider returns the BUILD label of the mapped tool whose path one of the -L
// search directories names, or "" when none does: a library the -l options cannot
// resolve inside the core but whose search directory lies under a mapped tool's path
// ({runtime.tools.<name>.path}…) is provided by that tool's cc_library — the label
// joins the generated :core's deps.
func (c *core) toolLibProvider(dirs []string) string {
	for _, dir := range dirs {
		if name, ok := toolOf(dir); ok {
			if label, mapped := c.tools[name]; mapped {
				return label
			}
			continue
		}
		dir = c.rel(dir)
		if strings.Contains(dir, "{") {
			continue
		}
		best := ""
		for key := range c.tools {
			if strings.HasPrefix(key, "{runtime.tools.") {
				continue // tool package names are matched above, through toolOf
			}
			if !strings.HasPrefix(dir, key) {
				continue
			}
			if key == dir || (len(key) > len(best) && strings.HasPrefix(dir[len(key):], "/")) {
				best = key
			}
		}
		if best != "" {
			return c.tools[best]
		}
	}
	return ""
}

// ldScriptTarget is a linker script exposed as its own BUILD target: the $(execpath) of
// the linkopts reference the target, not the script's path — a path with parentheses
// (STM32duino's variant directories, e.g. F411R(C-E)T) would end the $(...) expression
// early.
type ldScriptTarget struct {
	name string
	rel  string
}

// scriptTarget returns the BUILD target name of a linker script relative to the core,
// adding it to targets when new. The name is ld_script_ plus the path with the
// characters a BUILD target name may not carry replaced by underscores; two different
// scripts colliding on one name are an error.
func (c *core) scriptTarget(rel string, targets *[]ldScriptTarget) (string, error) {
	var b strings.Builder
	b.WriteString("ld_script_")
	for _, r := range rel {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9',
			r == '_', r == '.', r == '-', r == '=':
			b.WriteRune(r)
		default:
			b.WriteRune('_')
		}
	}
	name := b.String()
	for _, target := range *targets {
		if target.name != name {
			continue
		}
		if target.rel == rel {
			return name, nil
		}
		return "", fmt.Errorf("linker scripts %s and %s collide on the BUILD target name %s", target.rel, rel, name)
	}
	*targets = append(*targets, ldScriptTarget{name: name, rel: rel})
	return name, nil
}

// recipeLinkFlags walks the combine recipe of a recipe-driven core — one that keeps its
// whole link command in recipe.c.combine.pattern and defines no compiler.c.elf.libs
// (STM32duino: the recipe carries the linker scripts as -Wl,--default-script and
// -Wl,--script, and the libraries as -l options around {object_files} and
// {archive_file_path}). It returns the linkopts before the recipe's link group, the
// linker scripts, the group's lib tokens and the linkopts after it (the -lm, -lgcc and
// -lstdc++ the group closes before), in recipe order.
//
// Tokens that name the build's own artifacts — the compiler driver, -o and the map
// file, {object_files}, {archive_file_path}, -L{build.path} — are dropped: Bazel owns
// the link line's inputs and outputs.
func (c *core) recipeLinkFlags() (linkopts, ldScripts []string, libs []sdkLib, libTokens []libToken, post []string, scriptTargets []ldScriptTarget, err error) {
	recipe := c.prop("recipe.c.combine.pattern")
	if recipe == "" {
		return nil, nil, nil, nil, nil, nil, fmt.Errorf(
			"no compiler.c.elf.libs and no recipe.c.combine.pattern: nothing carries the link")
	}
	var searchDirs []string
	for _, source := range []string{recipe, c.prop("compiler.c.elf.flags")} {
		tokens, err := c.flagTokens(source, 0, true)
		if err != nil {
			return nil, nil, nil, nil, nil, nil, err
		}
		searchDirs = append(searchDirs, c.searchDirs(tokens)...)
	}
	tokens, err := c.flagTokens(recipe, 0, true)
	if err != nil {
		return nil, nil, nil, nil, nil, nil, err
	}
	seen := map[string]bool{} // a -l resolved twice is one library
	const (
		preGroup = iota
		inGroup
		postGroup
	)
	section := preGroup
	for i := 0; i < len(tokens); i++ {
		token := tokens[i]
		switch {
		case token == "-Wl,--start-group":
			section = inGroup
			continue
		case token == "-Wl,--end-group":
			section = postGroup
			continue
		case token == "-o":
			i++ // the ELF path is the build's, not the core's
			continue
		case strings.Contains(token, "{"):
			// The compiler driver ({compiler.path}{compiler.c.elf.cmd}), the object
			// files and the core archive ({object_files}, {archive_file_path}), the
			// map file and the build dir's -L: the build's own, not linkopts.
			continue
		}
		var emit func(token string)
		switch section {
		case preGroup:
			emit = func(token string) { linkopts = append(linkopts, token) }
		case inGroup:
			emit = func(token string) { libTokens = append(libTokens, libToken{raw: token}) }
		default:
			emit = func(token string) { post = append(post, token) }
		}
		switch {
		case strings.HasPrefix(token, "-L"):
			// Already collected into searchDirs above.
			if token == "-L" {
				i++
			}
		case strings.HasPrefix(token, "-Wl,--default-script="), strings.HasPrefix(token, "-Wl,--script="):
			option := "-Wl,--default-script="
			if strings.HasPrefix(token, "-Wl,--script=") {
				option = "-Wl,--script="
			}
			script := token[len(option):]
			if !c.resolve(script).Exist() {
				emit(token)
				continue
			}
			rel := c.rel(script)
			target, err := c.scriptTarget(rel, &scriptTargets)
			if err != nil {
				return nil, nil, nil, nil, nil, nil, err
			}
			ldScripts = append(ldScripts, rel)
			emit(option + "$(execpath :" + target + ")")
		case strings.HasPrefix(token, "-T"):
			name := token[2:]
			if name == "" && i+1 < len(tokens) {
				i++
				name = tokens[i]
			}
			if name == "" {
				continue
			}
			script := c.resolveIn(searchDirs, name)
			if script == "" {
				emit("-T")
				emit(name)
				continue
			}
			target, err := c.scriptTarget(script, &scriptTargets)
			if err != nil {
				return nil, nil, nil, nil, nil, nil, err
			}
			ldScripts = append(ldScripts, script)
			emit("-T$(execpath :" + target + ")")
		case strings.HasPrefix(token, "-u"):
			symbol := token[2:]
			if symbol == "" && i+1 < len(tokens) {
				i++
				symbol = tokens[i]
			}
			if symbol != "" {
				emit("-Wl,-u,"+symbol)
			}
		case strings.HasPrefix(token, "-l"):
			name := token[2:]
			if name == "" && i+1 < len(tokens) {
				i++
				name = tokens[i]
			}
			if name == "" {
				emit(token)
				continue
			}
			archive := c.resolveIn(searchDirs, "lib"+name+".a")
			if archive == "" {
				if label := c.toolLibProvider(searchDirs); label != "" {
					// The library's search directory lies under a mapped
					// tool's path: the tool's cc_library provides it.
					libTokens = append(libTokens, libToken{tool: label})
					continue
				}
				// Not inside the core: the compiler driver finds it — newlib's
				// libc, libm, libgcc, libstdc++.
				emit(token)
				continue
			}
			if !seen[name] {
				seen[name] = true
				libs = append(libs, sdkLib{name: name, archive: archive})
			}
			libTokens = append(libTokens, libToken{lib: &sdkLib{name: name, archive: archive}})
		default:
			emit(token)
		}
	}
	return linkopts, ldScripts, libs, libTokens, post, scriptTargets, nil
}

// resolveIn returns name found in one of the directories (relative to the core), or ""
// when no directory holds it.
func (c *core) resolveIn(dirs []string, name string) string {
	for _, dir := range dirs {
		candidate := c.resolve(filepath.Join(dir, name))
		if candidate.Exist() {
			return filepath.Join(dir, name)
		}
	}
	return ""
}

// recipeDefines returns the -D defines of a compile recipe's flags, in recipe
// order: every -D token after the board's properties are expanded (a menu's
// {build.lwip_flags} expands into several defines), deduplicated. Tokens with
// an unexpanded placeholder ({build.arch}, {source_file}) are builder-provided
// values no property expands; they are not defines of the board. The compile
// recipes carry defines the preprocessor flags do not — the ESP8266 core
// compiles with -D{build.sdk}=1 and the lwip menu's flags — and the C and C++
// recipes pass the same board defines, so the C recipe's are the board's.
func (c *core) recipeDefines(recipe string) ([]string, error) {
	tokens, err := c.flagTokens(c.prop(recipe), 0, false)
	if err != nil {
		return nil, err
	}
	var defines []string
	seen := map[string]bool{}
	for _, token := range tokens {
		define, ok := strings.CutPrefix(token, "-D")
		if !ok || define == "" || seen[define] || strings.ContainsRune(define, '{') {
			continue
		}
		seen[define] = true
		defines = append(defines, define)
	}
	return defines, nil
}

// prelinkStep is one linker script the core's prelink hooks preprocess with the
// toolchain's compiler. The Arduino builder copies {build.flash_ld} into the
// build directory first and preprocesses it and the common-script header with
// `gcc -CC -E -P`; the copy is build-directory bookkeeping the Bazel graph does
// not need — the preprocessing reads the core's own file — so only the
// preprocess hooks become steps.
type prelinkStep struct {
	// output is the generated target's name: the hook's build-path output
	// file name (e.g. "local.eagle.flash.ld").
	output string
	// src is the preprocessed input file, relative to the core
	// (e.g. "tools/sdk/ld/eagle.flash.4m2m.ld").
	src string
	// flags are the hook's preprocessor flags with the board's properties
	// expanded (e.g. -CC, -E, -P, -DVTABLES_IN_FLASH and the mmu menu's
	// defines).
	flags []string
	// rewrites are the INCLUDE references the output keeps, mapped to the
	// label of the file they must name in Bazel's layout: another prelink
	// output (the ":<output>" target) or a core file (its core-relative
	// path). The Arduino builder resolves them through the build directory
	// and the -L search paths of the combine recipe; a Bazel link action
	// has neither, so the prelink action rewrites every INCLUDE it can
	// resolve to the file's actual path.
	rewrites map[string]string
	// includes are the core files the input's quoted C-preprocessor
	// #includes read (transitively): extra inputs of the prelink action.
	includes []string
	// replacements are the textual rewrites of the preprocessed output:
	// the irom0.text rules that key on the Arduino builder's object file
	// names do not match Bazel's (<basename>.o), and the replacement
	// wildcard excludes the SDK and toolchain archives the script leaves
	// in IRAM.
	replacements []replacement
}

// replacement is one textual rewrite of a prelink output: the prelink action
// replaces every occurrence of from with to.
type replacement struct {
	from, to string
}

// buildPathToken is the recipe placeholder for the sketch's build directory.
// It is not a property of platform.txt or boards.txt (the Arduino builder
// substitutes it when it runs the recipe), so property expansion leaves it
// in place and the hooks keep their shape.
const buildPathToken = "{build.path}/"

// prelinkSteps parses the core's recipe.hooks.linking.prelink.* hooks into the
// linker scripts they preprocess.
//
// A hook that does not run the compiler ({compiler.*.cmd}) is build-directory
// bookkeeping and is skipped. A hook that runs the compiler must have the
// preprocessing shape `<compiler> -CC -E -P <flags> "<input>" -o
// "{build.path}/<output>"`, where the input is either a copy of
// tools/sdk/ld/{build.flash_ld} an earlier hook made under {build.path}/ld_h/
// or a .ld.h file of tools/sdk/ld. Anything else fails: the generated BUILD
// would silently miss a step the real build runs.
func (c *core) prelinkSteps() ([]prelinkStep, error) {
	copies := map[string]string{} // build-path file name -> core-relative source
	var steps []prelinkStep
	for i := 1; ; i++ {
		key := fmt.Sprintf("recipe.hooks.linking.prelink.%d.pattern", i)
		raw, ok := c.props.GetOk(key)
		if !ok {
			break
		}
		switch {
		case strings.Contains(raw, "{runtime.tools.cp}"):
			// The hook copies a linker script of the core into the build
			// directory (the ESP8266 core copies {build.flash_ld} there to
			// preprocess it in the next hook). The copy's source is the
			// step's real input.
			tokens := splitFlags(c.prop(key), false)
			if len(tokens) < 2 {
				return nil, fmt.Errorf("prelink hook %d: expected \"<cp> <source> <destination>\", got %s", i, strings.Join(tokens, " "))
			}
			src, dst := tokens[len(tokens)-2], tokens[len(tokens)-1]
			if !strings.HasPrefix(dst, buildPathToken) {
				return nil, fmt.Errorf("prelink hook %d: copies %q outside the build directory", i, dst)
			}
			srcRel := c.rel(src)
			if !c.resolve(srcRel).Exist() {
				return nil, fmt.Errorf("prelink hook %d: copies %q, which is not a file of the core (%s)", i, src, srcRel)
			}
			copies[strings.TrimPrefix(dst, buildPathToken)] = srcRel
		case strings.Contains(raw, "{compiler."):
			// The hook runs the toolchain's compiler: the preprocessing
			// whose output the generated BUILD must produce.
			step, err := c.parsePreprocessHook(i, splitFlags(c.prop(key), false), copies)
			if err != nil {
				return nil, err
			}
			steps = append(steps, step)
		}
		// Every other hook (the mkdir of the ld_h directory, the signing
		// tools) only touches the build directory; the Bazel graph does not
		// need it.
	}
	// The replacement wildcards exclude the link's SDK and toolchain
	// archives (the ones the scripts do not flash-place), so the prelink
	// needs the link's -l list.
	_, _, _, libTokens, err := c.linkFlags()
	if err != nil {
		return nil, err
	}
	if err := c.resolvePrelinkIncludes(steps, excludeLibs(libTokens)); err != nil {
		return nil, err
	}
	return steps, nil
}

// excludeLibs renders the link's -l libraries as the archive patterns of the
// prelink's replacement wildcard: every library the link carries that the
// scripts do not flash-place — the SDK and toolchain archives that stay in
// IRAM.
func excludeLibs(libTokens []libToken) []string {
	seen := map[string]bool{}
	var excludes []string
	for _, token := range libTokens {
		raw := token.raw
		if token.lib != nil {
			raw = "-l" + token.lib.name
		}
		name, ok := strings.CutPrefix(raw, "-l")
		if !ok || name == "" || seen[name] {
			continue
		}
		seen[name] = true
		excludes = append(excludes, "*lib"+name+".a:")
	}
	sort.Strings(excludes)
	return excludes
}

// parsePreprocessHook classifies one prelink hook's tokens. A hook with the
// preprocessing shape returns its step; the copy hook returns a step with an
// empty output whose src is the copied file's build-path name.
func (c *core) parsePreprocessHook(index int, tokens []string, copies map[string]string) (prelinkStep, error) {
	o := -1
	for i, token := range tokens {
		if token == "-o" {
			o = i
			break
		}
	}
	if o < 2 || o+1 >= len(tokens) {
		return prelinkStep{}, fmt.Errorf(
			"prelink hook %d: expected \"<compiler> -CC -E -P <flags> <input> -o {build.path}/<output>\", got %s",
			index, strings.Join(tokens, " "))
	}
	input, out := tokens[o-1], tokens[o+1]
	if !strings.HasPrefix(out, buildPathToken) {
		return prelinkStep{}, fmt.Errorf("prelink hook %d: output %q is not in the build directory", index, out)
	}
	if rest, ok := strings.CutPrefix(input, buildPathToken); ok {
		src, copied := copies[rest]
		if !copied {
			return prelinkStep{}, fmt.Errorf(
				"prelink hook %d: preprocesses %s, which no earlier hook copies from the core", index, rest)
		}
		return prelinkStep{output: strings.TrimPrefix(out, buildPathToken), src: src, flags: tokens[1 : o-1]}, nil
	}
	src := c.rel(input)
	if !c.resolve(src).Exist() {
		return prelinkStep{}, fmt.Errorf("prelink hook %d: input %q is not a file of the core (%s)", index, input, src)
	}
	return prelinkStep{output: strings.TrimPrefix(out, buildPathToken), src: src, flags: tokens[1 : o-1]}, nil
}

// includeRe matches an INCLUDE reference of a linker script, quoted or bare.
var includeRe = regexp.MustCompile(`(?m)^[ \t]*INCLUDE[ \t]+(?:"([^"]*)"|([^" \t\r\n]+))`)

// cppIncludeRe matches a quoted C-preprocessor #include of a linker-script
// header: the files the prelink preprocessing reads besides the script itself
// (the ESP8266 core's eagle.app.v6.common.ld.h includes its vtables header
// from the same directory). Angle includes name toolchain or system headers
// the preprocessor finds on its own.
var cppIncludeRe = regexp.MustCompile(`(?m)^[ \t]*#include[ \t]*"([^"]*)"`)

// objMatcherRe matches an input-section rule that keys on the Arduino
// builder's object file names (<source>.cpp.o). Bazel names its objects and
// archive members <basename>.o, so the prelink rewrites these rules into a
// wildcard that keeps the EXCLUDE_FILE objects (with their names normalized)
// and the link's SDK and toolchain archives out of the flash.
var objMatcherRe = regexp.MustCompile(`(?m)^[ \t]*\*\.(?:cpp|cc|c)\.o\(.*$`)

// excludeFileRe matches the EXCLUDE_FILE (...) list of an input-section rule.
var excludeFileRe = regexp.MustCompile(`EXCLUDE_FILE \(([^)]*)\)`)

// resolvePrelinkIncludes scans every step's input for INCLUDE references and
// maps each one to the label of the file it must name in the generated BUILD:
// another prelink output, or a file of the core found relative to the input's
// directory or the core root. It also collects the files the input's quoted
// C-preprocessor #includes read (recursively) and the object-name rule
// replacements. An INCLUDE the Arduino builder would resolve some other way
// (an absolute path, a -L search directory) is an error — the generated BUILD
// could not reproduce it.
func (c *core) resolvePrelinkIncludes(steps []prelinkStep, excludes []string) error {
	outputs := map[string]bool{}
	for _, step := range steps {
		outputs[step.output] = true
	}
	for i := range steps {
		step := &steps[i]
		step.rewrites = map[string]string{}
		var err error
		step.includes, step.replacements, err = c.scanScripts(step.src, outputs, step.rewrites, map[string]bool{step.src: true}, excludes)
		if err != nil {
			return err
		}
	}
	return nil
}

// scanScripts reads one prelink script (or one of its quoted #includes) and
// collects the INCLUDE references to rewrite, the quoted #includes' files and
// the object-name rule replacements, transitively through the #includes.
// visited guards the recursion.
func (c *core) scanScripts(src string, outputs map[string]bool, rewrites map[string]string, visited map[string]bool, excludes []string) ([]string, []replacement, error) {
	content, err := c.resolve(src).ReadFile()
	if err != nil {
		return nil, nil, fmt.Errorf("reading %s: %w", src, err)
	}
	var includes []string
	var replacements []replacement
	add := func(list []string, rel string) []string {
		for _, existing := range list {
			if existing == rel {
				return list
			}
		}
		return append(list, rel)
	}
	for _, match := range cppIncludeRe.FindAllStringSubmatch(string(content), -1) {
		rel := c.findIncludeTarget(src, match[1])
		if rel == "" || visited[rel] {
			continue
		}
		visited[rel] = true
		includes = add(includes, rel)
		nestedIncludes, nestedReplacements, err := c.scanScripts(rel, outputs, rewrites, visited, excludes)
		if err != nil {
			return nil, nil, err
		}
		for _, include := range nestedIncludes {
			includes = add(includes, include)
		}
		replacements = append(replacements, nestedReplacements...)
	}
	for _, match := range objMatcherRe.FindAllStringSubmatch(string(content), -1) {
		line := strings.TrimSpace(match[0])
		replacement := objMatcherReplacement(line, excludes)
		duplicate := false
		for _, existing := range replacements {
			if existing.from == replacement.from {
				duplicate = true
				break
			}
		}
		if !duplicate {
			replacements = append(replacements, replacement)
		}
	}
	for _, match := range includeRe.FindAllStringSubmatch(string(content), -1) {
		name := match[1]
		if name == "" {
			name = match[2]
		}
		if _, done := rewrites[name]; done {
			continue
		}
		switch {
		case outputs[name]:
			rewrites[name] = ":" + name
		default:
			rel := c.findIncludeTarget(src, name)
			if rel == "" {
				return nil, nil, fmt.Errorf("prelink script %s: INCLUDE %q names neither another prelink output nor a file of the core", src, name)
			}
			rewrites[name] = rel
		}
	}
	return includes, replacements, nil
}

// objMatcherReplacement renders the wildcard that replaces one object-name
// input-section rule: the rule's own EXCLUDE_FILE objects (their names
// normalized to Bazel's <basename>.o) plus the SDK and toolchain archives
// stay out of the wildcard's reach.
func objMatcherReplacement(line string, excludes []string) replacement {
	var objects []string
	seen := map[string]bool{}
	for _, match := range excludeFileRe.FindAllStringSubmatch(line, -1) {
		for _, field := range strings.Fields(match[1]) {
			name := strings.TrimSuffix(field, ".cpp.o")
			name = strings.TrimSuffix(name, ".cc.o")
			name = strings.TrimSuffix(name, ".c.o")
			if !strings.HasPrefix(name, "*") {
				name = "*" + name
			}
			if !seen[name] {
				seen[name] = true
				objects = append(objects, name)
			}
		}
	}
	kept := append(append([]string{}, objects...), excludes...)
	list := strings.Join(kept, " ")
	return replacement{
		from: line,
		to:   fmt.Sprintf("*(EXCLUDE_FILE (%s) .literal*, EXCLUDE_FILE (%s) .text*)", list, list),
	}
}

// findIncludeTarget resolves an INCLUDE name of the linker script src (both
// core-relative) to the core-relative path of the file it names: relative to
// the script's directory first (the ld scripts' INCLUDE "../ld/..." form),
// then relative to the core root, or "" when neither exists.
func (c *core) findIncludeTarget(src, name string) string {
	for _, candidate := range []string{
		filepath.Join(filepath.Dir(src), name),
		filepath.Clean(name),
	} {
		candidate = filepath.ToSlash(filepath.Clean(candidate))
		if c.resolve(candidate).Exist() {
			return candidate
		}
	}
	return ""
}
