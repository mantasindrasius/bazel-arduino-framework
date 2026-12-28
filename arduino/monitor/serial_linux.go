//go:build linux

package monitor

import (
	"fmt"
	"syscall"
)

const (
	getTermios = syscall.TCGETS
	setTermios = syscall.TCSETS
	cbaud      = 0x100f // CBAUD | CBAUDEX
)

var speeds = map[int]uint32{
	1200: syscall.B1200, 2400: syscall.B2400, 4800: syscall.B4800, 9600: syscall.B9600,
	19200: syscall.B19200, 38400: syscall.B38400, 57600: syscall.B57600, 115200: syscall.B115200,
	230400: syscall.B230400, 460800: syscall.B460800, 500000: syscall.B500000,
	576000: syscall.B576000, 921600: syscall.B921600, 1000000: syscall.B1000000,
	1152000: syscall.B1152000, 1500000: syscall.B1500000, 2000000: syscall.B2000000,
	2500000: syscall.B2500000, 3000000: syscall.B3000000, 3500000: syscall.B3500000,
	4000000: syscall.B4000000,
}

func setSpeed(t *syscall.Termios, baud int) error {
	code, ok := speeds[baud]
	if !ok {
		return fmt.Errorf("unsupported baud rate %d", baud)
	}
	t.Cflag = t.Cflag&^cbaud | code
	t.Ispeed, t.Ospeed = code, code
	return nil
}
