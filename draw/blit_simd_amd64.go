//go:build !purego

package draw

import "github.com/BeatGlow/display/pixel"

func orderedRGBKernel() packedBlitKernel { return nil }

func orderedGrayKernel(format pixel.PixelFormat) packedBlitKernel {
	switch format {
	case pixel.FormatGray4, pixel.FormatMonoLSB, pixel.FormatMonoVerticalLSB:
		return blitGraySSE2
	default:
		return nil
	}
}

//go:noescape
func blitGraySSE2(dst, src, ranks *byte, pixels, phase, flags int)
