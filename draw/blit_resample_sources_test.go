package draw_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/BeatGlow/display/draw"
	"github.com/BeatGlow/display/pixel"
)

func BenchmarkBlitDownscaleSources(b *testing.B) {
	bounds := image.Rect(3, 5, 515, 133)
	nrgba := image.NewNRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			nrgba.SetNRGBA(x, y, color.NRGBA{
				R: uint8(x + y), G: uint8(x - y), B: uint8(x * 3), A: uint8(31*x + 17*y),
			})
		}
	}
	rgba := image.NewRGBA(bounds)
	draw.Draw(rgba, bounds, nrgba, bounds.Min, draw.Src)
	ycbcr := func(ratio image.YCbCrSubsampleRatio) image.Image {
		src := image.NewYCbCr(bounds, ratio)
		for i := range src.Y {
			src.Y[i] = uint8(13*i + i/11)
		}
		for i := range src.Cb {
			src.Cb[i], src.Cr[i] = uint8(37*i), uint8(59*i+i/5)
		}
		return src
	}
	for _, format := range []struct {
		name string
		src  image.Image
	}{
		{"RGBA", rgba},
		{"NRGBA", nrgba},
		{"YCbCr420", ycbcr(image.YCbCrSubsampleRatio420)},
		{"YCbCr444", ycbcr(image.YCbCrSubsampleRatio444)},
		{"YCbCr422", ycbcr(image.YCbCrSubsampleRatio422)},
		{"YCbCr440", ycbcr(image.YCbCrSubsampleRatio440)},
		{"YCbCr411", ycbcr(image.YCbCrSubsampleRatio411)},
		{"YCbCr410", ycbcr(image.YCbCrSubsampleRatio410)},
	} {
		for _, region := range []struct {
			name string
			clip *image.Rectangle
		}{
			{"Full256x64", nil},
			{"Strip8x64", new(image.Rect(248, 0, 256, 64))},
		} {
			b.Run(format.name+"/"+region.name, func(b *testing.B) {
				dst := pixel.NewCRGB16Image(256, 64)
				opts := &draw.BlitOptions{Dither: draw.DitherBlueNoise, Clip: region.clip}
				b.ReportAllocs()
				for b.Loop() {
					draw.Blit(dst, dst.Bounds(), format.src, bounds, opts)
				}
			})
		}
	}
}
