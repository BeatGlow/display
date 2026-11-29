package draw_test

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"testing"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"

	"github.com/BeatGlow/display/draw"
	"github.com/BeatGlow/display/pixel"
)

type blitFrame interface {
	pixel.Image
	pixel.FastImage
}

type imageOnly struct{ draw.Image }

var blitFormats = []struct {
	name string
	new  func(int, int) blitFrame
}{
	{"RGB555", func(w, h int) blitFrame { return pixel.NewCRGB15Image(w, h) }},
	{"RGB565", func(w, h int) blitFrame {
		frame := pixel.NewCRGB16Image(w, h)
		frame.Order = binary.LittleEndian
		return frame
	}},
	{"BGR555", func(w, h int) blitFrame {
		frame := pixel.NewCBGR15Image(w, h)
		frame.Order = binary.LittleEndian
		return frame
	}},
	{"BGR565", func(w, h int) blitFrame { return pixel.NewCBGR16Image(w, h) }},
	{"Gray4", func(w, h int) blitFrame { return pixel.NewGray4Image(w, h) }},
	{"Gray3Level", func(w, h int) blitFrame { return pixel.NewGray3LevelImage(w, h) }},
	{"Gray2", func(w, h int) blitFrame { return pixel.NewGray2Image(w, h) }},
	{"Mono", func(w, h int) blitFrame { return pixel.NewMonoImage(w, h) }},
	{"MonoVertical", func(w, h int) blitFrame { return pixel.NewMonoVerticalLSBImage(w, h) }},
}

var blitModes = []struct {
	name string
	mode draw.DitherMode
}{
	{"None", draw.DitherNone},
	{"Nearest", draw.DitherNearest},
	{"BlueNoise", draw.DitherBlueNoise},
	{"FloydSteinberg", draw.DitherFloydSteinberg},
}

func TestBlitTilesAndScrollingMatchFullRender(t *testing.T) {
	for _, format := range blitFormats {
		t.Run(format.name, func(t *testing.T) {
			src := blitGradient(image.Rect(3, 5, 51, 43)).SubImage(image.Rect(5, 6, 49, 41))
			sr := src.Bounds()
			for _, variant := range blitModes {
				t.Run(variant.name, func(t *testing.T) {
					for _, size := range []image.Point{sr.Size(), image.Pt(37, 30)} {
						// Odd offsets and tile edges exercise shared packed bytes and row parity.
						dr := image.Rectangle{Max: size}.Add(image.Pt(-5, -3))
						opts := &draw.BlitOptions{Dither: variant.mode}
						full, tiled := format.new(29, 23), format.new(29, 23)
						fullOptions := opts
						if variant.mode == draw.DitherNone {
							fullOptions = nil
						}
						draw.Blit(full, dr, src, sr, fullOptions)
						if variant.mode == draw.DitherNearest || variant.mode == draw.DitherBlueNoise {
							scalar := format.new(29, 23)
							draw.Blit(imageOnly{scalar}, dr, src, sr, opts)
							assertSameFrame(t, "packed conversion versus scalar display", full, scalar)
						}
						for _, clip := range []image.Rectangle{
							image.Rect(13, 9, 29, 23), image.Rect(0, 0, 13, 9),
							image.Rect(0, 9, 13, 23), image.Rect(13, 0, 29, 9),
							image.Rect(7, 2, 16, 13),
						} {
							opts.Clip = &clip
							draw.Blit(tiled, dr, src, sr, opts)
						}
						assertSameFrame(t, "tiled redraw", tiled, full)

						shift := image.Pt(-3, -5)
						scrolled, reference := format.new(29, 23), format.new(29, 23)
						overlap := full.Bounds().Add(shift).Intersect(scrolled.Bounds())
						draw.Draw(scrolled, overlap, full, overlap.Min.Sub(shift), draw.Src)
						for _, clip := range []image.Rectangle{
							image.Rect(overlap.Max.X, 0, 29, overlap.Max.Y),
							image.Rect(0, overlap.Max.Y, 29, 23),
						} {
							opts.Clip = &clip
							draw.Blit(scrolled, dr.Add(shift), src, sr, opts)
						}
						opts.Clip = nil
						draw.Blit(reference, dr.Add(shift), src, sr, opts)
						assertSameFrame(t, "scroll copy plus exposed strips", scrolled, reference)
					}
				})
			}
		})
	}
}

