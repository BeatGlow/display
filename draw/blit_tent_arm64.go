//go:build !purego

package draw

func tentKernels() (tentExpandKernel, tentHorizontalKernel, tentVerticalKernel) {
	return tentExpandNEON, tentHorizontalNEON, tentVerticalNEON
}

func tentNRGBAKernel() tentExpandKernel { return tentExpandNRGBANEON }

func tentYCbCrKernel() tentYCbCrExpandKernel { return tentExpandYCbCrNEON }

//go:noescape
func tentExpandYCbCrNEON(dst *[4]float64, y, cb, cr *byte, pixels, chromaX int)

//go:noescape
func tentExpandNRGBANEON(dst *[4]float64, src *byte, size int)

//go:noescape
func tentExpandNEON(dst *[4]float64, src *byte, size int)

//go:noescape
func tentHorizontalNEON(dst, src *[4]float64, spans *tentSpan, weights *float64, width int)

//go:noescape
func tentVerticalNEON(dst *byte, rows **[4]float64, weights *float64, taps, width int, inverse float64)
