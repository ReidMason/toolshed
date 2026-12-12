package culling

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"time"
)

const (
	tagExifIFD          = 0x8769
	tagDateTimeOriginal = 0x9003
	typeASCII           = 2
	exifHeadMaxSize     = 1 << 20
	exifTimeLayout      = "2006:01:02 15:04:05"
)

// ExifReader reads DateTimeOriginal from the EXIF block of a TIFF-based RAW or a JPEG.
// EXIF carries no zone, so times are read as UTC; only differences between Photos matter.
type ExifReader struct{}

func (ExifReader) CaptureTime(r io.Reader) (time.Time, error) {
	head, err := io.ReadAll(io.LimitReader(r, exifHeadMaxSize))
	if err != nil {
		return time.Time{}, err
	}
	tiff, ok := tiffBlock(head)
	if !ok || len(tiff) < 8 {
		return time.Time{}, errors.New("no EXIF data")
	}
	var order binary.ByteOrder
	switch string(tiff[:2]) {
	case "II":
		order = binary.LittleEndian
	case "MM":
		order = binary.BigEndian
	default:
		return time.Time{}, errors.New("not a TIFF-based file")
	}
	if order.Uint16(tiff[2:4]) != 42 {
		return time.Time{}, errors.New("not a TIFF-based file")
	}
	exifIFD, ok := findEntry(tiff, order, order.Uint32(tiff[4:8]), tagExifIFD)
	if !ok {
		return time.Time{}, errors.New("no EXIF capture time")
	}
	value, ok := findASCII(tiff, order, exifIFD, tagDateTimeOriginal)
	if !ok {
		return time.Time{}, errors.New("no EXIF capture time")
	}
	t, err := time.Parse(exifTimeLayout, value)
	if err != nil {
		return time.Time{}, errors.New("unparseable EXIF capture time")
	}
	return t, nil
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

// entry returns the 12-byte IFD entry for tag, or false.
func entry(tiff []byte, order binary.ByteOrder, ifd uint32, tag uint16) ([]byte, bool) {
	if int64(ifd)+2 > int64(len(tiff)) {
		return nil, false
	}
	count := int(order.Uint16(tiff[ifd:]))
	for i := range count {
		off := int(ifd) + 2 + i*12
		if off+12 > len(tiff) {
			return nil, false
		}
		if order.Uint16(tiff[off:]) == tag {
			return tiff[off : off+12], true
		}
	}
	return nil, false
}

func findEntry(tiff []byte, order binary.ByteOrder, ifd uint32, tag uint16) (uint32, bool) {
	e, ok := entry(tiff, order, ifd, tag)
	if !ok {
		return 0, false
	}
	return order.Uint32(e[8:12]), true
}

func findASCII(tiff []byte, order binary.ByteOrder, ifd uint32, tag uint16) (string, bool) {
	e, ok := entry(tiff, order, ifd, tag)
	if !ok || order.Uint16(e[2:4]) != typeASCII {
		return "", false
	}
	n := int(order.Uint32(e[4:8]))
	var raw []byte
	if n <= 4 {
		raw = e[8 : 8+n]
	} else {
		off := int(order.Uint32(e[8:12]))
		if off < 0 || off+n > len(tiff) {
			return "", false
		}
		raw = tiff[off : off+n]
	}
	return string(bytes.TrimRight(raw, "\x00")), true
}
