// arduino_monitor is a serial monitor:
// arduino_monitor --port <device> [--baud 115200] [--timestamps] [--log <file>] [--reset] [--wait <duration>]
//
// It opens the port raw 8N1 without asserting DTR/RTS (which would reset an ESP32), copies the
// device output to stdout and forwards stdin lines to the device. --reset pulses EN through RTS
// the way esptool's hard reset does.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mantasindrasius/bazel-arduino-framework/arduino/monitor"
)

func main() {
	os.Exit(run())
}

func run() int {
	portPath := flag.String("port", "", "serial device (e.g. /dev/ttyUSB0)")
	baud := flag.Int("baud", 115200, "baud rate")
	timestamps := flag.Bool("timestamps", false, "prefix each line with HH:MM:SS.mmm")
	logPath := flag.String("log", "", "also append the output to this file")
	reset := flag.Bool("reset", false, "reset the board first (pulse EN through RTS)")
	wait := flag.Duration("wait", 0, "wait up to this long for the port to appear (a board that re-enumerates after a flash)")
	flag.Parse()
	if *portPath == "" || flag.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "usage: arduino_monitor --port <device> [--baud 115200] [--timestamps] [--log <file>] [--reset] [--wait <duration>]")
		return 2
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	port, err := openWithWait(ctx, *portPath, *baud, *wait)
	if err != nil {
		fmt.Fprintln(os.Stderr, "arduino_monitor:", err)
		return 1
	}
	defer port.Close()

	opts := monitor.Options{Stdin: os.Stdin, Stdout: os.Stdout, Timestamps: *timestamps}
	if *logPath != "" {
		f, err := os.OpenFile(*logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err != nil {
			fmt.Fprintln(os.Stderr, "arduino_monitor:", err)
			return 1
		}
		defer f.Close()
		opts.Log = f
	}
	if *reset {
		if err := monitor.Reset(port); err != nil {
			fmt.Fprintln(os.Stderr, "arduino_monitor: reset:", err)
			return 1
		}
	}
	fmt.Fprintf(os.Stderr, "arduino_monitor: %s at %d baud (Ctrl-C to exit)\n", *portPath, *baud)
	if err := monitor.Run(ctx, port, opts); err != nil {
		fmt.Fprintln(os.Stderr, "arduino_monitor:", err)
		return 1
	}
	return 0
}

// openWithWait opens the port, retrying while it does not exist until wait has passed.
func openWithWait(ctx context.Context, path string, baud int, wait time.Duration) (monitor.Port, error) {
	deadline := time.Now().Add(wait)
	for {
		port, err := monitor.Open(path, baud)
		if err == nil || !errors.Is(err, fs.ErrNotExist) || !time.Now().Before(deadline) {
			return port, err
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(200 * time.Millisecond):
		}
	}
}