func TestBlitPreservesExactPixelsAndUIDrawing(t *testing.T) {
	for _, format := range blitFormats {
		t.Run(format.name, func(t *testing.T) {
			const width, height = 67, 21
			src := image.NewRGBA(image.Rect(0, 0, width, height))
			want := format.new(width, height)
			exact := want.ColorModel().Convert(color.RGBA{R: 81, G: 61, B: 121, A: 255})
			r, g, b, _ := exact.RGBA()
			exactRGBA := color.RGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: 255}
			photo := image.Rect(0, 16, width, height)
			for y := range height {
				for x := range width {
					src.SetRGBA(x, y, exactRGBA)
					want.Set(x, y, exact)
				}
			}
			drawMenu := func(dst draw.Image) {
				draw.Box(dst, image.Rect(2, 1, 61, 15), color.Black)
				draw.Line(dst, image.Pt(2, 15), image.Pt(60, 15), color.White)
				label := font.Drawer{Dst: dst, Src: image.NewUniform(color.White), Face: basicfont.Face7x13, Dot: fixed.P(6, 12)}
				label.DrawString("Menu")
			}
			drawMenu(want)
			for _, variant := range blitModes {
				t.Run(variant.name, func(t *testing.T) {
					opts := &draw.BlitOptions{Dither: variant.mode}
					packed, wrapped := format.new(width, height), format.new(width, height)
					for _, dst := range []draw.Image{packed, imageOnly{wrapped}} {
						draw.Blit(dst, dst.Bounds(), src, src.Bounds(), opts)
						drawMenu(dst)
						opts.Clip = &photo
						draw.Blit(dst, dst.Bounds(), src, src.Bounds(), opts)
						opts.Clip = nil
					}
					assertSameFrame(t, "exact color, menu text and one-pixel UI stroke", packed, want)
					assertSameFrame(t, "display without packed storage access", wrapped, want)
				})
			}
		})
	}
}

func TestBlitDitherDistributesAnInBetweenTone(t *testing.T) {
	for _, format := range blitFormats {
		t.Run(format.name, func(t *testing.T) {
			src := image.NewRGBA(image.Rect(0, 0, 64, 64))
			for y := range 64 {
				for x := range 64 {
					src.SetRGBA(x, y, color.RGBA{R: 126, G: 126, B: 126, A: 255})
				}
			}
			for _, variant := range blitModes[1:] {
				t.Run(variant.name, func(t *testing.T) {
					dst := format.new(64, 64)
					draw.Blit(dst, dst.Bounds(), src, src.Bounds(), &draw.BlitOptions{Dither: variant.mode})
					seen := map[color.Color]bool{}
					var total int
					for y := range 64 {
						for x := range 64 {
							c := dst.At(x, y)
							seen[c] = true
							r, _, _, _ := c.RGBA()
							total += int(r >> 8)
						}
					}
					if variant.mode == draw.DitherNearest {
						wantRed := map[color.Model]uint8{
							pixel.CRGB15Model: 123, pixel.CRGB16Model: 123,
							pixel.CBGR15Model: 123, pixel.CBGR16Model: 123,
							pixel.Gray4Model: 119, pixel.Gray3LevelModel: 128,
							pixel.Gray2Model: 85, pixel.MonoModel: 0,
						}[dst.ColorModel()]
						r, _, _, _ := dst.At(0, 0).RGBA()
						if len(seen) != 1 || uint8(r>>8) != wantRed {
							t.Fatalf("nearest produced %d colors with red %d, want one color with red %d", len(seen), r>>8, wantRed)
						}
						return
					}
					if avg := float64(total) / 4096; len(seen) < 2 || avg < 124 || avg > 128 {
						t.Fatalf("dither made %d colors with average red %.2f, want a mixture near 126", len(seen), avg)
					}
				})
			}
		})
	}
}

