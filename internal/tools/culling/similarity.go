package culling

import (
	"bytes"
	"encoding/binary"
	"image/jpeg"
	"math/bits"
)

// SignatureBits is the length of a similarity signature; a cutoff of SignatureBits merges any two signed Bursts.
const SignatureBits = 64

// Signer computes a Photo's similarity signature from its full-size JPEG preview.
type Signer interface {
	Signature(jpegData []byte) ([]byte, error)
}

// WithSigner replaces the perceptual-hash signer.
func WithSigner(s Signer) Option { return func(t *Tool) { t.signer = s } }

// PerceptualSigner is a 64-bit difference hash: the sign of each brightness step across a 9x8 grayscale thumbnail.
type PerceptualSigner struct{}

func (PerceptualSigner) Signature(data []byte) ([]byte, error) {
	img, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	var cells [8][9]uint32
	for y := range 8 {
		for x := range 9 {
			c := boxAverage(img, b.Min, x*w/9, (x+1)*w/9, y*h/8, (y+1)*h/8)
			cells[y][x] = 299*uint32(c.R) + 587*uint32(c.G) + 114*uint32(c.B)
		}
	}
	var v uint64
	for y := range 8 {
		for x := range 8 {
			v <<= 1
			if cells[y][x] < cells[y][x+1] {
				v |= 1
			}
		}
	}
	return signatureFromBits(v), nil
}

func signatureFromBits(v uint64) []byte {
	return binary.BigEndian.AppendUint64(nil, v)
}

// signatureDistance is the number of differing bits; ok is false when either signature is missing.
func signatureDistance(a, b []byte) (distance int, ok bool) {
	if len(a) != SignatureBits/8 || len(b) != SignatureBits/8 {
		return 0, false
	}
	return bits.OnesCount64(binary.BigEndian.Uint64(a) ^ binary.BigEndian.Uint64(b)), true
}
