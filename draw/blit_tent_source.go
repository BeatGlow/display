package draw

import "image"

type tentSource struct {
	rgba    *image.RGBA
	nrgba   *image.NRGBA
	ycbcr   *image.YCbCr
	chromaX int  // luma pixels per horizontal chroma sample
	opaque  bool // x/image/draw writes exactly 1 for horizontal alpha
}

func tentSourceFor(src image.Image) (tentSource, bool) {
	switch img := src.(type) {
	case *image.RGBA:
		return tentSource{rgba: img}, true
	case *image.NRGBA:
		return tentSource{nrgba: img}, true
	case *image.YCbCr:
		chromaX, opaque := tentYCbCrLayout(img.SubsampleRatio)
		return tentSource{ycbcr: img, chromaX: chromaX, opaque: opaque}, chromaX != 0
	default:
		return tentSource{}, false
	}
}

func tentYCbCrLayout(ratio image.YCbCrSubsampleRatio) (chromaX int, opaque bool) {
	switch ratio {
	case image.YCbCrSubsampleRatio444, image.YCbCrSubsampleRatio440:
		return 1, true
	case image.YCbCrSubsampleRatio422, image.YCbCrSubsampleRatio420:
		return 2, true
	case image.YCbCrSubsampleRatio411, image.YCbCrSubsampleRatio410:
		return 4, false
	default:
		return 0, false
	}
}

func (s tentSource) expand(dst [][4]float64, at image.Point, rgbaKernel, nrgbaKernel tentExpandKernel, ycbcrKernel tentYCbCrExpandKernel) {
	switch {
	case s.rgba != nil:
		row := s.rgba.Pix[s.rgba.PixOffset(at.X, at.Y):][:4*len(dst)]
		rgbaKernel(&dst[0], &row[0], len(dst))
	case s.nrgba != nil:
		row := s.nrgba.Pix[s.nrgba.PixOffset(at.X, at.Y):][:4*len(dst)]
		prefix := len(dst) &^ 1
		if prefix != 0 {
			nrgbaKernel(&dst[0], &row[0], prefix)
		}
		for i := prefix; i < len(dst); i++ {
			p := row[4*i:][:4]
			a := uint32(p[3]) * 0x101
			// Premultiply before filtering, at the reference's 16-bit precision.
			dst[i] = [4]float64{
				float64(uint32(p[0]) * a / 0xff),
				float64(uint32(p[1]) * a / 0xff),
				float64(uint32(p[2]) * a / 0xff),
				float64(a),
			}
		}
	default:
		s.expandYCbCr(dst, at, ycbcrKernel)
	}
}

func (s tentSource) expandYCbCr(dst [][4]float64, at image.Point, kernel tentYCbCrExpandKernel) {
	if kernel != nil {
		dx := s.chromaX
		prefix := 0
		if dx > 1 && at.X < 0 {
			// Division truncates toward zero for negative coordinates.
			// Use regular groups only once the row reaches x=0.
			if at.X+len(dst) <= 0 {
				s.expandYCbCrScalar(dst, at)
				return
			}
			prefix = -at.X
		}
		prefix += -(at.X + prefix) & (dx - 1)
		block := 8
		if dx == 4 {
			block = 4 // The kernels also accept one final four-pixel chroma group.
		}
		pixels := (len(dst) - prefix) &^ (block - 1)
		if pixels > 0 {
			if prefix != 0 {
				s.expandYCbCrScalar(dst[:prefix], at)
			}
			x := at.X + prefix
			img := s.ycbcr
			y := img.Y[img.YOffset(x, at.Y):][:pixels]
			co := img.COffset(x, at.Y)
			cb, cr := img.Cb[co:][:pixels/dx], img.Cr[co:][:pixels/dx]
			kernel(&dst[prefix], &y[0], &cb[0], &cr[0], pixels, dx)
			end := prefix + pixels
			if end < len(dst) {
				s.expandYCbCrScalar(dst[end:], image.Pt(at.X+end, at.Y))
			}
			return
		}
	}
	s.expandYCbCrScalar(dst, at)
}

func (s tentSource) expandYCbCrScalar(dst [][4]float64, at image.Point) {
	img := s.ycbcr
	luma := img.Y[img.YOffset(at.X, at.Y):][:len(dst)]
	chroma := img.COffset(at.X, at.Y)
	dx := s.chromaX
	count := (at.X+len(dst)-1)/dx - at.X/dx + 1
	cb, cr := img.Cb[chroma:][:count], img.Cr[chroma:][:count]
	if dx == 1 {
		for i := range dst {
			r, g, b := tentChroma(cb[i], cr[i])
			dst[i] = tentYCbCrPixel(luma[i], r, g, b)
		}
		return
	}

	// COffset uses integer division toward zero. The chroma group around
	// x=0 can span both signs when the source has a negative origin.
	x := at.X
	run := dx - x%dx
	if x <= -dx {
		run = 1 - x%dx
	}
	for i := range cb {
		n := min(run, len(dst))
		r, g, b := tentChroma(cb[i], cr[i])
		group := dst[:n]
		for j := range group {
			group[j] = tentYCbCrPixel(luma[j], r, g, b)
		}
		dst, luma = dst[n:], luma[n:]
		x += n
		run = dx
		if x == 1-dx {
			run = 2*dx - 1
		}
	}
}

func tentChroma(cb, cr uint8) (r, g, b int32) {
	u, v := int32(cb)-128, int32(cr)-128
	return 91881 * v, -22554*u - 46802*v, 116130 * u
}

func tentYCbCrPixel(y uint8, r, g, b int32) [4]float64 {
	luma := int32(y) * 0x10101
	return [4]float64{
		float64(min(max((luma+r)>>8, 0), 0xffff)),
		float64(min(max((luma+g)>>8, 0), 0xffff)),
		float64(min(max((luma+b)>>8, 0), 0xffff)),
		0xffff,
	}
}
