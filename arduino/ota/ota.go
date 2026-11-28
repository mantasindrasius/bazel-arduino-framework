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
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	// defaultPort is ArduinoOTA's default UDP port.
	defaultPort = 3232
	// chunkSize is the size espota.py transfers in.
	chunkSize = 1024
	// defaultTimeout is the per-step deadline when Options.Timeout is unset.
	defaultTimeout = 10 * time.Second
	// flashCommand and spiffsCommand are the invitation's command codes.
	flashCommand  = 0
	spiffsCommand = 100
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

// md5Of is the hex MD5 digest espota.py exchanges everywhere.
func md5Of(data []byte) string {
	sum := md5.Sum(data)
	return hex.EncodeToString(sum[:])
}

// device returns the device's UDP address from the options.
func deviceAddr(opts Options) (*net.UDPAddr, error) {
	port := opts.Port
	if port == 0 {
		port = defaultPort
	}
	ip := net.ParseIP(opts.Host)
	if ip == nil {
		addrs, err := net.LookupIP(opts.Host)
		if err != nil {
			return nil, fmt.Errorf("resolving device %s: %w", opts.Host, err)
		}
		if len(addrs) == 0 {
			return nil, fmt.Errorf("device %s resolves to no address", opts.Host)
		}
		ip = addrs[0]
	}
	return &net.UDPAddr{IP: ip, Port: port}, nil
}

// stepDeadline is the deadline of one protocol step: the per-step timeout, never beyond the
// context's own deadline.
func stepDeadline(ctx context.Context, timeout time.Duration) time.Time {
	deadline := time.Now().Add(timeout)
	if ctxDeadline, ok := ctx.Deadline(); ok && ctxDeadline.Before(deadline) {
		return ctxDeadline
	}
	return deadline
}

// Upload sends opts.File to the device and returns when it has confirmed it.
func Upload(ctx context.Context, opts Options) error {
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = defaultTimeout
	}
	if opts.File == "" {
		return fmt.Errorf("no image file given")
	}
	if opts.Host == "" {
		return fmt.Errorf("no device host given")
	}
	image, err := os.ReadFile(opts.File)
	if err != nil {
		return err
	}
	size := len(image)
	fileMD5 := md5Of(image)

	device, err := deviceAddr(opts)
	if err != nil {
		return err
	}

	// The TCP listener must be bound before the invitation goes out: the device connects
	// back as soon as it has answered it.
	listener, err := net.Listen("tcp", tcpListenAddr(opts))
	if err != nil {
		return fmt.Errorf("listening for the device: %w", err)
	}
	defer listener.Close()
	tcpPort := listener.Addr().(*net.TCPAddr).Port

	udp, err := net.DialUDP("udp", nil, device)
	if err != nil {
		return fmt.Errorf("reaching the device: %w", err)
	}
	defer udp.Close()

	command := flashCommand
	if opts.Spiffs {
		command = spiffsCommand
	}
	invitation := fmt.Sprintf("%d %d %d %s\n", command, tcpPort, size, fileMD5)
	udp.SetDeadline(time.Now().Add(timeout))
	if _, err := udp.Write([]byte(invitation)); err != nil {
		return fmt.Errorf("sending the invitation: %w", err)
	}
	fields, err := udpReply(udp)
	if err != nil {
		return err
	}
	switch fields[0] {
	case "OK":
	case "AUTH":
		if len(fields) != 2 {
			return fmt.Errorf("bad AUTH answer")
		}
		if err := authenticate(udp, opts, device, fields[1], image, timeout); err != nil {
			return err
		}
	default:
		return fmt.Errorf("unexpected answer to the invitation: %q", fields)
	}

	// The image goes over the TCP connection the device opened to the advertised port.
	udp.SetDeadline(time.Time{})
	if err := udp.Close(); err != nil && ctx.Err() != nil {
		return ctx.Err()
	}
	if err := ctxErr(ctx); err != nil {
		return err
	}
	conn, err := listener.Accept()
	if err != nil {
		return fmt.Errorf("the device did not connect back: %w", err)
	}
	defer conn.Close()
	conn.SetDeadline(stepDeadline(ctx, timeout).Add(timeout))
	if err := transfer(conn, image); err != nil {
		return err
	}
	final := make([]byte, 128)
	n, err := conn.Read(final)
	if err != nil && err != io.EOF {
		return fmt.Errorf("reading the device's confirmation: %w", err)
	}
	if !strings.Contains(string(final[:n]), "OK") {
		return fmt.Errorf("upload rejected by the device: %q", string(final[:n]))
	}
	return nil
}

// tcpListenAddr is the address the TCP listener binds: the options' local address and port,
// with 0 meaning "chosen by the OS".
func tcpListenAddr(opts Options) string {
	host := opts.LocalAddr
	if host == "" {
		host = "0.0.0.0"
	}
	return net.JoinHostPort(host, strconv.Itoa(opts.LocalPort))
}

// ctxErr reports the context's error once it is done, or nil while it is live.
func ctxErr(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		return nil
	}
}

// udpReply reads one UDP reply from the device and splits it into its whitespace-separated
// fields.
func udpReply(udp *net.UDPConn) ([]string, error) {
	reply := make([]byte, 128)
	n, err := udp.Read(reply)
	if err != nil {
		return nil, fmt.Errorf("no answer from the device: %w", err)
	}
	return strings.Fields(string(reply[:n])), nil
}

// authenticate answers an "AUTH <nonce>" challenge the way espota.py does: it sends
// "200 <cnonce> <md5(md5(password):nonce:cnonce)>" with
// cnonce = md5(filename + size + filemd5 + deviceIP) and expects "OK".
func authenticate(udp *net.UDPConn, opts Options, device *net.UDPAddr, nonce string, image []byte, timeout time.Duration) error {
	if opts.Password == "" {
		return fmt.Errorf("the device demands a password")
	}
	cnonce := md5Of([]byte(fmt.Sprintf("%s%d%s%s",
		filepath.Base(opts.File), len(image), md5Of(image), device.IP.String())))
	authSum := md5.Sum([]byte(md5Of([]byte(opts.Password)) + ":" + nonce + ":" + cnonce))
	udp.SetDeadline(time.Now().Add(timeout))
	if _, err := udp.Write([]byte(fmt.Sprintf("200 %s %s\n", cnonce, hex.EncodeToString(authSum[:])))); err != nil {
		return fmt.Errorf("sending the authentication: %w", err)
	}
	fields, err := udpReply(udp)
	if err != nil {
		return err
	}
	if len(fields) == 0 || fields[0] != "OK" {
		return fmt.Errorf("authentication failed: %q", fields)
	}
	return nil
}

// transfer writes the image over the established connection in chunkSize chunks, reading the
// device's byte count after each chunk but the last.
func transfer(conn net.Conn, image []byte) error {
	sent := 0
	for sent < len(image) {
		end := sent + chunkSize
		if end > len(image) {
			end = len(image)
		}
		if _, err := conn.Write(image[sent:end]); err != nil {
			return fmt.Errorf("sending the image: %w", err)
		}
		sent = end
		if sent < len(image) {
			reply := make([]byte, 64)
			n, err := conn.Read(reply)
			if err != nil {
				return fmt.Errorf("reading the device's progress: %w", err)
			}
			ack, err := strconv.Atoi(strings.TrimSpace(string(reply[:n])))
			if err != nil || ack <= 0 {
				return fmt.Errorf("unexpected device progress reply %q", string(reply[:n]))
			}
		}
	}
	return nil
}
