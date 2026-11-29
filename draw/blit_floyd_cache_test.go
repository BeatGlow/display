package draw_test

import (
	"bytes"
	"image"
	"image/color"
	"testing"

	"github.com/BeatGlow/display/draw"
	"github.com/BeatGlow/display/pixel"
)

func TestFloydSteinbergCachePreservesFullAndScrolledRedraws(t *testing.T) {
	source := blitGradient(image.Rect(5, 7, 88, 62))
	sr := source.Bounds().Inset(2)
	for _, format := range blitFormats {
		t.Run(format.name, func(t *testing.T) {
			for _, size := range []image.Point{sr.Size(), image.Pt(39, 25)} {
				var cache draw.FloydSteinbergCache
				opts := &draw.BlitOptions{Dither: draw.DitherFloydSteinberg, DiffusionCache: &cache}
				replay := &draw.BlitOptions{Dither: draw.DitherFloydSteinberg}
				dr := image.Rectangle{Max: size}
				cold, full := format.new(size.X, size.Y), format.new(size.X, size.Y)
				draw.Blit(full, dr, source, sr, replay)
				draw.Blit(cold, dr, source, sr, opts)
				assertSameFrame(t, "first cached render", cold, full)

				// A non-byte-aligned translation must leave adjacent packed
				// pixels intact when only the exposed strips are redrawn.
				dr = dr.Add(image.Pt(-5, -3))
				tiled, want := format.new(27, 21), format.new(27, 21)
				tiled.Fill(color.White)
				want.Fill(color.White)
				for _, clip := range []image.Rectangle{
					image.Rect(16, 2, 24, 21), image.Rect(0, 14, 27, 21), image.Rect(4, 6, 21, 10),
				} {
					replay.Clip, opts.Clip = &clip, &clip
					draw.Blit(want, dr, source, sr, replay)
					draw.Blit(tiled, dr, source, sr, opts)
				}
				assertSameFrame(t, "warm clipped scroll redraw", tiled, want)
			}
		})
	}
}

func TestFloydSteinbergCacheUpdatesAfterSourceChanges(t *testing.T) {
	var cache draw.FloydSteinbergCache
	src := blitGradient(image.Rect(0, 0, 38, 30))
	opts := &draw.BlitOptions{Dither: draw.DitherFloydSteinberg, DiffusionCache: &cache}
	want := &draw.BlitOptions{Dither: draw.DitherFloydSteinberg}
	type nonComparableImage struct {
		image.Image
		_ [0]func()
	}
	definedSrc := nonComparableImage{Image: src}
	other := blitGradient(src.Bounds())
	for _, update := range []struct {
		name   string
		source image.Image
		rect   image.Rectangle
		size   image.Point
		format func(int, int) blitFrame
	}{
		{"initial", src, src.Bounds(), image.Pt(20, 13), blitFormats[1].new},
		{"mutated", src, src.Bounds(), image.Pt(20, 13), blitFormats[1].new},
		{"destination size", src, src.Bounds(), image.Pt(23, 13), blitFormats[1].new},
		{"source rectangle", src, src.Bounds().Inset(3), image.Pt(23, 13), blitFormats[1].new},
		{"destination format", src, src.Bounds().Inset(3), image.Pt(23, 13), blitFormats[0].new},
		{"source identity", other, src.Bounds().Inset(3), image.Pt(23, 13), blitFormats[0].new},
		{"non-comparable source", definedSrc, src.Bounds(), image.Pt(20, 13), blitFormats[1].new},
	} {
		t.Run(update.name, func(t *testing.T) {
			got, expected := update.format(update.size.X, update.size.Y), update.format(update.size.X, update.size.Y)
			if update.name == "mutated" {
				draw.Blit(got, got.Bounds(), src, update.rect, opts)
				before := bytes.Clone(got.PixelView().Pix)
				draw.Draw(src, image.Rect(4, 5, 31, 24), image.NewUniform(color.RGBA{R: 253, G: 95, B: 57, A: 255}), image.Point{}, draw.Src)
				cache.Reset()
				draw.Blit(got, got.Bounds(), src, update.rect, opts)
				if bytes.Equal(got.PixelView().Pix, before) {
					t.Fatal("reset redraw still contains the old source pixels")
				}
			}
			draw.Blit(got, got.Bounds(), update.source, update.rect, opts)
			draw.Blit(expected, expected.Bounds(), update.source, update.rect, want)
			assertSameFrame(t, "redraw with new cache input", got, expected)
		})
	}
}

func BenchmarkBlitFloydSteinbergCache(b *testing.B) {
	for _, scaled := range []struct {
		name string
		size image.Point
	}{
		{"SameSize", image.Pt(256, 64)},
		{"Downscale", image.Pt(512, 128)},
	} {
		src := blitGradient(image.Rectangle{Max: scaled.size})
		dst := pixel.NewCRGB16Image(256, 64)
		for _, state := range []string{"Uncached", "Cold", "Warm"} {
			for _, region := range []struct {
				name string
				clip *image.Rectangle
			}{
				{"Full256x64", nil},
				{"Strip8x64", new(image.Rect(248, 0, 256, 64))},
			} {
				b.Run(scaled.name+"/"+state+"/"+region.name, func(b *testing.B) {
					cache := &draw.FloydSteinbergCache{}
					opts := &draw.BlitOptions{Dither: draw.DitherFloydSteinberg, Clip: region.clip}
					if state != "Uncached" {
						opts.DiffusionCache = cache
					}
					if state == "Warm" {
						draw.Blit(dst, dst.Bounds(), src, src.Bounds(), opts)
					}
					b.ReportAllocs()
					for b.Loop() {
						if state == "Cold" {
							cache.Reset()
						}
						draw.Blit(dst, dst.Bounds(), src, src.Bounds(), opts)
					}
				})
			}
		}
	}
}
