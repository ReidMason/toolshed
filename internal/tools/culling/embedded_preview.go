package culling

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image/jpeg"
	"io"
)

const (
	tagCompression  = 0x0103
	tagStripOffsets = 0x0111
	tagStripCounts  = 0x0117
	tagSubIFDs      = 0x014A
	tagJPEGOffset   = 0x0201
	tagJPEGLength   = 0x0202
	tagOrientation  = 0x0112
	maxIFDDepth     = 4
	maxIFDChain     = 8
)

// EmbeddedPreviewReader extracts the largest embedded JPEG, scanning non-TIFF containers for one.
type EmbeddedPreviewReader struct{}

func (EmbeddedPreviewReader) Preview(r io.Reader) ([]byte, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	if len(data) >= 2 && data[0] == 0xFF && data[1] == 0xD8 {
		return data, nil
	}
	if best, orientation := largestTIFFJPEG(data); best != nil {
		return orient(best, orientation)
	}
	if best := largestScannedJPEG(data); best != nil {
		return best, nil
	}
	return nil, errors.New("no embedded JPEG preview")
}

func largestTIFFJPEG(data []byte) ([]byte, uint16) {
	if len(data) < 8 {
		return nil, 1
	}
	var order binary.ByteOrder
	switch string(data[:2]) {
	case "II":
		order = binary.LittleEndian
	case "MM":
		order = binary.BigEndian
	default:
		return nil, 1
	}
	var best []byte
	var bestArea int
	orientation := uint16(1)
	seen := map[uint32]bool{}
	var walk func(off uint32, depth int)
	walk = func(off uint32, depth int) {
		for chain := 0; chain < maxIFDChain && off != 0 && !seen[off] && int64(off)+2 <= int64(len(data)); chain++ {
			seen[off] = true
			count := int(order.Uint16(data[off:]))
			end := int(off) + 2 + count*12
			if end+4 > len(data) {
				return
			}
			tags := map[uint16][]byte{}
			for i := range count {
				e := data[int(off)+2+i*12 : int(off)+14+i*12]
				tags[order.Uint16(e)] = e
			}
			if depth == 0 && chain == 0 {
				if e, ok := tags[tagOrientation]; ok {
					orientation = uint16(scalar(order, e))
				}
			}
			if c := jpegAt(data, order, tags); len(c) > 0 {
				if cfg, err := jpeg.DecodeConfig(bytes.NewReader(c)); err == nil && cfg.Width*cfg.Height > bestArea {
					best, bestArea = c, cfg.Width*cfg.Height
				}
			}
			if e, ok := tags[tagSubIFDs]; ok && depth < maxIFDDepth {
				for _, sub := range longValues(data, order, e) {
					walk(sub, depth+1)
				}
			}
			off = order.Uint32(data[end:])
		}
	}
	walk(order.Uint32(data[4:8]), 0)
	return best, orientation
}

func scalar(order binary.ByteOrder, e []byte) uint32 {
	if order.Uint16(e[2:4]) == 3 {
		return uint32(order.Uint16(e[8:10]))
	}
	return order.Uint32(e[8:12])
}

func longValues(data []byte, order binary.ByteOrder, e []byte) []uint32 {
	n := int(order.Uint32(e[4:8]))
	if n == 1 {
		return []uint32{order.Uint32(e[8:12])}
	}
	off := int(order.Uint32(e[8:12]))
	if n < 0 || n > 16 || off < 0 || off+4*n > len(data) {
		return nil
	}
	out := make([]uint32, n)
	for i := range out {
		out[i] = order.Uint32(data[off+4*i:])
	}
	return out
}

func jpegAt(data []byte, order binary.ByteOrder, tags map[uint16][]byte) []byte {
	var off, length uint32
	switch {
	case tags[tagJPEGOffset] != nil && tags[tagJPEGLength] != nil:
		off, length = scalar(order, tags[tagJPEGOffset]), scalar(order, tags[tagJPEGLength])
	case tags[tagStripOffsets] != nil && tags[tagStripCounts] != nil && tags[tagCompression] != nil &&
		(scalar(order, tags[tagCompression]) == 6 || scalar(order, tags[tagCompression]) == 7):
		off, length = scalar(order, tags[tagStripOffsets]), scalar(order, tags[tagStripCounts])
	default:
		return nil
	}
	if int64(off)+int64(length) > int64(len(data)) || length < 4 || data[off] != 0xFF || data[off+1] != 0xD8 {
		return nil
	}
	return data[off : off+length]
}

func largestScannedJPEG(data []byte) []byte {
	soi := []byte{0xFF, 0xD8, 0xFF}
	var bestOff, bestArea int
	for pos := 0; ; {
		i := bytes.Index(data[pos:], soi)
		if i < 0 {
			break
		}
		start := pos + i
		pos = start + len(soi)
		cfg, err := jpeg.DecodeConfig(bytes.NewReader(data[start:]))
		if err == nil && cfg.Width*cfg.Height > bestArea {
			bestOff, bestArea = start, cfg.Width*cfg.Height
		}
	}
	if bestArea == 0 {
		return nil
	}
	end, ok := jpegEnd(data, bestOff)
	if !ok {
		return nil
	}
	return data[bestOff:end]
}

func jpegEnd(data []byte, start int) (int, bool) {
	pos := start + 2
	for pos+4 <= len(data) && data[pos] == 0xFF {
		marker := data[pos+1]
		size := int(binary.BigEndian.Uint16(data[pos+2 : pos+4]))
		pos += 2 + size
		if marker != 0xDA {
			continue
		}
		for ; pos+1 < len(data); pos++ {
			if data[pos] == 0xFF && data[pos+1] == 0xD9 {
				return pos + 2, true
			}
		}
		return 0, false
	}
	return 0, false
}
