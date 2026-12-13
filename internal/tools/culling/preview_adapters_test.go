package culling

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/jpeg"
	"testing"
)

func testJPEG(t *testing.T, w, h int) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, image.NewRGBA(image.Rect(0, 0, w, h)), nil); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// tiffRaw lays out a minimal TIFF RAW: IFD0 holds a small thumbnail and a SubIFD holding the full preview.
func tiffRaw(order binary.ByteOrder, thumb, preview []byte) []byte {
	const ifd0, sub = 8, 8 + 2 + 3*12 + 4
	thumbOff := sub + 2 + 2*12 + 4
	previewOff := thumbOff + len(thumb)
	var b bytes.Buffer
	if order == binary.LittleEndian {
		b.WriteString("II")
	} else {
		b.WriteString("MM")
	}
	put := func(v ...any) {
		for _, x := range v {
			mustWrite(&b, order, x)
		}
	}
	entry := func(tag, typ uint16, count, value uint32) { put(tag, typ, count, value) }
	put(uint16(42), uint32(ifd0))
	put(uint16(3))
	entry(tagJPEGOffset, 4, 1, uint32(thumbOff))
	entry(tagJPEGLength, 4, 1, uint32(len(thumb)))
	entry(tagSubIFDs, 4, 1, uint32(sub))
	put(uint32(0))
	put(uint16(2))
	entry(tagJPEGOffset, 4, 1, uint32(previewOff))
	entry(tagJPEGLength, 4, 1, uint32(len(preview)))
	put(uint32(0))
	b.Write(thumb)
	b.Write(preview)
	return b.Bytes()
}

func TestEmbeddedPreviewReaderPicksTheLargestJpegInATiffRaw(t *testing.T) {
	thumb, preview := testJPEG(t, 160, 120), testJPEG(t, 1620, 1080)
	for name, order := range map[string]binary.ByteOrder{"little-endian": binary.LittleEndian, "big-endian": binary.BigEndian} {
		t.Run(name, func(t *testing.T) {
			got, err := EmbeddedPreviewReader{}.Preview(bytes.NewReader(tiffRaw(order, thumb, preview)))
			if err != nil || !bytes.Equal(got, preview) {
				t.Fatalf("got %d bytes, %v; want the %d byte preview", len(got), err, len(preview))
			}
		})
	}
}

func TestEmbeddedPreviewReaderFindsAJpegInsideANonTiffContainer(t *testing.T) {
	thumb, preview := testJPEG(t, 100, 80), testJPEG(t, 900, 600)
	raw := append([]byte("FUJIFILMCCD-RAW header, not tiff"), thumb...)
	raw = append(raw, 0, 0, 0, 0)
	raw = append(raw, preview...)
	raw = append(raw, []byte("trailing sensor data")...)

	got, err := EmbeddedPreviewReader{}.Preview(bytes.NewReader(raw))
	if err != nil || !bytes.Equal(got, preview) {
		t.Fatalf("got %d bytes, %v; want the %d byte preview", len(got), err, len(preview))
	}
}

func TestEmbeddedPreviewReaderRejectsFilesWithoutAJpeg(t *testing.T) {
	for name, data := range map[string][]byte{"empty": nil, "text": []byte("no preview in here"), "tiff without jpeg": tiffRaw(binary.LittleEndian, nil, nil)[:20]} {
		t.Run(name, func(t *testing.T) {
			if _, err := (EmbeddedPreviewReader{}).Preview(bytes.NewReader(data)); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

// gradientJPEG paints a horizontal brightness ramp, or its mirror image when flip is set.
func gradientJPEG(t *testing.T, w, h int, flip bool) []byte {
	t.Helper()
	img := image.NewGray(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			v := x * 255 / (w - 1)
			if flip {
				v = 255 - v
			}
			img.SetGray(x, y, color.Gray{Y: uint8(v)})
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, nil); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// sonyLikeRaw mimics an ARW: IFD0 with a preview, orientation and a SubIFD holding a JPEG-compressed
// strip of lossless raw data that is far larger than any preview and not decodable as a baseline JPEG.
func sonyLikeRaw(orientation uint16, preview []byte) []byte {
	order := binary.LittleEndian
	rawStrip := append([]byte{0xFF, 0xD8, 0xFF, 0xC3, 0x00, 0x08}, bytes.Repeat([]byte{0x11}, 200_000)...)
	const ifd0Len, subLen = 2 + 4*12 + 4, 2 + 3*12 + 4
	sub := 8 + ifd0Len
	previewOff := sub + subLen
	stripOff := previewOff + len(preview)
	var b bytes.Buffer
	b.WriteString("II")
	put := func(v ...any) {
		for _, x := range v {
			mustWrite(&b, order, x)
		}
	}
	put(uint16(42), uint32(8))
	put(uint16(4))
	put(uint16(tagOrientation), uint16(3), uint32(1), uint32(orientation))
	put(uint16(tagSubIFDs), uint16(4), uint32(1), uint32(sub))
	put(uint16(tagJPEGOffset), uint16(4), uint32(1), uint32(previewOff))
	put(uint16(tagJPEGLength), uint16(4), uint32(1), uint32(len(preview)))
	put(uint32(0))
	put(uint16(3))
	put(uint16(tagCompression), uint16(3), uint32(1), uint32(7))
	put(uint16(tagStripOffsets), uint16(4), uint32(1), uint32(stripOff))
	put(uint16(tagStripCounts), uint16(4), uint32(1), uint32(len(rawStrip)))
	put(uint32(0))
	b.Write(preview)
	b.Write(rawStrip)
	return b.Bytes()
}

func TestEmbeddedPreviewReaderIgnoresUndecodableJpegCompressedRawData(t *testing.T) {
	preview := testJPEG(t, 1616, 1080)
	got, err := EmbeddedPreviewReader{}.Preview(bytes.NewReader(sonyLikeRaw(1, preview)))
	if err != nil || !bytes.Equal(got, preview) {
		t.Fatalf("got %d bytes, %v; want the %d byte preview", len(got), err, len(preview))
	}
}

func TestEmbeddedPreviewReaderUprightsPortraitsFromTheRawOrientation(t *testing.T) {
	landscape := testJPEG(t, 600, 400)
	got, err := EmbeddedPreviewReader{}.Preview(bytes.NewReader(sonyLikeRaw(6, landscape)))
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(got))
	if err != nil || cfg.Width != 400 || cfg.Height != 600 {
		t.Fatalf("got %+v, %v; want 400x600", cfg, err)
	}
}

type countingFile struct {
	*bytes.Reader
	read int
}

func (c *countingFile) ReadAt(p []byte, off int64) (int, error) {
	n, err := c.Reader.ReadAt(p, off)
	c.read += n
	return n, err
}

func TestEmbeddedPreviewReaderReadsOnlyTheIFDsAndThePreviewFromASeekableFile(t *testing.T) {
	thumb, preview := testJPEG(t, 160, 120), testJPEG(t, 1620, 1080)
	sensorData := make([]byte, 8<<20)
	file := &countingFile{Reader: bytes.NewReader(append(tiffRaw(binary.LittleEndian, thumb, preview), sensorData...))}

	got, err := EmbeddedPreviewReader{}.Preview(file)

	if err != nil || !bytes.Equal(got, preview) {
		t.Fatalf("got %d bytes, %v; want the %d byte preview", len(got), err, len(preview))
	}
	if limit := len(preview) + len(thumb) + 4096; file.read > limit {
		t.Fatalf("read %d bytes of a %d byte file, want at most %d", file.read, file.Len()+file.read, limit)
	}
}
