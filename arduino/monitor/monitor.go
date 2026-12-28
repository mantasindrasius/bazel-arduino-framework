// Package monitor is a serial monitor for Arduino boards: it copies what the device prints to
// stdout (optionally timestamped per line, optionally appended to a log file) and forwards stdin
// lines to the device.
//
// The port is opened raw 8N1 and, unlike a terminal program, without driving DTR/RTS: on ESP32
// boards those two lines are wired to EN (reset) and IO0 (boot mode), so asserting them resets
// the board. A reset is explicit — see Reset.
package monitor

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"sync"
	"time"
)

// Port is an open serial port.
//
// Read may return (0, nil) when nothing arrived within the port's short read timeout; Run uses
// those wakeups to notice a cancelled context. A Read error (or io.EOF) means the device is gone.
type Port interface {
	io.ReadWriteCloser
	// SetLines sets the DTR and RTS modem-control lines (true = asserted).
	SetLines(dtr, rts bool) error
}

// TimestampFormat is the layout of the per-line timestamp prefix: HH:MM:SS.mmm.
const TimestampFormat = "15:04:05.000"

// Options configure Run.
type Options struct {
	// Stdin supplies the lines forwarded to the device; nil forwards nothing.
	Stdin io.Reader
	// Stdout receives the device output.
	Stdout io.Writer
	// Log, when set, receives the same bytes as Stdout (timestamps included).
	Log io.Writer
	// Timestamps prefixes every output line with the time its first byte arrived.
	Timestamps bool
	// Now is the clock for the timestamps; nil is time.Now.
	Now func() time.Time
}

// Run monitors the port until the context ends or the device closes the port (a read error). A
// cancelled context and a closed port both end it with a nil error; any other failure is returned.
func Run(ctx context.Context, port Port, opts Options) error {
	out := opts.Stdout
	if out == nil {
		out = io.Discard
	}
	if opts.Log != nil {
		out = io.MultiWriter(out, opts.Log)
	}
	if opts.Timestamps {
		out = NewTimestampWriter(out, opts.Now)
	}
	if opts.Stdin != nil {
		go forwardLines(opts.Stdin, port)
	}
	buf := make([]byte, 4096)
	for ctx.Err() == nil {
		n, err := port.Read(buf)
		if n > 0 {
			if _, werr := out.Write(buf[:n]); werr != nil {
				return fmt.Errorf("writing device output: %w", werr)
			}
		}
		if err != nil {
			if errors.Is(err, io.EOF) || isPortGone(err) {
				return nil
			}
			return fmt.Errorf("reading the port: %w", err)
		}
	}
	return nil
}

// forwardLines sends each stdin line to the device, terminated by "\n". It stops at stdin's end
// (the monitor goes on), or when the device write fails (the read side reports that).
func forwardLines(stdin io.Reader, port io.Writer) {
	sc := bufio.NewScanner(stdin)
	for sc.Scan() {
		if _, err := port.Write(append(sc.Bytes(), '\n')); err != nil {
			return
		}
	}
}

// Reset pulses EN through RTS the way esptool's hard reset does: IO0 released (DTR off), EN held
// low (RTS on) for 100 ms, then released, so the chip boots its application.
func Reset(port Port) error {
	if err := port.SetLines(false, true); err != nil {
		return err
	}
	time.Sleep(100 * time.Millisecond)
	return port.SetLines(false, false)
}

// TimestampWriter prefixes each line of what it is given with the time its first byte arrived,
// so a partial line (a prompt) shows at once and gets its prefix only once.
type TimestampWriter struct {
	mu          sync.Mutex
	w           io.Writer
	now         func() time.Time
	atLineStart bool
}

// NewTimestampWriter wraps w; now nil is time.Now.
func NewTimestampWriter(w io.Writer, now func() time.Time) *TimestampWriter {
	if now == nil {
		now = time.Now
	}
	return &TimestampWriter{w: w, now: now, atLineStart: true}
}

// Write frames p into lines on '\n' and writes them with their prefixes to the wrapped writer.
func (t *TimestampWriter) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	var out []byte
	for i := 0; i < len(p); {
		if t.atLineStart {
			out = append(out, t.now().Format(TimestampFormat)...)
			out = append(out, ' ')
			t.atLineStart = false
		}
		end := len(p)
		for j := i; j < len(p); j++ {
			if p[j] == '\n' {
				end = j + 1
				t.atLineStart = true
				break
			}
		}
		out = append(out, p[i:end]...)
		i = end
	}
	if _, err := t.w.Write(out); err != nil {
		return 0, err
	}
	return len(p), nil
}
