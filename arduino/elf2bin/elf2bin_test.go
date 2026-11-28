package elf2bin

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

// minimalElf builds a 32-bit little-endian ELF with one real section, .irom0.text, loaded at
// addr — enough for the assembler to read the IROM load address from.
func minimalElf(t *testing.T, addr uint32) string {
	t.Helper()
	irom := []byte("irom0.text code bytes....")
	shstrtab := []byte("\x00.irom0.text\x00.shstrtab\x00")

	const ehsize = 52 // ELF32 header
	const shentsize = 40
	header := make([]byte, ehsize)
	header[0], header[1], header[2], header[3] = 0x7F, 'E', 'L', 'F'
	header[4] = 1 // ELFCLASS32
	header[5] = 1 // little-endian
	header[6] = 1 // EV_CURRENT
	binary.LittleEndian.PutUint16(header[16:], 2)   // ET_EXEC
	binary.LittleEndian.PutUint16(header[18:], 94)  // EM_XTENA
	binary.LittleEndian.PutUint32(header[20:], 1)   // e_version
	binary.LittleEndian.PutUint32(header[24:], 0x40001090) // e_entry
	binary.LittleEndian.PutUint16(header[40:], ehsize)
	binary.LittleEndian.PutUint16(header[46:], shentsize)

	shoff := ehsize + len(irom) + len(shstrtab)
	binary.LittleEndian.PutUint32(header[32:], uint32(shoff))
	binary.LittleEndian.PutUint16(header[48:], 3) // e_shnum
	binary.LittleEndian.PutUint16(header[50:], 2) // e_shstrndx

	var sections bytes.Buffer
	sections.Write(irom)
	sections.Write(shstrtab)

	sh := func(nameOff, typ uint32, offset, size, addr uint32) []byte {
		var h [40]byte
		binary.LittleEndian.PutUint32(h[0:], nameOff)
		binary.LittleEndian.PutUint32(h[4:], typ)
		binary.LittleEndian.PutUint32(h[12:], addr)
		binary.LittleEndian.PutUint32(h[16:], offset)
		binary.LittleEndian.PutUint32(h[20:], size)
		return h[:]
	}
	sections.Write(sh(0, 0, 0, 0, 0))                        // the NULL section
	sections.Write(sh(1, 1, ehsize, uint32(len(irom)), addr)) // .irom0.text, PROGBITS
	sections.Write(sh(13, 3, uint32(ehsize+len(irom)), uint32(len(shstrtab)), 0)) // .shstrtab

	elf := append(header, sections.Bytes()...)
	path := filepath.Join(t.TempDir(), "sketch.elf")
	if err := os.WriteFile(path, elf, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// v1Image builds a version-1 image the way esptool's elf2image writes one: header, segment
// headers and data, then the checksum byte.
func v1Image(mode, sizeFreq, entry byte, segments ...[]byte) []byte {
	image := []byte{imageMagic, byte(len(segments)), mode, sizeFreq, entry, 0, 0, 0}
	checksum := byte(checksumMagic)
	for _, seg := range segments {
		var h [8]byte
		binary.LittleEndian.PutUint32(h[0:], 0x3FFE8000)
		binary.LittleEndian.PutUint32(h[4:], uint32(len(seg)))
		image = append(image, h[:]...)
		image = append(image, seg...)
		for _, b := range seg {
			checksum ^= b
		}
	}
	for (len(image)+1)%16 != 0 {
		image = append(image, 0)
	}
	return append(image, checksum)
}

func TestAssembleMatchesElf2binLayout(t *testing.T) {
	const iromAddr = 0x40201010 // an Arduino sketch's .irom0.text
	elfPath := minimalElf(t, iromAddr)
	offset, err := IromFlashOffset(elfPath)
	if err != nil {
		t.Fatalf("IromFlashOffset: %v", err)
	}
	if offset != 0x1010 {
		t.Fatalf("IromFlashOffset = 0x%x, want 0x1010", offset)
	}

	irom := []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}
	eboot := v1Image(2, 0, 0xAA, []byte("eboot text"))
	ram := v1Image(2, 0x40, 0xEE, []byte("data seg"), []byte("rodata seg"))

	out, err := assemble(eboot, ram, irom, offset)
	if err != nil {
		t.Fatalf("assemble: %v", err)
	}

	if len(out[:ebootSize]) != ebootSize {
		t.Fatalf("eboot block is %d bytes, want %d", len(out[:ebootSize]), ebootSize)
	}
	if !bytes.HasPrefix(out, eboot) {
		t.Fatal("the eboot image is not at 0x0")
	}
	for i, b := range out[len(eboot):ebootSize] {
		if b != 0xAA {
			t.Fatalf("eboot padding byte %d is 0x%02x, want 0xAA", i, b)
		}
	}

	// The app image header: the RAM image's header with one more segment (the IROM one).
	app := out[ebootSize:]
	if app[0] != imageMagic {
		t.Fatalf("no ESP image at 0x1000: magic 0x%02x", app[0])
	}
	if app[1] != 3 { // two RAM segments + the IROM segment
		t.Fatalf("segment count %d, want 3", app[1])
	}
	if !bytes.Equal(app[2:8], ram[2:8]) {
		t.Fatal("the flash parameters and entry point are not the RAM image's")
	}

	// The first segment is the IROM one: loaded at the mapping base + flash offset, so its
	// data sits at file offset 0x1000 + 8 + 8 = 0x1010.
	segAddr := binary.LittleEndian.Uint32(app[8:12])
	segSize := binary.LittleEndian.Uint32(app[12:16])
	if segAddr != iromAddr {
		t.Fatalf("IROM segment load address 0x%x, want 0x%x", segAddr, iromAddr)
	}
	if segSize != uint32(len(irom)) {
		t.Fatalf("IROM segment size %d, want %d", segSize, len(irom))
	}

	// The eboot CRC fields sit at their fixed offsets, over the IROM data's first 8 bytes,
	// exactly where elf2bin.py's add_crc writes them; the IROM data follows.
	if binary.LittleEndian.Uint32(app[16:20]) != uint32(len(out)) {
		t.Fatalf("the CRC size field at 0x1010 is not the file length")
	}
	if !bytes.Equal(app[24:24+len(irom)-8], irom[8:]) {
		t.Fatal("the IROM data is not at its load address's file offset (after the CRC fields)")
	}

	// The RAM segments follow, then the 0x00 padding and the checksum byte over all data.
	// The RAM image's own trailing padding (which is not segment data) is not copied.
	ramSpan := 8
	for s := 0; s < 2; s++ {
		ramSpan += 8 + int(binary.LittleEndian.Uint32(ram[ramSpan+4:]))
	}
	rest := app[24+len(irom)-8:]
	if !bytes.Equal(rest[:ramSpan-8], ram[8:ramSpan]) {
		t.Fatal("the RAM segments are not copied from the RAM image")
	}
	checksumPos := len(app) - 1
	if (checksumPos + 1) % 16 != 0 {
		t.Fatalf("the checksum byte is not at the end of a 16-byte block")
	}
	wantChecksum := byte(checksumMagic)
	for _, b := range irom {
		wantChecksum ^= b
	}
	pos := 8
	for s := 0; s < 2; s++ {
		size := int(binary.LittleEndian.Uint32(ram[pos+4:]))
		for _, b := range ram[pos+8 : pos+8+size] {
			wantChecksum ^= b
		}
		pos += 8 + size
	}
	if app[checksumPos] != wantChecksum {
		t.Fatalf("checksum 0x%02x, want 0x%02x", app[checksumPos], wantChecksum)
	}

	// The eboot CRC fields sit at their fixed offsets, over the IROM data's first bytes.
	size := binary.LittleEndian.Uint32(out[crcSizeOffset:])
	value := binary.LittleEndian.Uint32(out[crcValueOffset:])
	if size != uint32(len(out)) {
		t.Fatalf("CRC size field %d, want the file length %d", size, len(out))
	}
	binary.LittleEndian.PutUint32(out[crcSizeOffset:], 0)
	binary.LittleEndian.PutUint32(out[crcValueOffset:], 0)
	if crc8266(out) != value {
		t.Fatalf("CRC value 0x%08x does not match the file", value)
	}
}

func TestAssembleRejectsTooBigEboot(t *testing.T) {
	big := make([]byte, ebootSize+1)
	if _, err := assemble(big, v1Image(2, 0, 0, []byte("d")), []byte("irom"), 0x1010); err == nil {
		t.Fatal("assemble accepted an eboot image larger than its block")
	}
}

func TestIromFlashOffsetRejectsPlainElf(t *testing.T) {
	elfPath := minimalElf(t, 0x3FFE8000) // a RAM address: not a sketch ELF's IROM
	if _, err := IromFlashOffset(elfPath); err == nil {
		t.Fatal("IromFlashOffset accepted a .irom0.text below the flash mapping base")
	}
}
