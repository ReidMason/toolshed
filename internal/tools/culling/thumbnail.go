package culling

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
)

const maxSamplesPerAxis = 4

// makeThumbnail decodes a JPEG and re-encodes it with its longest edge at most maxEdge, never enlarging it.
func makeThumbnail(src []byte, maxEdge, quality int) ([]byte, error) {
	img, err := jpeg.Decode(bytes.NewReader(src))
	if err != nil {
		return nil, err
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	dw, dh := w, h
	if long := max(w, h); long > maxEdge {
		dw, dh = max(1, w*maxEdge/long), max(1, h*maxEdge/long)
	}
	out := image.NewRGBA(image.Rect(0, 0, dw, dh))
	if dw == w && dh == h {
		draw.Draw(out, out.Bounds(), img, b.Min, draw.Src)
	} else {
		for y := range dh {
			for x := range dw {
				out.SetRGBA(x, y, boxAverage(img, b.Min, x*w/dw, (x+1)*w/dw, y*h/dh, (y+1)*h/dh))
			}
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, out, &jpeg.Options{Quality: quality}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// boxAverage averages a sparse sample of the source box [x0,x1) x [y0,y1) relative to origin.
func boxAverage(img image.Image, origin image.Point, x0, x1, y0, y1 int) color.RGBA {
	stepX, stepY := max(1, (x1-x0)/maxSamplesPerAxis), max(1, (y1-y0)/maxSamplesPerAxis)
	var r, g, bl, n uint32
	for y := y0; y < max(y1, y0+1); y += stepY {
		for x := x0; x < max(x1, x0+1); x += stepX {
			cr, cg, cb, _ := img.At(origin.X+x, origin.Y+y).RGBA()
			r, g, bl, n = r+cr, g+cg, bl+cb, n+1
		}
	}
	return color.RGBA{R: uint8(r / n >> 8), G: uint8(g / n >> 8), B: uint8(bl / n >> 8), A: 255}
}
