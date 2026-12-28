//go:build darwin

package monitor

import (
	"fmt"
	"syscall"
)

const (
	getTermios = syscall.TIOCGETA
	setTermios = syscall.TIOCSETA
)

// On darwin the speed fields hold the baud rate itself.
func setSpeed(t *syscall.Termios, baud int) error {
	if baud <= 0 {
		return fmt.Errorf("invalid baud rate %d", baud)
	}
	t.Ispeed, t.Ospeed = uint64(baud), uint64(baud)
	return nil
}
