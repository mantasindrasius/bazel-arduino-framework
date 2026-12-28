//go:build !darwin && !linux

package monitor

import "errors"

// Open is not supported on this platform (darwin and linux only).
func Open(path string, baud int) (Port, error) {
	return nil, errors.New("serial ports are supported on darwin and linux only")
}

func isPortGone(error) bool { return false }
