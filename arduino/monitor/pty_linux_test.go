package monitor

import (
	"os"
	"strconv"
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
	var unlock int32
	if err := ioctl(int(master.Fd()), 0x40045431, unsafe.Pointer(&unlock)); err != nil { // TIOCSPTLCK
		t.Fatal(err)
	}
	var n uint32
	if err := ioctl(int(master.Fd()), 0x80045430, unsafe.Pointer(&n)); err != nil { // TIOCGPTN
		t.Fatal(err)
	}
	return master, "/dev/pts/" + strconv.Itoa(int(n))
}