func assertSameFrame(t *testing.T, name string, got, want blitFrame) {
	t.Helper()
	g, w := got.PixelView().Pix, want.PixelView().Pix
	if !bytes.Equal(g, w) {
		for i, b := range g {
			if b != w[i] {
				t.Fatalf("%s differs at packed byte %d: got %#02x, want %#02x", name, i, b, w[i])
			}
		}
		t.Fatalf("%s has %d bytes, want %d", name, len(g), len(w))
	}
}

func blitGradient(bounds image.Rectangle) *image.RGBA {
	src := image.NewRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			src.SetRGBA(x, y, color.RGBA{R: uint8(x + y), G: uint8(x - y), B: uint8(x * 3), A: 255})
		}
	}
	return src
}

func BenchmarkBlit(b *testing.B) {
	for _, format := range blitFormats {
		b.Run(format.name, func(b *testing.B) {
			benchmarkBlit(b, format.new(256, 64), image.Rect(0, 0, 256, 64))
		})
	}
}

func TestBlitResamplingMatchesFullRGBA(t *testing.T) {
	bounds := image.Rect(-7, -5, 65, 43)
	input := image.NewNRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			input.SetNRGBA(x, y, color.NRGBA{
				R: uint8(37*x + y), G: uint8(8*x - 16*y), B: uint8(13*x + 23*y), A: uint8(11*x + 7*y),
			})
		}
	}
	rgba := image.NewRGBA(bounds)
	rgba64 := image.NewRGBA64(bounds)
	gray := image.NewGray(bounds)
	for _, dst := range []draw.Image{rgba, rgba64, gray} {
		draw.Draw(dst, bounds, input, bounds.Min, draw.Src)
	}
	yuv := func(ratio image.YCbCrSubsampleRatio) image.Image {
		img := image.NewYCbCr(bounds.Inset(-3), ratio)
		for i := range img.Y {
			img.Y[i] = uint8(i*27 + i/7)
		}
		for i := range img.Cb {
			img.Cb[i], img.Cr[i] = uint8(i*57), uint8(i*43)
		}
		return img.SubImage(bounds)
	}
	for _, src := range []struct {
		name string
		img  image.Image
	}{
		{"RGBA", rgba}, {"NRGBA", input}, {"Gray", gray}, {"RGBA64", rgba64},
		{"YCbCr444", yuv(image.YCbCrSubsampleRatio444)}, {"YCbCr422", yuv(image.YCbCrSubsampleRatio422)},
		{"YCbCr420", yuv(image.YCbCrSubsampleRatio420)}, {"YCbCr440", yuv(image.YCbCrSubsampleRatio440)},
		{"YCbCr411", yuv(image.YCbCrSubsampleRatio411)}, {"YCbCr410", yuv(image.YCbCrSubsampleRatio410)},
		{"generic", imageOnly{rgba}},
	} {
		t.Run(src.name, func(t *testing.T) {
			sr := bounds.Inset(2)
			for _, size := range []image.Point{image.Pt(34, 17), image.Pt(93, 64), image.Pt(52, sr.Dy()), image.Pt(32, 22)} {
				dr := image.Rectangle{Max: size}.Add(image.Pt(-9, 12))
				want := image.NewRGBA(dr)
				xdraw.BiLinear.Scale(want, dr, src.img, sr, xdraw.Src, nil)
				full := image.NewRGBA(dr)
				draw.Blit(full, dr, src.img, sr, nil)
				if !bytes.Equal(full.Pix, want.Pix) {
					t.Fatalf("resize to %v: full render differs from the reference", size)
				}
				clips := []image.Rectangle{
					image.Rect(dr.Min.X, dr.Min.Y, dr.Min.X+1, dr.Max.Y),
					image.Rect(dr.Max.X-5, dr.Min.Y, dr.Max.X, dr.Max.Y),
					image.Rect(dr.Min.X, dr.Max.Y-3, dr.Max.X, dr.Max.Y),
					image.Rect(dr.Min.X+8, dr.Min.Y+4, dr.Min.X+13, dr.Min.Y+8),
					image.Rect(dr.Min.X+9, dr.Min.Y+3, dr.Min.X+18, dr.Max.Y-4),
				}
				for _, clip := range clips {
					got := image.NewRGBA(clip)
					draw.Blit(got, dr, src.img, sr, nil)
					expected := want.SubImage(clip).(*image.RGBA)
					rowBytes := 4 * clip.Dx()
					for y := range clip.Dy() {
						if !bytes.Equal(got.Pix[y*got.Stride:][:rowBytes], expected.Pix[y*expected.Stride:][:rowBytes]) {
							t.Fatalf("resize to %v, clip %v: row %d differs from the full render", size, clip, y+clip.Min.Y)
						}
					}
				}
			}
		})
	}
}

