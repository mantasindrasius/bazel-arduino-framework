// Package parttool builds an ESP32 partition table binary from its CSV description, byte for
// byte as arduino-esp32's tools/gen_esp32part.py (v1.2, shipped with the 1.0.x cores) does, so
// firmware builds need no Python.
//
// The CSV grammar and the binary layout follow that script: each line
// "Name, Type, SubType, Offset, Size, Flags" (with k/m size suffixes, 0x-prefixed numbers,
// type/subtype keywords, empty offset = automatic placement) becomes one 32-byte entry
// (magic 0xAA 0x50, type, subtype, offset, size, 16-byte label, flags), followed by an MD5
// entry (0xEB 0xEB, 14 bytes 0xFF, MD5 of the entries) and 0xFF padding to 0xC00 bytes.
package parttool

import (
	"bytes"
	"crypto/md5"
	"encoding/binary"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

const (
	// maxPartitionLength is gen_esp32part.py's MAX_PARTITION_LENGTH: 3K of table data (96
	// entries) leaves 1K of the 4K sector for the signature.
	maxPartitionLength = 0xC00
	// partitionTableSize is gen_esp32part.py's PARTITION_TABLE_SIZE; the first offset after
	// the table, where an automatically placed partition may start.
	partitionTableSize = 0x1000
	// appAlignment and dataAlignment are gen_esp32part.py's ALIGNMENT for the two types.
	appAlignment  = 0x10000
	dataAlignment = 4

	// md5Magic is gen_esp32part.py's MD5_PARTITION_BEGIN: the two magic bytes and the 14
	// bytes of 0xFF that pad the entry's header.
	md5Magic = "\xEB\xEB\xFF\xFF\xFF\xFF\xFF\xFF\xFF\xFF\xFF\xFF\xFF\xFF\xFF\xFF"
)

// Types and their subtypes, as gen_esp32part.py's TYPES and SUBTYPES define them. The OTA
// subtypes ("ota_0".."ota_15") are 0x10 + the slot number.
const (
	typeApp  = 0x00
	typeData = 0x01
)

var subTypes = map[byte]map[string]byte{
	typeApp: {"factory": 0x00, "test": 0x20},
	typeData: {
		"ota": 0x00, "phy": 0x01, "nvs": 0x02, "coredump": 0x03, "nvs_keys": 0x04,
		"efuse": 0x05, "esphttpd": 0x80, "fat": 0x81, "spiffs": 0x82,
	},
}

var typeNames = map[string]byte{"app": typeApp, "data": typeData}

// partition is one parsed CSV line.
type partition struct {
	name      string
	typ       byte
	subtype   byte
	offset    *int64 // nil: not set, filled by placement
	size      *int64 // nil: not set, an error at verify time
	encrypted bool
	lineNo    int
}

// inputError is a parse or verification failure, reported with the CSV line number when known.
type inputError struct{ msg string }

func (e *inputError) Error() string { return e.msg }

func inputErrorf(format string, args ...any) error {
	return &inputError{msg: fmt.Sprintf(format, args...)}
}

// envVarRe matches the `$NAME` references gen_esp32part.py's expand_vars looks for after
// expanding the environment: a reference to an unset variable is an error, not an empty
// string.
var envVarRe = regexp.MustCompile(`\$([A-Za-z_][A-Za-z0-9_]*)`)

// expandVars mirrors gen_esp32part.py's expand_vars: set environment variables are expanded,
// a `\$` keeps a literal `$`, and a reference to an unset variable is an error.
func expandVars(field string) (string, error) {
	if !strings.Contains(field, "$") {
		return field, nil
	}
	expanded := strings.ReplaceAll(field, `\$`, "\x00")
	var err error
	expanded = envVarRe.ReplaceAllStringFunc(expanded, func(ref string) string {
		name := ref[1:]
		if value, ok := os.LookupEnv(name); ok {
			return value
		}
		if err == nil {
			err = inputErrorf("unknown variable '%s'", name)
		}
		return ref
	})
	if err != nil {
		return "", err
	}
	return strings.ReplaceAll(expanded, "\x00", "$"), nil
}

// parseValue is gen_esp32part.py's parse_int: a decimal/hex/octal number with k/m
// (1024/1048576) suffixes, or a keyword from the given table (case-insensitive).
func parseValue(value string, keywords map[string]byte) (int64, error) {
	for _, suffix := range []struct {
		letter string
		mult   int64
	}{{"k", 1024}, {"m", 1024 * 1024}} {
		if strings.HasSuffix(strings.ToLower(value), suffix.letter) {
			rest, err := parseValue(value[:len(value)-len(suffix.letter)], keywords)
			if err != nil {
				return 0, err
			}
			return rest * suffix.mult, nil
		}
	}
	if n, err := strconv.ParseInt(value, 0, 64); err == nil {
		return n, nil
	}
	if v, ok := keywords[strings.ToLower(value)]; ok {
		return int64(v), nil
	}
	return 0, inputErrorf("invalid field value %s", value)
}

// parseType parses the Type column: a keyword or a number; empty is an error.
func (p *partition) parseType(value string) error {
	if value == "" {
		return inputErrorf("line %d: field 'type' can't be left empty", p.lineNo)
	}
	if t, ok := typeNames[strings.ToLower(value)]; ok {
		p.typ = t
		return nil
	}
	n, err := parseValue(value, nil)
	if err != nil {
		return inputErrorf("line %d: value '%s' is not a valid partition type", p.lineNo, value)
	}
	p.typ = byte(n)
	return nil
}

// parseSubtype parses the SubType column: a keyword of this partition's type, or a number;
// empty means 0.
func (p *partition) parseSubtype(value string) error {
	if value == "" {
		p.subtype = 0
		return nil
	}
	if keywords := subTypes[p.typ]; keywords != nil {
		if sub, ok := keywords[strings.ToLower(value)]; ok {
			p.subtype = sub
			return nil
		}
		if strings.HasPrefix(value, "ota_") {
			if slot, err := strconv.Atoi(value[len("ota_"):]); err == nil && slot >= 0 && slot < 16 {
				p.subtype = 0x10 + byte(slot)
				return nil
			}
		}
	}
	n, err := parseValue(value, nil)
	if err != nil {
		return inputErrorf("line %d: value '%s' is not a valid subtype for type 0x%02x", p.lineNo, value, p.typ)
	}
	p.subtype = byte(n)
	return nil
}

// verify is gen_esp32part.py's PartitionDefinition.verify: the offset is set and aligned,
// the size is set.
func (p *partition) verify() error {
	if p.offset == nil {
		return inputErrorf("line %d: partition %s invalid: offset field is not set", p.lineNo, p.name)
	}
	align := int64(dataAlignment)
	if p.typ == typeApp {
		align = appAlignment
	}
	if *p.offset%align != 0 {
		return inputErrorf("line %d: partition %s invalid: offset 0x%x is not aligned to 0x%x", p.lineNo, p.name, *p.offset, align)
	}
	if p.size == nil {
		return inputErrorf("line %d: partition %s invalid: size field can't be empty", p.lineNo, p.name)
	}
	return nil
}

// encode is gen_esp32part.py's to_binary: the 32-byte little-endian entry with the
// null-padded 16-byte label.
func (p *partition) encode() ([]byte, error) {
	if len(p.name) > 16 {
		return nil, inputErrorf("line %d: partition name %q is longer than 16 bytes", p.lineNo, p.name)
	}
	entry := make([]byte, 32)
	entry[0] = 0xAA // gen_esp32part.py's MAGIC_BYTES, a raw byte pair: 0xAA then 0x50
	entry[1] = 0x50
	entry[2] = p.typ
	entry[3] = p.subtype
	binary.LittleEndian.PutUint32(entry[4:], uint32(*p.offset))
	binary.LittleEndian.PutUint32(entry[8:], uint32(*p.size))
	copy(entry[12:], p.name)
	flags := uint32(0)
	if p.encrypted {
		flags = 1
	}
	binary.LittleEndian.PutUint32(entry[28:], flags)
	return entry, nil
}

// parseTable parses the CSV into its partitions and applies gen_esp32part.py's fix-up pass:
// automatic offsets (app partitions aligned to 0x10000, the rest to 4) and negative sizes
// (fill up to the negative value, measured from 0).
func parseTable(csv []byte) ([]*partition, error) {
	var partitions []*partition
	for lineNo, raw := range strings.Split(string(csv), "\n") {
		line, err := expandVars(strings.TrimSpace(raw))
		if err != nil {
			return nil, err
		}
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		p := &partition{lineNo: lineNo + 1}
		// gen_esp32part.py appends ",,,," so trailing empty fields are defaults.
		fields := strings.Split(line+",,,,", ",")
		for i := range fields {
			fields[i] = strings.TrimSpace(fields[i])
		}
		p.name = fields[0]
		if err := p.parseType(fields[1]); err != nil {
			return nil, err
		}
		if err := p.parseSubtype(fields[2]); err != nil {
			return nil, err
		}
		if fields[3] != "" {
			offset, err := parseValue(fields[3], nil)
			if err != nil {
				return nil, inputErrorf("line %d: offset field: %v", p.lineNo, err)
			}
			p.offset = &offset
		}
		sizeStr := fields[4]
		if sizeStr == "" {
			return nil, inputErrorf("line %d: size field can't be empty", p.lineNo)
		}
		size, err := parseValue(sizeStr, nil)
		if err != nil {
			return nil, inputErrorf("line %d: size field: %v", p.lineNo, err)
		}
		p.size = &size
		for _, flag := range strings.Split(fields[5], ":") {
			switch flag {
			case "encrypted":
				p.encrypted = true
			case "":
			default:
				return nil, inputErrorf("line %d: CSV flag column contains unknown flag '%s'", p.lineNo, flag)
			}
		}
		partitions = append(partitions, p)
	}

	// fix up missing offsets & negative sizes, exactly as gen_esp32part.py does.
	lastEnd := int64(partitionTableSize)
	for i, p := range partitions {
		if p.offset != nil && *p.offset < lastEnd {
			if i == 0 {
				return nil, inputErrorf("CSV error: first partition offset 0x%x overlaps end of partition table 0x%x", *p.offset, lastEnd)
			}
			return nil, inputErrorf("CSV error: partitions overlap; partition at line %d sets offset 0x%x, previous partition ends 0x%x", p.lineNo, *p.offset, lastEnd)
		}
		if p.offset == nil {
			padTo := int64(4)
			if p.typ == typeApp {
				padTo = appAlignment
			}
			if lastEnd%padTo != 0 {
				lastEnd += padTo - lastEnd%padTo
			}
			offset := lastEnd
			p.offset = &offset
		}
		if *p.size < 0 {
			filled := -*p.size - *p.offset
			p.size = &filled
		}
		lastEnd = *p.offset + *p.size
	}
	return partitions, nil
}

// verifyTable is gen_esp32part.py's PartitionTable.verify: unique names, no partition below
// the end of the table, no overlaps (checked in offset order).
func verifyTable(partitions []*partition) error {
	seen := map[string]bool{}
	for _, p := range partitions {
		if err := p.verify(); err != nil {
			return err
		}
		if seen[p.name] {
			return inputErrorf("partition names must be unique: %q appears twice", p.name)
		}
		seen[p.name] = true
		if *p.offset < partitionTableSize {
			return inputErrorf("line %d: partition offset 0x%x is below 0x%x", p.lineNo, *p.offset, partitionTableSize)
		}
	}
	byOffset := append([]*partition(nil), partitions...)
	sort.Slice(byOffset, func(i, j int) bool { return *byOffset[i].offset < *byOffset[j].offset })
	for i := 1; i < len(byOffset); i++ {
		prev, cur := byOffset[i-1], byOffset[i]
		if *cur.offset < *prev.offset+*prev.size {
			return inputErrorf("partition at 0x%x overlaps 0x%x-0x%x", *cur.offset, *prev.offset, *prev.offset+*prev.size-1)
		}
	}
	return nil
}

// FromCSV parses a partition table CSV (Name, Type, SubType, Offset, Size, Flags) and returns
// the binary table: one 32-byte entry per partition, an MD5 entry (0xEB 0xEB, 14 bytes 0xFF,
// MD5 of the entries), padded with 0xFF to 0xC00 bytes.
func FromCSV(csv []byte) ([]byte, error) {
	partitions, err := parseTable(csv)
	if err != nil {
		return nil, err
	}
	if err := verifyTable(partitions); err != nil {
		return nil, err
	}
	table := make([]byte, 0, maxPartitionLength)
	md5 := md5.New()
	for _, p := range partitions {
		entry, err := p.encode()
		if err != nil {
			return nil, err
		}
		table = append(table, entry...)
		md5.Write(entry)
	}
	table = append(table, []byte(md5Magic)...)
	table = append(table, md5.Sum(nil)...)
	if len(table) >= maxPartitionLength {
		return nil, inputErrorf("binary partition table length (%d) longer than max %d", len(table), maxPartitionLength)
	}
	table = append(table, bytes.Repeat([]byte{0xFF}, maxPartitionLength-len(table))...)
	return table, nil
}
