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

// jpegHeaderWindow is how much of a candidate JPEG is read to learn its dimensions.
const jpegHeaderWindow = 256 << 10

// byteSource is random access to a RAW file's bytes, so only the IFDs and the chosen JPEG need reading.
type byteSource interface {
	readAt(off int64, n int) ([]byte, bool)
}

type memSource []byte

func (m memSource) readAt(off int64, n int) ([]byte, bool) {
	if off < 0 || n < 0 || off+int64(n) > int64(len(m)) {
		return nil, false
	}
	return m[off : off+int64(n)], true
}

type readerAtSource struct {
	r    io.ReaderAt
	size int64
}

func (s readerAtSource) readAt(off int64, n int) ([]byte, bool) {
	if off < 0 || n < 0 || off+int64(n) > s.size {
		return nil, false
	}
	buf := make([]byte, n)
	read, err := s.r.ReadAt(buf, off)
	return buf, read == n && (err == nil || errors.Is(err, io.EOF))
}

// randomAccess reports r as a byteSource when it supports ReadAt and Seek, leaving r at its start.
func randomAccess(r io.Reader) (byteSource, bool) {
	ra, ok := r.(io.ReaderAt)
	seeker, seekable := r.(io.Seeker)
	if !ok || !seekable {
		return nil, false
	}
	size, err := seeker.Seek(0, io.SeekEnd)
	if err != nil {
		return nil, false
	}
	if _, err := seeker.Seek(0, io.SeekStart); err != nil {
		return nil, false
	}
	return readerAtSource{r: ra, size: size}, true
}

// EmbeddedPreviewReader extracts the largest embedded JPEG, scanning non-TIFF containers for one.
type EmbeddedPreviewReader struct{}

func (EmbeddedPreviewReader) Preview(r io.Reader) ([]byte, error) {
	if src, ok := randomAccess(r); ok {
		if best, orientation := largestTIFFJPEG(src); best != nil {
			return orient(best, orientation)
		}
	}
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	if len(data) >= 2 && data[0] == 0xFF && data[1] == 0xD8 {
		return data, nil
	}
	if best, orientation := largestTIFFJPEG(memSource(data)); best != nil {
		return orient(best, orientation)
	}
	if best := largestScannedJPEG(data); best != nil {
		return best, nil
	}
	return nil, errors.New("no embedded JPEG preview")
}

func largestTIFFJPEG(src byteSource) ([]byte, uint16) {
	head, ok := src.readAt(0, 8)
	if !ok {
		return nil, 1
	}
	var order binary.ByteOrder
	switch string(head[:2]) {
	case "II":
		order = binary.LittleEndian
	case "MM":
		order = binary.BigEndian
	default:
		return nil, 1
	}
	var bestOff, bestLen int64
	var bestWhole []byte
	var bestArea int
	orientation := uint16(1)
	seen := map[uint32]bool{}
	var walk func(off uint32, depth int)
	walk = func(off uint32, depth int) {
		for chain := 0; chain < maxIFDChain && off != 0 && !seen[off]; chain++ {
			seen[off] = true
			countBytes, ok := src.readAt(int64(off), 2)
			if !ok {
				return
			}
			count := int(order.Uint16(countBytes))
			body, ok := src.readAt(int64(off)+2, count*12+4)
			if !ok {
				return
			}
			tags := map[uint16][]byte{}
			for i := range count {
				e := body[i*12 : i*12+12]
				tags[order.Uint16(e)] = e
			}
			if depth == 0 && chain == 0 {
				if e, ok := tags[tagOrientation]; ok {
					orientation = uint16(scalar(order, e))
				}
			}
			if jOff, jLen, ok := jpegLocation(src, order, tags); ok {
				window, _ := src.readAt(jOff, int(min(jLen, jpegHeaderWindow)))
				if cfg, err := jpeg.DecodeConfig(bytes.NewReader(window)); err == nil && cfg.Width*cfg.Height > bestArea {
					bestOff, bestLen, bestArea = jOff, jLen, cfg.Width*cfg.Height
					bestWhole = nil
					if int64(len(window)) == jLen {
						bestWhole = window
					}
				}
			}
			if e, ok := tags[tagSubIFDs]; ok && depth < maxIFDDepth {
				for _, sub := range longValues(src, order, e) {
					walk(sub, depth+1)
				}
			}
			off = order.Uint32(body[count*12:])
		}
	}
	walk(order.Uint32(head[4:8]), 0)
	if bestArea == 0 {
		return nil, orientation
	}
	if bestWhole != nil {
		return bestWhole, orientation
	}
	best, ok := src.readAt(bestOff, int(bestLen))
	if !ok {
		return nil, orientation
	}
	return best, orientation
}

func scalar(order binary.ByteOrder, e []byte) uint32 {
	if order.Uint16(e[2:4]) == 3 {
		return uint32(order.Uint16(e[8:10]))
	}
	return order.Uint32(e[8:12])
}

func longValues(src byteSource, order binary.ByteOrder, e []byte) []uint32 {
	n := int(order.Uint32(e[4:8]))
	if n == 1 {
		return []uint32{order.Uint32(e[8:12])}
	}
	if n < 0 || n > 16 {
		return nil
	}
	raw, ok := src.readAt(int64(order.Uint32(e[8:12])), 4*n)
	if !ok {
		return nil
	}
	out := make([]uint32, n)
	for i := range out {
		out[i] = order.Uint32(raw[4*i:])
	}
	return out
}

func jpegLocation(src byteSource, order binary.ByteOrder, tags map[uint16][]byte) (int64, int64, bool) {
	var off, length uint32
	switch {
	case tags[tagJPEGOffset] != nil && tags[tagJPEGLength] != nil:
		off, length = scalar(order, tags[tagJPEGOffset]), scalar(order, tags[tagJPEGLength])
	case tags[tagStripOffsets] != nil && tags[tagStripCounts] != nil && tags[tagCompression] != nil &&
		(scalar(order, tags[tagCompression]) == 6 || scalar(order, tags[tagCompression]) == 7):
		off, length = scalar(order, tags[tagStripOffsets]), scalar(order, tags[tagStripCounts])
	default:
		return 0, 0, false
	}
	if length < 4 {
		return 0, 0, false
	}
	soi, ok := src.readAt(int64(off), 2)
	if !ok || soi[0] != 0xFF || soi[1] != 0xD8 {
		return 0, 0, false
	}
	if _, ok := src.readAt(int64(off)+int64(length)-1, 1); !ok {
		return 0, 0, false
	}
	return int64(off), int64(length), true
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