func TestBlitPackedOrderedRedrawMatchesScalarAcrossRankBoundary(t *testing.T) {
	source := image.NewRGBA(image.Rect(-3, -2, 310, 28))
	sr := image.Rect(5, 0, 287, 23)
	for y := sr.Min.Y; y < sr.Max.Y; y++ {
		for x := sr.Min.X; x < sr.Max.X; x++ {
			source.SetRGBA(x, y, color.RGBA{R: uint8(x + 17*y), G: uint8(53*x + y), B: uint8(11*x + 31*y), A: 255})
		}
	}
	dr := image.Rectangle{Max: sr.Size()}.Add(image.Pt(-2, 1))
	clip := image.Rect(61, 3, 271, 20)
	for _, format := range blitFormats {
		t.Run(format.name, func(t *testing.T) {
			for _, variant := range blitModes[1:3] {
				t.Run(variant.name, func(t *testing.T) {
					packed, scalar := format.new(279, 25), format.new(279, 25)
					packedBytes, scalarBytes := packed.PixelView().Pix, scalar.PixelView().Pix
					for i := range packedBytes {
						before := uint8(37*i + 91)
						packedBytes[i], scalarBytes[i] = before, before
					}
					opts := &draw.BlitOptions{Dither: variant.mode, Clip: &clip}
					draw.Blit(packed, dr, source, sr, opts)
					draw.Blit(imageOnly{scalar}, dr, source, sr, opts)
					assertSameFrame(t, "clipped pixels and untouched packed neighbors", packed, scalar)
				})
			}
		})
	}
}

func TestBlitResamplingPreservesNRGBAPremultiplication(t *testing.T) {
	// Sweep all channel/alpha pairs. The odd width exercises the scalar tail.
	src := image.NewNRGBA(image.Rect(-3, 5, 254, 261))
	for y := range 256 {
		for x := range 257 {
			src.SetNRGBA(x-3, y+5, color.NRGBA{
				R: uint8(x), G: uint8(255 - x), B: uint8(x + y), A: uint8(y),
			})
		}
	}
	bounds := image.Rect(0, 0, 257, 257)
	got, want := image.NewRGBA(bounds), image.NewRGBA(bounds)
	xdraw.BiLinear.Scale(want, bounds, src, src.Bounds(), xdraw.Src, nil)
	draw.Blit(got, bounds, src, src.Bounds(), nil)
	if !bytes.Equal(got.Pix, want.Pix) {
		for i := range got.Pix {
			if got.Pix[i] != want.Pix[i] {
				t.Fatalf("premultiplied byte %d = %d, want %d", i, got.Pix[i], want.Pix[i])
			}
		}
	}
}

func BenchmarkBlitDownscaleRGB565(b *testing.B) {
	benchmarkBlit(b, pixel.NewCRGB16Image(256, 64), image.Rect(0, 0, 512, 128))
}

func benchmarkBlit(b *testing.B, dst blitFrame, sourceBounds image.Rectangle) {
	src := blitGradient(sourceBounds)
	for _, variant := range blitModes {
		for _, region := range []struct {
			name string
			clip *image.Rectangle
		}{
			{"Full256x64", nil},
			{"Strip8x64", new(image.Rect(248, 0, 256, 64))},
		} {
			b.Run(variant.name+"/"+region.name, func(b *testing.B) {
				opts := &draw.BlitOptions{Dither: variant.mode, Clip: region.clip}
				b.ReportAllocs()
				for b.Loop() {
					draw.Blit(dst, dst.Bounds(), src, src.Bounds(), opts)
				}
			})
		}
	}
}
