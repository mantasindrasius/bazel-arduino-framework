// Package elf2bin assembles an Arduino ESP8266 firmware .bin from esptool's outputs, in the
// layout the 1.0.x/3.x cores' tools/elf2bin.py produces, so firmware builds need no Python.
//
// esptool's `elf2image --chip esp8266` (a version-1 image) does not put the flash-resident
// .irom0.text segment into the image; it writes the RAM segments' image and the IROM data as two
// files. elf2bin.py's layout is:
//
//	0x0     the eboot bootloader image (its own version-1 image), padded with 0xAA to 0x1000
//	0x1000  the app image: version-1 header whose FIRST segment is .irom0.text, loaded at
//	        0x40200000 + its flash offset (0x1010 for an Arduino sketch), followed by the RAM
//	        segments; 0x00 padding to a 16-byte boundary and the XOR checksum byte
//	4112    the length of the whole file, then 4120: the eboot CRC over it (both little-endian,
//	        written over the first 8 bytes of the IROM data, as elf2bin.py's add_crc does)
package elf2bin

import (
	"debug/elf"
	"encoding/binary"
	"fmt"
	"os"
)

// iromMapStart is the base address the ESP8266 flash cache maps the flash image at
// (esptool's ESP8266ROM.IROM_MAP_START): a segment loaded at iromMapStart + n comes from
// flash offset n.
const iromMapStart = 0x40200000

// ebootSize is the space the eboot image occupies: elf2bin.py pads it to one 4K block.
const ebootSize = 0x1000

// crcSizeOffset and crcValueOffset are elf2bin.py's crcsize_offset and crcval_offset, absolute
// positions in the final file.
const (
	crcSizeOffset  = ebootSize + 16
	crcValueOffset = crcSizeOffset + 4
)

// imageMagic is the ESP image magic byte.
const imageMagic = 0xE9

// checksumMagic is the initial checksum value (0xEF) the ESP image format XORs the segment
// data into.
const checksumMagic = 0xEF

// iromSection is the flash-resident text section of an ESP8266 Arduino sketch ELF.
const iromSection = ".irom0.text"

// IromFlashOffset returns the flash offset the ELF's .irom0.text segment is loaded from:
// its virtual address minus the base the flash cache maps the image at.
func IromFlashOffset(elfPath string) (int64, error) {
	f, err := elf.Open(elfPath)
	if err != nil {
		return 0, fmt.Errorf("reading %s: %w", elfPath, err)
	}
	defer f.Close()
	section := f.Section(iromSection)
	if section == nil {
		return 0, fmt.Errorf("%s has no %s section: not an ESP8266 Arduino sketch ELF", elfPath, iromSection)
	}
	offset := int64(section.SectionHeader.Addr) - iromMapStart
	if offset < 0 {
		return 0, fmt.Errorf("%s: %s is loaded at %#x, below the flash mapping base %#x",
			elfPath, iromSection, section.SectionHeader.Addr, iromMapStart)
	}
	return offset, nil
}

// Assemble writes the flashable image to outPath from the pieces esptool produced: the eboot
// image (a version-1 image of eboot.elf), the RAM-segments image and the IROM data of the
// sketch (esptool's two elf2image files), and the sketch ELF the IROM load address is read
// from.
func Assemble(ebootImage, ramImage, iromImage, elfPath, outPath string) error {
	offset, err := IromFlashOffset(elfPath)
	if err != nil {
		return err
	}
	eboot, err := os.ReadFile(ebootImage)
	if err != nil {
		return err
	}
	ram, err := os.ReadFile(ramImage)
	if err != nil {
		return err
	}
	irom, err := os.ReadFile(iromImage)
	if err != nil {
		return err
	}
	out, err := assemble(eboot, ram, irom, offset)
	if err != nil {
		return err
	}
	return os.WriteFile(outPath, out, 0o644)
}

