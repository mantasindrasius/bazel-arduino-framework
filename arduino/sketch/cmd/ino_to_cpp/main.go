// ino_to_cpp writes the C++ source of an Arduino sketch: ino_to_cpp --main <path> --out <file.cpp> <ino>...
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/mantasindrasius/bazel-arduino-framework/arduino/sketch"
)

func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "ino_to_cpp: "+format+"\n", args...)
	os.Exit(1)
}

func main() {
	mainFile := flag.String("main", "", "the sketch's main .ino file")
	out := flag.String("out", "", "the C++ file to write")
	flag.Parse()
	if *mainFile == "" {
		fail("--main is required")
	}
	if *out == "" {
		fail("--out is required")
	}
	inos := flag.Args()
	if len(inos) == 0 {
		fail("no .ino files given")
	}
	files := make([]sketch.File, 0, len(inos))
	for _, name := range inos {
		content, err := os.ReadFile(name)
		if err != nil {
			fail("%v", err)
		}
		files = append(files, sketch.File{Name: name, Content: string(content)})
	}
	source, err := sketch.Merge(files, *mainFile)
	if err != nil {
		fail("%v", err)
	}
	if err := os.WriteFile(*out, source, 0o644); err != nil {
		fail("%v", err)
	}
}
