package monitor

import (
	"context"
	"fmt"
	"path/filepath"
	"sort"
	"time"
)

// TouchBaud is the line coding that makes a native-USB Arduino core reboot into the ROM
// bootloader (the arduino-esp32 CDC code restarts into it when the host sets 1200 bps).
const TouchBaud = 1200

// Touch opens the port at 1200 baud (Open leaves DTR and RTS low), then closes it.
func Touch(path string) error {
	port, err := Open(path, TouchBaud)
	if err != nil {
		return err
	}
	// Open leaves DTR/RTS low (best effort: a pty has no modem lines).
	return port.Close()
}

// PickUploadPort decides which serial device esptool should use after a touch of port.
//
// before is the candidate devices that existed before the touch, now the candidates that exist
// at this poll, and gone whether port has been seen missing since the touch. It returns
// (chosen, true, nil) when an upload port is settled, ("", false, nil) while it is still too
// early to tell, and an error when several new devices appeared (the choice would be a guess).
// The port that vanished and came back under the same name is the upload port; otherwise it is
// the single new device that was not there before.
func PickUploadPort(port string, before, now []string, gone bool) (string, bool, error) {
	if contains(now, port) {
		if gone {
			return port, true, nil
		}
		return "", false, nil
	}
	var fresh []string
	for _, d := range now {
		if !contains(before, d) {
			fresh = append(fresh, d)
		}
	}
	sort.Strings(fresh)
	switch len(fresh) {
	case 0:
		return "", false, nil
	case 1:
		return fresh[0], true, nil
	}
	return "", false, fmt.Errorf("%d new serial devices appeared after the touch (%v): cannot tell which one is the board", len(fresh), fresh)
}

// WaitUploadPort polls the devices matching glob until PickUploadPort settles or wait passes.
// A timeout is an error naming what was seen.
func WaitUploadPort(ctx context.Context, port, glob string, before []string, wait, interval time.Duration) (string, error) {
	deadline := time.Now().Add(wait)
	gone := false
	for {
		now, err := filepath.Glob(glob)
		if err != nil {
			return "", err
		}
		if !contains(now, port) {
			gone = true
		}
		chosen, ok, err := PickUploadPort(port, before, now, gone)
		if err != nil || ok {
			return chosen, err
		}
		if !time.Now().Before(deadline) {
			if gone {
				return "", fmt.Errorf("%s vanished after the touch but no new serial device matching %s appeared within %s", port, glob, wait)
			}
			return "", fmt.Errorf("%s did not re-enumerate within %s after the touch (the board did not enter its bootloader)", port, wait)
		}
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(interval):
		}
	}
}

func contains(list []string, s string) bool {
	for _, e := range list {
		if e == s {
			return true
		}
	}
	return false
}
