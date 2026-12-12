package culling

import (
	"bytes"
	"context"
	"encoding/binary"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// tiffWithCaptureTime builds a minimal TIFF: IFD0 -> ExifIFD -> DateTimeOriginal.
func tiffWithCaptureTime(order binary.ByteOrder, stamp string) []byte {
	var b bytes.Buffer
	if order == binary.LittleEndian {
		b.WriteString("II")
	} else {
		b.WriteString("MM")
	}
	mustWrite(&b, order, uint16(42))
	mustWrite(&b, order, uint32(8))
	// IFD0 at 8: one entry (ExifIFD pointer) -> ExifIFD at 26
	mustWrite(&b, order, uint16(1))
	for _, v := range []any{uint16(tagExifIFD), uint16(4), uint32(1), uint32(26)} {
		mustWrite(&b, order, v)
	}
	mustWrite(&b, order, uint32(0))
	// ExifIFD at 26: one entry (DateTimeOriginal) with value at 44
	mustWrite(&b, order, uint16(1))
	for _, v := range []any{uint16(tagDateTimeOriginal), uint16(typeASCII), uint32(len(stamp) + 1), uint32(44)} {
		mustWrite(&b, order, v)
	}
	mustWrite(&b, order, uint32(0))
	b.WriteString(stamp)
	b.WriteByte(0)
	return b.Bytes()
}

func jpegWithExif(tiff []byte) []byte {
	payload := append([]byte("Exif\x00\x00"), tiff...)
	out := []byte{0xFF, 0xD8, 0xFF, 0xE1}
	out = binary.BigEndian.AppendUint16(out, uint16(len(payload)+2))
	out = append(out, payload...)
	return append(out, 0xFF, 0xD9)
}

func TestExifReaderReadsCaptureTime(t *testing.T) {
	want := time.Date(2024, 5, 1, 10, 30, 15, 0, time.UTC)
	const stamp = "2024:05:01 10:30:15"
	cases := map[string][]byte{
		"little-endian tiff": tiffWithCaptureTime(binary.LittleEndian, stamp),
		"big-endian tiff":    tiffWithCaptureTime(binary.BigEndian, stamp),
		"jpeg":               jpegWithExif(tiffWithCaptureTime(binary.LittleEndian, stamp)),
	}
	for name, data := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := ExifReader{}.CaptureTime(bytes.NewReader(data))
			if err != nil || !got.Equal(want) {
				t.Fatalf("got %v, %v", got, err)
			}
		})
	}
}

func TestExifReaderRejectsFilesWithoutCaptureTime(t *testing.T) {
	for name, data := range map[string][]byte{
		"empty":     nil,
		"text":      []byte("hello world, not a photo"),
		"truncated": tiffWithCaptureTime(binary.LittleEndian, "2024:05:01 10:30:15")[:30],
		"bad stamp": tiffWithCaptureTime(binary.LittleEndian, "yesterday at noon!"),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := (ExifReader{}).CaptureTime(bytes.NewReader(data)); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestDirectoryVolumeListsNestedFilesWithRelativeSlashPaths(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "trip"), 0o755); err != nil {
		t.Fatal(err)
	}
	for p, content := range map[string]string{"a.ARW": "1", "trip/b.JPG": "22"} {
		if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(p)), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	vol := NewDirectoryVolume(dir)
	files, err := vol.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range files {
		got = append(got, f.Path)
	}
	slices.Sort(got)
	if !slices.Equal(got, []string{"a.ARW", "trip/b.JPG"}) {
		t.Fatalf("paths = %v", got)
	}
	r, err := vol.Open(context.Background(), "trip/b.JPG")
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
}

func mustWrite(b *bytes.Buffer, order binary.ByteOrder, v any) {
	if err := binary.Write(b, order, v); err != nil {
		panic(err)
	}
}
