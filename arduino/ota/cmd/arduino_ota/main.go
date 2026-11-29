// arduino_ota uploads an app image over the network:
// arduino_ota --file <app.bin> --host <ip> [--port 3232] [--password <p>] [--spiffs]
package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/mantasindrasius/bazel-arduino-framework/arduino/ota"
)

func main() {
	var opts ota.Options
	flag.StringVar(&opts.File, "file", "", "app image (.bin)")
	flag.StringVar(&opts.Host, "host", "", "device address")
	flag.IntVar(&opts.Port, "port", 3232, "device UDP port")
	flag.StringVar(&opts.Password, "password", "", "OTA password")
	flag.StringVar(&opts.LocalAddr, "local-addr", "", "address the device connects back to")
	flag.IntVar(&opts.LocalPort, "local-port", 0, "local TCP port (0: any)")
	flag.BoolVar(&opts.Spiffs, "spiffs", false, "upload a SPIFFS image")
	flag.Parse()
	if opts.File == "" || opts.Host == "" {
		fmt.Fprintln(os.Stderr, "usage: arduino_ota --file <app.bin> --host <ip> [--port 3232] [--password <p>]")
		os.Exit(2)
	}
	if err := ota.Upload(context.Background(), opts); err != nil {
		fmt.Fprintln(os.Stderr, "OTA upload failed:", err)
		os.Exit(1)
	}
	fmt.Println("OTA upload done")
}
