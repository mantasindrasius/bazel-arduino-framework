package ota

import (
	"bytes"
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
	"testing"
	"time"
)

// fakeDevice plays the ESP side of the ArduinoOTA / espota protocol on 127.0.0.1.
type fakeDevice struct {
	udp      *net.UDPConn
	password string
	nonce    string
	received chan []byte
	errs     chan error
}

func startFakeDevice(t *testing.T, password string) *fakeDevice {
	t.Helper()
	udp, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	d := &fakeDevice{udp: udp, password: password, nonce: "0123456789abcdef0123456789abcdef",
		received: make(chan []byte, 1), errs: make(chan error, 1)}
	t.Cleanup(func() { udp.Close() })
	go d.serve()
	return d
}

func (d *fakeDevice) port() int { return d.udp.LocalAddr().(*net.UDPAddr).Port }

func md5hex(s string) string { sum := md5.Sum([]byte(s)); return hex.EncodeToString(sum[:]) }

func (d *fakeDevice) fail(err error) { d.errs <- err }

func (d *fakeDevice) serve() {
	buf := make([]byte, 512)
	d.udp.SetReadDeadline(time.Now().Add(20 * time.Second))
	n, host, err := d.udp.ReadFromUDP(buf)
	if err != nil {
		d.fail(fmt.Errorf("no invitation: %w", err))
		return
	}
	// "<command> <port> <size> <md5>\n"
	fields := strings.Fields(string(buf[:n]))
	if len(fields) != 4 || fields[0] != "0" {
		d.fail(fmt.Errorf("bad invitation %q", buf[:n]))
		return
	}
	tcpPort, _ := strconv.Atoi(fields[1])
	size, _ := strconv.Atoi(fields[2])
	fileMD5 := fields[3]

	if d.password != "" {
		d.udp.WriteToUDP([]byte("AUTH "+d.nonce), host)
		n, _, err = d.udp.ReadFromUDP(buf)
		if err != nil {
			d.fail(fmt.Errorf("no auth answer: %w", err))
			return
		}
		auth := strings.Fields(string(buf[:n])) // "200 <cnonce> <result>"
		if len(auth) != 3 || auth[0] != "200" {
			d.fail(fmt.Errorf("bad auth answer %q", buf[:n]))
			return
		}
		want := md5hex(md5hex(d.password) + ":" + d.nonce + ":" + auth[1])
		if auth[2] != want {
			d.udp.WriteToUDP([]byte("Authentication Failed"), host)
			d.fail(fmt.Errorf("wrong password"))
			return
		}
	}
	d.udp.WriteToUDP([]byte("OK"), host)

	conn, err := net.DialTimeout("tcp", net.JoinHostPort(host.IP.String(), strconv.Itoa(tcpPort)), 10*time.Second)
	if err != nil {
		d.fail(fmt.Errorf("device could not connect back: %w", err))
		return
	}
	defer conn.Close()
	var got bytes.Buffer
	chunk := make([]byte, 1460)
	for got.Len() < size {
		conn.SetReadDeadline(time.Now().Add(10 * time.Second))
		n, err := conn.Read(chunk)
		if n > 0 {
			got.Write(chunk[:n])
			if got.Len() < size {
				fmt.Fprintf(conn, "%d", n) // ArduinoOTA writes the byte count of each chunk
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			d.fail(fmt.Errorf("reading image: %w", err))
			return
		}
	}
	if md5hex(got.String()) != fileMD5 {
		conn.Write([]byte("ERR md5"))
		d.fail(fmt.Errorf("md5 mismatch"))
		return
	}
	conn.Write([]byte("OK"))
	d.received <- got.Bytes()
}

func writeImage(t *testing.T, size int) (string, []byte) {
	t.Helper()
	data := make([]byte, size)
	for i := range data {
		data[i] = byte(i * 7)
	}
	path := filepath.Join(t.TempDir(), "app.bin")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return path, data
}

func upload(dev *fakeDevice, file, password string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return Upload(ctx, Options{Host: "127.0.0.1", Port: dev.port(), Password: password, File: file, LocalAddr: "127.0.0.1"})
}

func expectReceived(t *testing.T, dev *fakeDevice, want []byte) {
	t.Helper()
	select {
	case got := <-dev.received:
		if !bytes.Equal(got, want) {
			t.Fatalf("device received %d bytes, want %d (contents differ)", len(got), len(want))
		}
	case err := <-dev.errs:
		t.Fatalf("device: %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("device received nothing")
	}
}

func TestUploadWithoutPassword(t *testing.T) {
	dev := startFakeDevice(t, "")
	file, data := writeImage(t, 5000) // several 1024-byte chunks, the last one partial
	if err := upload(dev, file, ""); err != nil {
		t.Fatalf("Upload: %v", err)
	}
	expectReceived(t, dev, data)
}

func TestUploadWithPassword(t *testing.T) {
	dev := startFakeDevice(t, "s3cret")
	file, data := writeImage(t, 3000)
	if err := upload(dev, file, "s3cret"); err != nil {
		t.Fatalf("Upload: %v", err)
	}
	expectReceived(t, dev, data)
}

func TestUploadWrongPasswordFails(t *testing.T) {
	dev := startFakeDevice(t, "s3cret")
	file, _ := writeImage(t, 100)
	if err := upload(dev, file, "wrong"); err == nil {
		t.Fatal("Upload succeeded with a wrong password")
	}
}
