package display

import (
	"image"
	"image/color"
	"testing"

	"github.com/BeatGlow/display/draw"
	"github.com/BeatGlow/display/pixel"
)

func TestDisplayBlitPreservesLogicalOrientation(t *testing.T) {
	for _, rotation := range []Rotation{NoRotation, Rotate90, Rotate180} {
		t.Run(rotation.String(), func(t *testing.T) {
			dst := &baseDisplay{Image: pixel.NewCRGB16Image(13, 9)}
			if err := dst.SetRotation(rotation); err != nil {
				t.Fatal(err)
			}
			bounds := dst.Bounds()
			src := image.NewRGBA(bounds)
			for y := range bounds.Dy() {
				for x := range bounds.Dx() {
					src.SetRGBA(x, y, color.RGBA{R: uint8(18*x + y), G: uint8(25*y + x), B: uint8(9*x + y), A: 255})
				}
			}
			want := pixel.NewCRGB16Image(bounds.Dx(), bounds.Dy())
			opts := &draw.BlitOptions{Dither: draw.DitherBlueNoise}
			draw.Blit(want, bounds, src, bounds, opts)
			draw.Blit(dst, bounds, src, bounds, opts)
			for y := range bounds.Dy() {
				for x := range bounds.Dx() {
					if got, want := dst.At(x, y), want.At(x, y); got != want {
						t.Fatalf("logical pixel (%d,%d) = %v, want %v", x, y, got, want)
					}
				}
			}
		})
	}
}
