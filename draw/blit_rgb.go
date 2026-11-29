package draw

import (
	"image"

	"github.com/BeatGlow/display/pixel"
)

// The three table lookups produce the pre-shifted parts of a packed pixel.
type rgbBlitRow struct {
	red, green, blue [256]uint16
}

type rgbBlitLookup struct {
	green *blitRamp
	ranks [256]*rgbBlitRow
}

func newRGBBlitLookup(format pixel.PixelFormat, green *blitRamp) (lookup rgbBlitLookup) {
	lookup.green = green
	var last *rgbBlitRow
	for rank := range lookup.ranks {
		var row rgbBlitRow
		for sample := range 256 {
			five := blitRGB5.quantize(uint8(sample), rank)
			row.red[sample] = rgbaWord(format, five, 0, 0)
			row.green[sample] = rgbaWord(format, 0, green.quantize(uint8(sample), rank), 0)
			row.blue[sample] = rgbaWord(format, 0, 0, five)
		}
		// RGB555 and RGB565 have few distinct quantization thresholds. Share
		// identical rows to keep the blue-noise lookups in a small working set.
		if last == nil || row != *last {
			last = new(rgbBlitRow)
			*last = row
		}
		lookup.ranks[rank] = last
	}
	return lookup
}

var rgbBlitLookups = [...]rgbBlitLookup{
	pixel.FormatCBGR15: newRGBBlitLookup(pixel.FormatCBGR15, &blitRGB5),
	pixel.FormatCBGR16: newRGBBlitLookup(pixel.FormatCBGR16, &blitRGB6),
	pixel.FormatCRGB15: newRGBBlitLookup(pixel.FormatCRGB15, &blitRGB5),
	pixel.FormatCRGB16: newRGBBlitLookup(pixel.FormatCRGB16, &blitRGB6),
}

func blitPackedRGB(dst pixel.PixelView, src *image.RGBA, origin image.Point, r image.Rectangle, phase image.Point, mode DitherMode, table *rgbBlitLookup) {
	if kernel := orderedRGBKernel(); kernel != nil && r.Dx() >= 8 {
		if flags, ok := rgbKernelFlags(dst); ok {
			prefix := r.Dx() &^ 7
			xOffset := 2 * (r.Min.X - dst.Bounds.Min.X)
			yOffset := r.Min.Y - dst.Bounds.Min.Y
			for y := range r.Dy() {
				s := src.Pix[src.PixOffset(origin.X, origin.Y+y):][:prefix*4]
				d := dst.Pix[(yOffset+y)*dst.Stride+xOffset:][:prefix*2]
				ranks := blitRankRow(mode, phase.Y+y)
				kernel(&d[0], &s[0], &ranks[0], prefix, phase.X, flags)
			}
			if prefix == r.Dx() {
				return
			}
			r.Min.X += prefix
			origin.X += prefix
			phase.X += prefix
		}
	}
	blitPackedRGBScalar(dst, src, origin, r, phase, mode, table)
}

func blitPackedRGBScalar(dst pixel.PixelView, src *image.RGBA, origin image.Point, r image.Rectangle, phase image.Point, mode DitherMode, table *rgbBlitLookup) {
	width := r.Dx()
	xOffset := 2 * (r.Min.X - dst.Bounds.Min.X)
	yOffset := r.Min.Y - dst.Bounds.Min.Y
	for y := range r.Dy() {
		s := src.Pix[src.PixOffset(origin.X, origin.Y+y):][:width*4]
		d := dst.Pix[(yOffset+y)*dst.Stride+xOffset:][:width*2]
		if mode == DitherNearest {
			colors := table.ranks[nearestBlitRank]
			for i := range width {
				rgba := s[4*i:][:3]
				word := colors.red[rgba[0]] | colors.green[rgba[1]] | colors.blue[rgba[2]]
				dst.Order.PutUint16(d[2*i:], word)
			}
		} else {
			ranks := blueNoiseRow(phase.Y + y)
			for i := range width {
				rgba := s[4*i:][:3]
				colors := table.ranks[ranks[(phase.X+i)&63]]
				word := colors.red[rgba[0]] | colors.green[rgba[1]] | colors.blue[rgba[2]]
				dst.Order.PutUint16(d[2*i:], word)
			}
		}
	}
}
