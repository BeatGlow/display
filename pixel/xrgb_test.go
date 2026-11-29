package pixel_test

import (
	"encoding/binary"
	"image"
	"image/color"
	"image/draw"
	"testing"

	"github.com/BeatGlow/display/pixel"
)

func TestXRGB8888SupportsOpaqueDrawingAndNativeStorage(t *testing.T) {
	bounds := image.Rect(-3, 5, -1, 7)
	img := pixel.NewXRGB8888(bounds)
	c := color.NRGBA{R: 200, G: 80, B: 10, A: 128}
	draw.Draw(img, image.Rect(-5, 5, -2, 6), image.NewUniform(c), image.Point{}, draw.Src)
	view := img.PixelView()
	if view.Bounds != bounds || view.Format != pixel.FormatXRGB8888 || view.Stride != 8 ||
		view.Order != binary.NativeEndian {
		t.Fatalf("unexpected XRGB storage metadata: %+v", view)
	}
	if got := binary.NativeEndian.Uint32(view.Pix); got != 0x00642805 {
		t.Fatalf("native packed word = %#08x, want 0x00642805", got)
	}
	if got := img.RGBAAt(-3, 5); got != (color.RGBA{R: 100, G: 40, B: 5, A: 255}) {
		t.Fatalf("converted color = %v", got)
	}
	binary.NativeEndian.PutUint32(view.Pix, 0xff123456)
	if got := img.RGBAAt(-3, 5); got != (color.RGBA{R: 0x12, G: 0x34, B: 0x56, A: 255}) {
		t.Fatalf("color with a nonzero X byte = %v", got)
	}
	img.Set(-4, 5, color.White)
	if got := img.RGBAAt(-4, 5); got != (color.RGBA{}) {
		t.Fatalf("out-of-bounds read = %v", got)
	}
	if got := img.RGBAAt(-2, 5); got != (color.RGBA{A: 255}) {
		t.Fatalf("pixel outside the clipped draw = %v, want opaque black", got)
	}
}
