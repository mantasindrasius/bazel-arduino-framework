//go:build darwin || linux

package monitor

import (
	"errors"
	"fmt"
	"syscall"
	"unsafe"
)

// serialPort is a termios serial port on a plain file descriptor. Reads use VMIN=0/VTIME=1, so a
// Read returns after at most 100 ms: that is how Run notices a cancelled context without relying
// on closing a descriptor another goroutine is blocked on.
type serialPort struct{ fd int }

// Open opens path raw 8N1 at baud. It does not drive DTR/RTS beyond releasing them (the kernel
// raises both when a tty opens; both released is the idle state of the ESP32 auto-reset circuit)
// and clears HUPCL, so closing the port does not toggle them either.
func Open(path string, baud int) (Port, error) {
	fd, err := syscall.Open(path, syscall.O_RDWR|syscall.O_NOCTTY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	p := &serialPort{fd: fd}
	if err := p.configure(baud); err != nil {
		syscall.Close(fd)
		return nil, fmt.Errorf("configuring %s: %w", path, err)
	}
	// Back to blocking mode: the read timeout comes from VTIME.
	if err := syscall.SetNonblock(fd, false); err != nil {
		syscall.Close(fd)
		return nil, err
	}
	// Best effort: not every tty (a pty) has modem-control lines.
	_ = p.SetLines(false, false)
	return p, nil
}

func ioctl(fd int, req uintptr, arg unsafe.Pointer) error {
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), req, uintptr(arg)); errno != 0 {
		return errno
	}
	return nil
}

func (p *serialPort) configure(baud int) error {
	var t syscall.Termios
	if err := ioctl(p.fd, getTermios, unsafe.Pointer(&t)); err != nil {
		return err
	}
	// cfmakeraw, 8N1, receiver on, no modem-control hangup, no hardware flow control.
	t.Iflag &^= syscall.IGNBRK | syscall.BRKINT | syscall.PARMRK | syscall.ISTRIP | syscall.INLCR | syscall.IGNCR | syscall.ICRNL | syscall.IXON | syscall.IXOFF | syscall.IXANY
	t.Oflag &^= syscall.OPOST
	t.Lflag &^= syscall.ECHO | syscall.ECHONL | syscall.ICANON | syscall.ISIG | syscall.IEXTEN
	t.Cflag &^= syscall.CSIZE | syscall.PARENB | syscall.CSTOPB | syscall.HUPCL
	t.Cflag |= syscall.CS8 | syscall.CREAD | syscall.CLOCAL
	t.Cc[syscall.VMIN] = 0
	t.Cc[syscall.VTIME] = 1
	if err := setSpeed(&t, baud); err != nil {
		return err
	}
	return ioctl(p.fd, setTermios, unsafe.Pointer(&t))
}

func (p *serialPort) Read(b []byte) (int, error) {
	for {
		n, err := syscall.Read(p.fd, b)
		switch err {
		case syscall.EINTR:
			continue
		case syscall.EAGAIN:
			return 0, nil
		}
		if n < 0 {
			n = 0
		}
		return n, err
	}
}

func (p *serialPort) Write(b []byte) (int, error) {
	written := 0
	for written < len(b) {
		n, err := syscall.Write(p.fd, b[written:])
		if err == syscall.EINTR || err == syscall.EAGAIN {
			continue
		}
		if err != nil {
			return written, err
		}
		written += n
	}
	return written, nil
}

func (p *serialPort) Close() error { return syscall.Close(p.fd) }

func (p *serialPort) SetLines(dtr, rts bool) error {
	var set, clear int
	for _, l := range []struct {
		on   bool
		line int
	}{{dtr, syscall.TIOCM_DTR}, {rts, syscall.TIOCM_RTS}} {
		if l.on {
			set |= l.line
		} else {
			clear |= l.line
		}
	}
	if clear != 0 {
		if err := ioctl(p.fd, syscall.TIOCMBIC, unsafe.Pointer(&clear)); err != nil {
			return err
		}
	}
	if set != 0 {
		return ioctl(p.fd, syscall.TIOCMBIS, unsafe.Pointer(&set))
	}
	return nil
}

// isPortGone reports the errors a vanished device (an unplugged USB adapter) gives a read.
func isPortGone(err error) bool {
	return errors.Is(err, syscall.EIO) || errors.Is(err, syscall.ENXIO) || errors.Is(err, syscall.ENODEV)
}
