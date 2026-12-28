// arduino_touch resets a native-USB board into its ROM bootloader with the 1200-bps touch and
// prints the serial device the upload must use:
//
//	arduino_touch --port <device> [--wait 10s] [--glob <pattern>]
//
// It opens --port at 1200 baud with DTR/RTS low and closes it, waits for the port to vanish and
// an upload port to appear (the same name again, or the single new device matching --glob; the
// default is /dev/cu.usbmodem* on macOS and /dev/ttyACM* on Linux), and prints that device on
// stdout. Progress goes to stderr; any failure exits 1 with a message.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"
	"time"

	"github.com/mantasindrasius/bazel-arduino-framework/arduino/monitor"
)

func main() {
	os.Exit(run())
}

func defaultGlob() string {
	if runtime.GOOS == "darwin" {
		return "/dev/cu.usbmodem*"
	}
	return "/dev/ttyACM*"
}

func run() int {
	port := flag.String("port", "", "serial device to touch (e.g. /dev/cu.usbmodem01)")
	wait := flag.Duration("wait", 10*time.Second, "how long to wait for the upload port")
	glob := flag.String("glob", defaultGlob(), "pattern of the serial devices an upload port can be")
	flag.Parse()
	if *port == "" || flag.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "usage: arduino_touch --port <device> [--wait 10s] [--glob <pattern>]")
		return 2
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	before, err := filepath.Glob(*glob)
	if err != nil {
		fmt.Fprintln(os.Stderr, "arduino_touch:", err)
		return 1
	}
	fmt.Fprintf(os.Stderr, "touch 1200 bps on %s\n", *port)
	if err := monitor.Touch(*port); err != nil {
		fmt.Fprintln(os.Stderr, "arduino_touch:", err)
		return 1
	}
	chosen, err := monitor.WaitUploadPort(ctx, *port, *glob, before, *wait, 50*time.Millisecond)
	if err != nil {
		fmt.Fprintln(os.Stderr, "arduino_touch:", err)
		return 1
	}
	fmt.Fprintf(os.Stderr, "upload port %s\n", chosen)
	fmt.Println(chosen)
	return 0
}
