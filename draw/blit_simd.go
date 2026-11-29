package draw

import (
	"encoding/binary"
	"image"

	"github.com/BeatGlow/display/pixel"
)

// A kernel consumes a multiple of eight pixels. Ranks contains two copies of
// one threshold row so a vector can read across a tile boundary.
type packedBlitKernel func(dst, src, ranks *byte, pixels, phase, flags int)

var orderedRanks, uniformRanks = newOrderedRanks()

func newOrderedRanks() (rows [64][128]byte, nearest [128]byte) {
	for y := range rows {
		row := blueNoiseRow(y)
		copy(rows[y][:64], row)
		copy(rows[y][64:], row)
	}
	for i := range nearest {
		nearest[i] = nearestBlitRank
	}
	return
}

func blitRankRow(mode DitherMode, y int) *[128]byte {
	if mode == DitherBlueNoise {
		return &orderedRanks[y&63]
	}
	return &uniformRanks
}

// RGB kernel flags encode RGB565, BGR, and big-endian output, in that order.
func rgbKernelFlags(view pixel.PixelView) (int, bool) {
	var flags int
	switch view.Format {
	case pixel.FormatCRGB16:
		flags = 1
	case pixel.FormatCBGR15:
		flags = 2
	case pixel.FormatCBGR16:
		flags = 3
	}
	switch {
	case sameOrder(view.Order, binary.LittleEndian), sameOrder(view.Order, binary.NativeEndian):
	case sameOrder(view.Order, binary.BigEndian):
		flags |= 4
	default:
		return 0, false
	}
	return flags, true
}

func blitPackedGray(kernel packedBlitKernel, view pixel.PixelView, writer pixel.PackedWriter, src *image.RGBA, origin image.Point, r image.Rectangle, phase image.Point, mode DitherMode, ramp *blitRamp) bool {
	format := view.Format
	pixelsPerByte := 1
	switch format {
	case pixel.FormatGray4:
		if ramp != &blitGray4 {
			return false
		}
		pixelsPerByte = 2
	case pixel.FormatMonoLSB:
		if ramp != &blitMono {
			return false
		}
		pixelsPerByte = 8
	case pixel.FormatMonoVerticalLSB:
		if ramp != &blitMono {
			return false
		}
	default:
		return false
	}
	xLocal := r.Min.X - view.Bounds.Min.X
	prefix := -xLocal & (pixelsPerByte - 1)
	end := prefix + ((r.Dx() - prefix) &^ 7)
	if end <= prefix {
		return false
	}
	for y := range r.Dy() {
		s := src.Pix[src.PixOffset(origin.X, origin.Y+y):][:r.Dx()*4]
		destY := r.Min.Y + y
		rowY := destY - view.Bounds.Min.Y
		flags := int(format)
		if format == pixel.FormatMonoVerticalLSB {
			flags |= 1 << (8 + (rowY & 7))
			rowY >>= 3
		}
		start := rowY*view.Stride + (xLocal+prefix)/pixelsPerByte
		ranks := blitRankRow(mode, phase.Y+y)
		kernel(&view.Pix[start], &s[4*prefix], &ranks[0], end-prefix, phase.X+prefix, flags)
		for x := range prefix {
			gray := ramp.quantize(luma(s[x*4:][:3]), int(ranks[(phase.X+x)&63]))
			writer.SetGray(r.Min.X+x, destY, gray)
		}
		for x := end; x < r.Dx(); x++ {
			gray := ramp.quantize(luma(s[x*4:][:3]), int(ranks[(phase.X+x)&63]))
			writer.SetGray(r.Min.X+x, destY, gray)
		}
	}
	return true
}
