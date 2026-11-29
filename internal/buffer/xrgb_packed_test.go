package buffer_test

import (
	"bytes"
	"image"
	"image/color"
	"testing"

	"github.com/BeatGlow/display"
	"github.com/BeatGlow/display/internal/buffer"
	"github.com/BeatGlow/display/internal/rotation"
	"github.com/BeatGlow/display/pixel"
)

func TestPackedScanoutMatchesRGBAAtEveryOrientation(t *testing.T) {
	for _, size := range []image.Point{{X: 20, Y: 28}, {X: 7, Y: 5}} {
		t.Run(size.String(), func(t *testing.T) {
			native := image.Rectangle{Max: size}
			for _, r := range []display.Rotation{display.NoRotation, display.Rotate90, display.Rotate180, display.Rotate270} {
				t.Run(r.String(), func(t *testing.T) {
					bounds := rotation.Bounds(native, r).Add(image.Pt(-4, 11))
					srcStride, dstStride := bounds.Dx()*4+12, size.X*4+20
					packed := &pixel.XRGB8888Image{Buffer: pixel.Buffer{
						Rect: bounds, Stride: srcStride,
						Pix: bytes.Repeat([]byte{0xe1}, srcStride*bounds.Dy()),
					}}
					rgba := image.NewRGBA(bounds)
					for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
						for x := bounds.Min.X; x < bounds.Max.X; x++ {
							c := color.RGBA{R: uint8(8*x + y), G: uint8(x + 3*y), B: uint8(5*x - 2*y), A: 255}
							packed.Set(x, y, c)
							rgba.SetRGBA(x, y, c)
						}
					}
					dst := bytes.Repeat([]byte{0xf2}, dstStride*size.Y)
					want := bytes.Clone(dst)
					if err := buffer.CopyToXRGBRotated(want, dstStride, rgba, native, r); err != nil {
						t.Fatal(err)
					}
					// The last row may end at the last visible pixel.
					trimmed := dst[:len(dst)-20]
					if err := buffer.CopyPackedXRGB(trimmed, dstStride, packed, native, r); err != nil {
						t.Fatal(err)
					}
					if !bytes.Equal(dst, want) {
						for i := range dst {
							if dst[i] != want[i] {
								t.Fatalf("scanout byte %d = %#02x, want %#02x", i, dst[i], want[i])
							}
						}
					}
					if err := buffer.CopyPackedXRGB(trimmed[:len(trimmed)-1], dstStride, packed, native, r); err == nil {
						t.Fatal("accepted a destination with an incomplete final pixel")
					}
				})
			}
		})
	}
}

func BenchmarkScanout400x1280(b *testing.B) {
	const width, height = 400, 1280
	native := image.Rect(0, 0, width, height)
	dst := make([]byte, width*height*4)
	for _, r := range []display.Rotation{display.NoRotation, display.Rotate90, display.Rotate180, display.Rotate270} {
		bounds := rotation.Bounds(native, r)
		b.Run(r.String()+"/RGBA", func(b *testing.B) {
			src := image.NewRGBA(bounds)
			scratch, row := make([]byte, len(dst)), make([]byte, width*4)
			b.SetBytes(int64(len(dst)))
			b.ReportAllocs()
			for b.Loop() {
				if err := buffer.CopyToXRGBRotatedInto(dst, width*4, src, native, r, scratch, row); err != nil {
					b.Fatal(err)
				}
			}
		})
		b.Run(r.String()+"/XRGB", func(b *testing.B) {
			src := pixel.NewXRGB8888(bounds)
			b.SetBytes(int64(len(dst)))
			b.ReportAllocs()
			for b.Loop() {
				if err := buffer.CopyPackedXRGB(dst, width*4, src, native, r); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
