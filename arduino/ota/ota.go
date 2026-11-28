// Package ota uploads an app image to an ESP32/ESP8266 running ArduinoOTA, speaking the same
// protocol as arduino-esp32's tools/espota.py, so OTA needs no Python.
//
// Protocol (espota.py): the host listens on a TCP port, then sends a UDP invitation
// "<command> <tcp port> <size> <md5 hex>\n" to the device (default port 3232; command 0 = flash,
// 100 = spiffs). The device answers "OK", or "AUTH <nonce>" when it has a password; the host then
// sends "200 <cnonce> <md5(md5(password):nonce:cnonce)>\n" with
// cnonce = md5(filename + size + filemd5 + deviceIP) and expects "OK". The device connects to the
// host's TCP port; the host sends the image in 1024-byte chunks and reads a short reply after each
// (the device writes the bytes it has received); the upload succeeded when a reply contains "OK".
package ota

import (
	"context"
	"errors"
	"time"
)

// Options for one upload.
type Options struct {
	Host      string        // device address
	Port      int           // device UDP port; 0 means 3232
	Password  string        // empty: no authentication
	File      string        // app image (.bin)
	LocalAddr string        // address the device connects back to; empty: chosen by the OS
	LocalPort int           // TCP port to listen on; 0: chosen by the OS
	Spiffs    bool          // upload a SPIFFS image (command 100) instead of firmware (0)
	Timeout   time.Duration // per step; 0 means 10s
}

// Upload sends opts.File to the device and returns when it has confirmed it.
func Upload(ctx context.Context, opts Options) error {
	return errors.New("not implemented") // TODO(pr-3): implement the espota protocol
}
