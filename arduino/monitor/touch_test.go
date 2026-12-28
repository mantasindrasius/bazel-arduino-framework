package monitor

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPickUploadPort(t *testing.T) {
	const p = "/dev/cu.usbmodem01"
	tests := []struct {
		name    string
		before  []string
		now     []string
		gone    bool
		want    string
		done    bool
		wantErr string
	}{
		{"still there, not yet gone", []string{p}, []string{p}, false, "", false, ""},
		{"vanished, nothing yet", []string{p}, nil, true, "", false, ""},
		{"returns under the same name", []string{p}, []string{p}, true, p, true, ""},
		{"a new name appears", []string{p}, []string{"/dev/cu.usbmodem1101"}, true, "/dev/cu.usbmodem1101", true, ""},
		{"unrelated device is not a candidate", []string{p, "/dev/cu.usbmodem9"}, []string{"/dev/cu.usbmodem9"}, true, "", false, ""},
		{"two new candidates", []string{p}, []string{"/dev/cu.usbmodemA", "/dev/cu.usbmodemB"}, true, "", false, "2 new serial devices"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, done, err := PickUploadPort(p, tc.before, tc.now, tc.gone)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("err = %v, want containing %q", err, tc.wantErr)
				}
				return
			}
			if err != nil || got != tc.want || done != tc.done {
				t.Fatalf("got (%q, %v, %v), want (%q, %v, nil)", got, done, err, tc.want, tc.done)
			}
		})
	}
}

func fakeDevice(t *testing.T, dir, name string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// after runs fn after d, from a goroutine.
func after(d time.Duration, fn func()) { go func() { time.Sleep(d); fn() }() }

func TestWaitUploadPort(t *testing.T) {
	run := func(t *testing.T, dir string, wait time.Duration) (string, error) {
		glob := filepath.Join(dir, "usbmodem*")
		before, _ := filepath.Glob(glob)
		return WaitUploadPort(context.Background(), filepath.Join(dir, "usbmodem01"), glob, before, wait, 5*time.Millisecond)
	}

	t.Run("the port vanishes and returns under the same name", func(t *testing.T) {
		dir := t.TempDir()
		p := fakeDevice(t, dir, "usbmodem01")
		before := []string{p}
		os.Remove(p)
		after(150*time.Millisecond, func() { fakeDevice(t, dir, "usbmodem01") })
		got, err := WaitUploadPort(context.Background(), p, filepath.Join(dir, "usbmodem*"), before, time.Second, 5*time.Millisecond)
		if err != nil || got != p {
			t.Fatalf("got (%q, %v), want %q", got, err, p)
		}
	})

	t.Run("a new name appears", func(t *testing.T) {
		dir := t.TempDir()
		p := fakeDevice(t, dir, "usbmodem01")
		before := []string{p}
		os.Remove(p)
		after(30*time.Millisecond, func() { fakeDevice(t, dir, "usbmodem1101") })
		got, err := WaitUploadPort(context.Background(), p, filepath.Join(dir, "usbmodem*"), before, time.Second, 5*time.Millisecond)
		if want := filepath.Join(dir, "usbmodem1101"); err != nil || got != want {
			t.Fatalf("got (%q, %v), want %q", got, err, want)
		}
	})

	t.Run("none: the port vanishes and nothing comes", func(t *testing.T) {
		dir := t.TempDir()
		_, err := run(t, dir, 60*time.Millisecond)
		if err == nil || !strings.Contains(err.Error(), "no new serial device") {
			t.Fatalf("err = %v", err)
		}
	})

	t.Run("none: the port never vanishes", func(t *testing.T) {
		dir := t.TempDir()
		fakeDevice(t, dir, "usbmodem01")
		_, err := run(t, dir, 60*time.Millisecond)
		if err == nil || !strings.Contains(err.Error(), "did not re-enumerate") {
			t.Fatalf("err = %v", err)
		}
	})

	t.Run("two candidates", func(t *testing.T) {
		dir := t.TempDir()
		p := fakeDevice(t, dir, "usbmodem01")
		before := []string{p}
		os.Remove(p)
		fakeDevice(t, dir, "usbmodemA")
		fakeDevice(t, dir, "usbmodemB")
		_, err := WaitUploadPort(context.Background(), p, filepath.Join(dir, "usbmodem*"), before, time.Second, 5*time.Millisecond)
		if err == nil || !strings.Contains(err.Error(), "2 new serial devices") {
			t.Fatalf("err = %v", err)
		}
	})
}

func TestTouchOpensAndClosesThePort(t *testing.T) {
	master, slave := openPty(t)
	defer master.Close()
	if err := Touch(slave); err != nil {
		t.Fatal(err)
	}
	if err := Touch(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("touching a missing port succeeded")
	}
}
