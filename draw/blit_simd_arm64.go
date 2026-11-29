//go:build !purego

package draw

import "github.com/BeatGlow/display/pixel"

func orderedRGBKernel() packedBlitKernel { return blitRGBNEON }

func orderedGrayKernel(format pixel.PixelFormat) packedBlitKernel {
	switch format {
	case pixel.FormatGray4, pixel.FormatMonoLSB, pixel.FormatMonoVerticalLSB:
		return blitGrayNEON
	default:
		return nil
	}
}

//go:noescape
func blitRGBNEON(dst, src, ranks *byte, pixels, phase, flags int)

//go:noescape
func blitGrayNEON(dst, src, ranks *byte, pixels, phase, flags int)
