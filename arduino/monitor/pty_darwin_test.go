package monitor

import (
	"bytes"
	"os"
	"syscall"
	"testing"
	"unsafe"
)

// openPty returns the master end of a new pty and its slave's path.
func openPty(t *testing.T) (*os.File, string) {
	t.Helper()
	master, err := os.OpenFile("/dev/ptmx", os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		t.Skipf("no pty available: %v", err)
	}
	fd := int(master.Fd())
	if err := ioctl(fd, 0x20007454, nil); err != nil { // TIOCPTYGRANT
		t.Fatal(err)
	}
	if err := ioctl(fd, 0x20007452, nil); err != nil { // TIOCPTYUNLK
		t.Fatal(err)
	}
	var name [128]byte
	if err := ioctl(fd, 0x40807453, unsafe.Pointer(&name[0])); err != nil { // TIOCPTYGNAME
		t.Fatal(err)
	}
	return master, string(name[:bytes.IndexByte(name[:], 0)])
}
