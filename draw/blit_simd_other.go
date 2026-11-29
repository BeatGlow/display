//go:build purego || (!amd64 && !arm64)

package draw

import "github.com/BeatGlow/display/pixel"

func orderedRGBKernel() packedBlitKernel                   { return nil }
func orderedGrayKernel(pixel.PixelFormat) packedBlitKernel { return nil }
