//go:build darwin || linux

package monitor

import (
	"bytes"
	"context"
	"io"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

// syncBuffer is a bytes.Buffer safe to read while Run writes it.
type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !ok() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// A pty stands in for the device: its master end is the board, its slave end the serial port.
func TestPortOverAPty(t *testing.T) {
	master, slavePath := openPty(t)
	defer master.Close()
	port, err := Open(slavePath, 115200)
	if err != nil {
		t.Fatal(err)
	}
	defer port.Close()
	var out, log syncBuffer
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- Run(ctx, port, Options{
			Stdout: &out, Log: &log, Timestamps: true,
			Stdin: strings.NewReader("ping\n"),
		})
	}()

	// The board prints a line: raw bytes (CRLF intact), timestamped, logged.
	master.WriteString("boot ok\r\n")
	eventually(t, "the device line", func() bool { return strings.HasSuffix(out.String(), " boot ok\r\n") })
	if out.String() != log.String() || len(out.String()) != len("HH:MM:SS.mmm boot ok\r\n") {
		t.Fatalf("stdout %q, log %q", out.String(), log.String())
	}

	// A stdin line reaches the board, raw (no echo, no CR translation).
	buf := make([]byte, 5)
	if _, err := io.ReadFull(master, buf); err != nil || string(buf) != "ping\n" {
		t.Fatalf("board got %q, %v", buf, err)
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run = %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not stop on cancel")
	}
}

func TestOpenMissingPortIsNotExist(t *testing.T) {
	_, err := Open("/nonexistent/ttyUSB-nope", 115200)
	if !os.IsNotExist(unwrapAll(err)) {
		t.Fatalf("Open = %v, want a not-exist error", err)
	}
}

func unwrapAll(err error) error {
	for {
		u, ok := err.(interface{ Unwrap() error })
		if !ok {
			return err
		}
		err = u.Unwrap()
	}
}
