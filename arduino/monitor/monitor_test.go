package monitor

import (
	"bytes"
	"context"
	"io"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakePort is a Port fed from a channel of chunks: a closed channel is the device going away.
type fakePort struct {
	in chan []byte

	mu    sync.Mutex
	wrote bytes.Buffer
	lines []string // "dtr=<b> rts=<b>" per SetLines
}

func newFakePort() *fakePort { return &fakePort{in: make(chan []byte, 16)} }

func (f *fakePort) Read(b []byte) (int, error) {
	select {
	case chunk, ok := <-f.in:
		if !ok {
			return 0, io.EOF
		}
		return copy(b, chunk), nil
	case <-time.After(10 * time.Millisecond):
		return 0, nil
	}
}

func (f *fakePort) Write(b []byte) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.wrote.Write(b)
}

func (f *fakePort) written() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.wrote.String()
}

func (f *fakePort) SetLines(dtr, rts bool) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lines = append(f.lines, lineState(dtr, rts))
	return nil
}

func (f *fakePort) Close() error { return nil }

func lineState(dtr, rts bool) string {
	s := "dtr="
	if dtr {
		s += "1"
	} else {
		s += "0"
	}
	s += " rts="
	if rts {
		s += "1"
	} else {
		s += "0"
	}
	return s
}

// fixedClock returns the given times in turn (the last one repeats).
func fixedClock(times ...time.Time) func() time.Time {
	i := 0
	return func() time.Time {
		t := times[i]
		if i < len(times)-1 {
			i++
		}
		return t
	}
}

func at(h, m, s, ms int) time.Time {
	return time.Date(2026, 1, 2, h, m, s, ms*int(time.Millisecond), time.UTC)
}

func TestTimestampWriterPrefixesEachLine(t *testing.T) {
	var out bytes.Buffer
	w := NewTimestampWriter(&out, fixedClock(at(1, 2, 3, 4), at(10, 20, 30, 456)))

	io.WriteString(w, "boot\r\nready\n")

	want := "01:02:03.004 boot\r\n" + "10:20:30.456 ready\n"
	if out.String() != want {
		t.Fatalf("got %q, want %q", out.String(), want)
	}
}

func TestTimestampWriterJoinsALineSplitAcrossWrites(t *testing.T) {
	var out bytes.Buffer
	w := NewTimestampWriter(&out, fixedClock(at(0, 0, 1, 0), at(0, 0, 2, 0), at(0, 0, 3, 0)))

	io.WriteString(w, "he")    // the first byte stamps the line
	io.WriteString(w, "llo\n") // the rest does not
	io.WriteString(w, "next")  // a partial line shows at once, stamped

	want := "00:00:01.000 hello\n" + "00:00:02.000 next"
	if out.String() != want {
		t.Fatalf("got %q, want %q", out.String(), want)
	}
}

func TestTimestampWriterKeepsEmptyLines(t *testing.T) {
	var out bytes.Buffer
	w := NewTimestampWriter(&out, fixedClock(at(0, 0, 0, 1)))

	io.WriteString(w, "\n\nx\n")

	want := "00:00:00.001 \n00:00:00.001 \n00:00:00.001 x\n"
	if out.String() != want {
		t.Fatalf("got %q, want %q", out.String(), want)
	}
}

func TestTimestampWriterReportsTheInputLength(t *testing.T) {
	w := NewTimestampWriter(io.Discard, nil)
	if n, err := w.Write([]byte("abc\ndef")); n != 7 || err != nil {
		t.Fatalf("Write = %d, %v; want 7, nil", n, err)
	}
}

func TestRunCopiesOutputUntilThePortCloses(t *testing.T) {
	port := newFakePort()
	port.in <- []byte("hello ")
	port.in <- []byte("world\n")
	close(port.in)
	var out bytes.Buffer

	err := Run(context.Background(), port, Options{Stdout: &out})

	if err != nil || out.String() != "hello world\n" {
		t.Fatalf("Run = %v, output %q", err, out.String())
	}
}

func TestRunTimestampsAndLogsTheSameBytes(t *testing.T) {
	port := newFakePort()
	port.in <- []byte("a\nb\n")
	close(port.in)
	var out, log bytes.Buffer

	err := Run(context.Background(), port, Options{
		Stdout: &out, Log: &log, Timestamps: true,
		Now: fixedClock(at(9, 8, 7, 6), at(9, 8, 7, 7)),
	})

	want := "09:08:07.006 a\n09:08:07.007 b\n"
	if err != nil || out.String() != want || log.String() != want {
		t.Fatalf("Run = %v, stdout %q, log %q; want both %q", err, out.String(), log.String(), want)
	}
}

func TestRunLogHasNoTimestampsWhenNotAsked(t *testing.T) {
	port := newFakePort()
	port.in <- []byte("plain\n")
	close(port.in)
	var out, log bytes.Buffer

	Run(context.Background(), port, Options{Stdout: &out, Log: &log})

	if log.String() != "plain\n" {
		t.Fatalf("log = %q", log.String())
	}
}

func TestRunEndsCleanlyOnCancel(t *testing.T) {
	port := newFakePort()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- Run(ctx, port, Options{Stdout: io.Discard}) }()

	cancel()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run = %v, want nil", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not return after the context was cancelled")
	}
}

func TestRunForwardsStdinLinesToTheDevice(t *testing.T) {
	port := newFakePort()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go Run(ctx, port, Options{Stdout: io.Discard, Stdin: strings.NewReader("one\ntwo")})

	deadline := time.Now().Add(5 * time.Second)
	for port.written() != "one\ntwo\n" && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if got := port.written(); got != "one\ntwo\n" {
		t.Fatalf("device got %q, want %q", got, "one\ntwo\n")
	}
}

func TestRunKeepsMonitoringAfterStdinEnds(t *testing.T) {
	port := newFakePort()
	var out bytes.Buffer
	done := make(chan error, 1)
	go func() {
		done <- Run(context.Background(), port, Options{Stdout: &out, Stdin: strings.NewReader("")})
	}()

	time.Sleep(50 * time.Millisecond) // stdin hit EOF by now
	port.in <- []byte("still here\n")
	close(port.in)

	if err := <-done; err != nil || out.String() != "still here\n" {
		t.Fatalf("Run = %v, output %q", err, out.String())
	}
}

func TestResetPulsesENThroughRTSLikeEsptool(t *testing.T) {
	port := newFakePort()

	if err := Reset(port); err != nil {
		t.Fatal(err)
	}

	want := []string{"dtr=0 rts=1", "dtr=0 rts=0"}
	if strings.Join(port.lines, ",") != strings.Join(want, ",") {
		t.Fatalf("line sequence %v, want %v", port.lines, want)
	}
}

func TestRunNeverTouchesTheControlLines(t *testing.T) {
	port := newFakePort()
	port.in <- []byte("x\n")
	close(port.in)

	Run(context.Background(), port, Options{Stdout: io.Discard})

	if len(port.lines) != 0 {
		t.Fatalf("Run drove the control lines: %v", port.lines)
	}
}
