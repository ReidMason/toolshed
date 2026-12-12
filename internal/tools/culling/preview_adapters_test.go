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
			binary.Write(&b, order, x)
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
