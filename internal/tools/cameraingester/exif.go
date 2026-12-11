package cameraingester

import (
	"bytes"
	"encoding/binary"
	"strings"
)

const (
	tagExifIFD      = 0x8769
	tagBodySerial   = 0xA431
	typeASCII       = 2
	exifHeadMaxSize = 1 << 20
)

// bodySerial extracts the camera body serial number from the head of a JPEG or TIFF-based raw file.
func bodySerial(head []byte) (string, bool) {
	tiff, ok := tiffBlock(head)
	if !ok || len(tiff) < 8 {
		return "", false
	}
	var order binary.ByteOrder
	switch string(tiff[:2]) {
	case "II":
		order = binary.LittleEndian
	case "MM":
		order = binary.BigEndian
	default:
		return "", false
	}
	if order.Uint16(tiff[2:4]) != 42 {
		return "", false
	}
	exifOffset, ok := findEntry(tiff, order, order.Uint32(tiff[4:8]), tagExifIFD)
	if !ok {
		return "", false
	}
	serial, ok := findASCII(tiff, order, exifOffset, tagBodySerial)
	return serial, ok && serial != ""
}

func tiffBlock(head []byte) ([]byte, bool) {
	if !bytes.HasPrefix(head, []byte{0xFF, 0xD8}) {
		return head, true
	}
	pos := 2
	for pos+4 <= len(head) && head[pos] == 0xFF {
		marker := head[pos+1]
		size := int(binary.BigEndian.Uint16(head[pos+2 : pos+4]))
		if marker == 0xDA || size < 2 {
			break
		}
		end := min(pos+2+size, len(head))
		if marker == 0xE1 && bytes.HasPrefix(head[pos+4:end], []byte("Exif\x00\x00")) {
			return head[pos+10 : end], true
		}
		pos += 2 + size
	}
	return nil, false
}

func entryAt(tiff []byte, order binary.ByteOrder, ifd uint32, tag uint16) (typ uint16, count, value uint32, valueAt int, ok bool) {
	if uint64(ifd)+2 > uint64(len(tiff)) {
		return
	}
	n := int(order.Uint16(tiff[ifd:]))
	for i := 0; i < n; i++ {
		at := int(ifd) + 2 + i*12
		if at+12 > len(tiff) {
			return
		}
		if order.Uint16(tiff[at:]) == tag {
			return order.Uint16(tiff[at+2:]), order.Uint32(tiff[at+4:]), order.Uint32(tiff[at+8:]), at + 8, true
		}
	}
	return
}

func findEntry(tiff []byte, order binary.ByteOrder, ifd uint32, tag uint16) (uint32, bool) {
	_, _, value, _, ok := entryAt(tiff, order, ifd, tag)
	return value, ok
}

func findASCII(tiff []byte, order binary.ByteOrder, ifd uint32, tag uint16) (string, bool) {
	typ, count, value, valueAt, ok := entryAt(tiff, order, ifd, tag)
	if !ok || typ != typeASCII {
		return "", false
	}
	var raw []byte
	if count <= 4 {
		raw = tiff[valueAt : valueAt+int(count)]
	} else {
		if uint64(value)+uint64(count) > uint64(len(tiff)) {
			return "", false
		}
		raw = tiff[value : value+count]
	}
	return strings.TrimSpace(strings.TrimRight(string(raw), "\x00")), true
}