// assemble is Assemble on in-memory pieces; the offsets and layout follow elf2bin.py exactly.
func assemble(eboot, ram, irom []byte, iromFlashOffset int64) ([]byte, error) {
	if len(ram) < 9 {
		return nil, fmt.Errorf("RAM image is %d bytes, too short for a version-1 image", len(ram))
	}
	if ram[0] != imageMagic {
		return nil, fmt.Errorf("RAM image does not start with the ESP image magic 0xE9")
	}
	ramSegments := int(ram[1])
	if ramSegments < 1 || ramSegments > 15 {
		return nil, fmt.Errorf("RAM image has %d segments, want 1..15 so the IROM segment fits too", ramSegments)
	}
	if len(irom) == 0 {
		return nil, fmt.Errorf("IROM image is empty")
	}

	// The eboot image, padded to the 4K block the app image starts at.
	if len(eboot) > ebootSize {
		return nil, fmt.Errorf("eboot image is %d bytes, does not fit in the %d-byte block", len(eboot), ebootSize)
	}
	ebootPadded := make([]byte, ebootSize)
	copy(ebootPadded, eboot)
	for i := len(eboot); i < ebootSize; i++ {
		ebootPadded[i] = 0xAA // elf2bin.py pads with 0xAA
	}

	// The app image: header, the IROM segment first (its position defines the flash offset
	// its data is read from), then the RAM segments of esptool's image, then the checksum.
	app := make([]byte, 0, len(ram)+len(irom)+8)
	header := []byte{imageMagic, byte(ramSegments + 1), ram[2], ram[3], ram[4], ram[5], ram[6], ram[7]}
	app = append(app, header...)
	segHeader := make([]byte, 8)
	binary.LittleEndian.PutUint32(segHeader[0:], uint32(iromMapStart+iromFlashOffset))
	binary.LittleEndian.PutUint32(segHeader[4:], uint32(len(irom)))
	app = append(app, segHeader...)
	app = append(app, irom...)

	// The RAM segments, copied with their headers; the checksum covers only the segments'
	// data bytes, not the image's padding, as the image format computes it.
	checksum := byte(checksumMagic)
	for _, b := range irom {
		checksum ^= b
	}
	pos := 8
	for s := 0; s < ramSegments; s++ {
		if pos+8 > len(ram)-1 {
			return nil, fmt.Errorf("RAM image segment %d header runs past the end", s)
		}
		size := int(binary.LittleEndian.Uint32(ram[pos+4:]))
		if pos+8+size > len(ram) {
			return nil, fmt.Errorf("RAM image segment %d (%d bytes) runs past the end", s, size)
		}
		app = append(app, ram[pos:pos+8+size]...)
		for _, b := range ram[pos+8 : pos+8+size] {
			checksum ^= b
		}
		pos += 8 + size
	}

	// Padding to a 16-byte boundary with 0x00, then the checksum byte, as elf2bin.py and the
	// image format compute it.
	total := len(app) + 1
	for total%16 != 0 {
		app = append(app, 0x00)
		total++
	}
	app = append(app, checksum)

	out := append(ebootPadded, app...)

	// The eboot CRC over the whole file, stored over the first 8 bytes of the IROM data at
	// the fixed offsets elf2bin.py's add_crc uses (both zeroed first, so it is idempotent).
	if len(out) < crcValueOffset+4 {
		return nil, fmt.Errorf("image is %d bytes, too short for the eboot CRC fields at %d/%d", len(out), crcSizeOffset, crcValueOffset)
	}
	binary.LittleEndian.PutUint32(out[crcSizeOffset:], 0)
	binary.LittleEndian.PutUint32(out[crcValueOffset:], 0)
	crc := crc8266(out)
	binary.LittleEndian.PutUint32(out[crcSizeOffset:], uint32(len(out)))
	binary.LittleEndian.PutUint32(out[crcValueOffset:], crc)
	return out, nil
}

// crc8266 is the CRC eboot verifies, as elf2bin.py's crc8266 computes it: the CRC-32/MPEG-2
// style bit loop over the polynomial 0x04C11DB7, no reflection, no final inversion.
func crc8266(data []byte) uint32 {
	crc := uint32(0xFFFFFFFF)
	for _, b := range data {
		for _, mask := range []byte{0x80, 0x40, 0x20, 0x10, 0x08, 0x04, 0x02, 0x01} {
			bit := crc & 0x80000000
			if b&mask != 0 {
				if bit == 0 {
					bit = 1
				} else {
					bit = 0
				}
			}
			crc = (crc << 1)
			if bit != 0 {
				crc ^= 0x04C11DB7
			}
		}
	}
	return crc
}

