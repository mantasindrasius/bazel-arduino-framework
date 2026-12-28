package private

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// fakes writes a fake arduino_touch (prints upload port, or fails) and a fake esptool (records
// its arguments one per line) and returns their paths and the file the esptool writes.
func fakes(t *testing.T, touchBody string) (touch, esptool, record string) {
	t.Helper()
	dir := t.TempDir()
	record = filepath.Join(dir, "esptool.args")
	touch = filepath.Join(dir, "touch")
	esptool = filepath.Join(dir, "esptool")
	write := func(path, body string) {
		if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write(touch, touchBody)
	write(esptool, `for a in "$@"; do echo "$a" >> "`+record+`"; done`)
	return
}

func runner(t *testing.T, touch, esptool string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command("sh", append([]string{"touch_upload.sh", touch, esptool, "esp32s2", "0x0", "image.bin"}, args...)...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func TestUploadsOnThePortTheTouchFound(t *testing.T) {
	touch, esptool, record := fakes(t, `echo "touch $*" >&2; echo /dev/cu.usbmodem1101`)
	out, err := runner(t, touch, esptool, "--port", "/dev/cu.usbmodem01", "--baud", "460800")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	raw, _ := os.ReadFile(record)
	got := strings.Fields(string(raw))
	want := []string{"--chip", "esp32s2", "--port", "/dev/cu.usbmodem01", "--baud", "460800", "--port", "/dev/cu.usbmodem1101", "--before", "no-reset", "write-flash", "0x0", "image.bin"}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("esptool got\n  %v\nwant\n  %v", got, want)
	}
	if !strings.Contains(out, "touch --port /dev/cu.usbmodem01") {
		t.Fatalf("the touch tool got the caller's port: %s", out)
	}
}

func TestAcceptsPortEqualsForm(t *testing.T) {
	touch, esptool, record := fakes(t, `case "$2" in /dev/cu.x) echo /dev/cu.y ;; *) exit 9 ;; esac`)
	if out, err := runner(t, touch, esptool, "--port=/dev/cu.x"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	raw, _ := os.ReadFile(record)
	if !strings.Contains(string(raw), "--port\n/dev/cu.y\n--before\nno-reset\nwrite-flash") {
		t.Fatalf("esptool args: %s", raw)
	}
}

func TestStopsBeforeEsptoolWhenTheTouchFails(t *testing.T) {
	touch, esptool, record := fakes(t, `echo "arduino_touch: no new serial device" >&2; exit 1`)
	out, err := runner(t, touch, esptool, "--port", "/dev/cu.usbmodem01")
	if err == nil {
		t.Fatalf("succeeded: %s", out)
	}
	if _, statErr := os.Stat(record); statErr == nil {
		t.Fatal("esptool ran after a failed touch")
	}
	if !strings.Contains(out, "no new serial device") {
		t.Fatalf("the touch's message is lost: %s", out)
	}
}

func TestRequiresAPort(t *testing.T) {
	touch, esptool, record := fakes(t, `echo /dev/x`)
	out, err := runner(t, touch, esptool, "--baud", "115200")
	ee, ok := err.(*exec.ExitError)
	if !ok || ee.ExitCode() != 2 || !strings.Contains(out, "--port") {
		t.Fatalf("err=%v out=%s", err, out)
	}
	if _, statErr := os.Stat(record); statErr == nil {
		t.Fatal("esptool ran without a port")
	}
}
