// elf2bin assembles an Arduino ESP8266 firmware .bin from esptool's outputs, in the layout the
// cores' tools/elf2bin.py produces: elf2bin --eboot-image <bin> --ram-image <bin> --irom-image
// <bin> --elf <sketch.elf> --out <bin>.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/mantasindrasius/bazel-arduino-framework/arduino/elf2bin"
)

func main() {
	ebootImage := flag.String("eboot-image", "", "the eboot bootloader image (esptool's elf2image output for eboot.elf)")
	ramImage := flag.String("ram-image", "", "the sketch's RAM-segments image (esptool's elf2image 0x000000 output)")
	iromImage := flag.String("irom-image", "", "the sketch's IROM data (esptool's elf2image 0x<offset> output)")
	elfPath := flag.String("elf", "", "the sketch ELF, for the .irom0.text load address")
	out := flag.String("out", "", "output .bin file")
	flag.Parse()
	if *ebootImage == "" || *ramImage == "" || *iromImage == "" || *elfPath == "" || *out == "" {
		fmt.Fprintln(os.Stderr, "usage: elf2bin --eboot-image <bin> --ram-image <bin> --irom-image <bin> --elf <sketch.elf> --out <bin>")
		os.Exit(2)
	}
	if err := elf2bin.Assemble(*ebootImage, *ramImage, *iromImage, *elfPath, *out); err != nil {
		fmt.Fprintln(os.Stderr, "elf2bin:", err)
		os.Exit(1)
	}
}
