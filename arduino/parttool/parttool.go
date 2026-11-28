// Package parttool builds an ESP32 partition table binary from its CSV description, byte for
// byte as arduino-esp32's tools/gen_esp32part.py does, so firmware builds need no Python.
package parttool

import "errors"

// FromCSV parses a partition table CSV (Name, Type, SubType, Offset, Size, Flags) and returns the
// binary table: one 32-byte entry per partition (magic 0xAA 0x50, type, subtype, offset, size,
// 16-byte label, flags), an MD5 entry (0xEB 0xEB, 14 bytes 0xFF, MD5 of the entries), padded with
// 0xFF to 0xC00 bytes.
func FromCSV(csv []byte) ([]byte, error) {
	return nil, errors.New("not implemented") // TODO(pr-3): implement
}
