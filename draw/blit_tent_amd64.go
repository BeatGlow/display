//go:build !purego

package draw

func tentKernels() (tentExpandKernel, tentHorizontalKernel, tentVerticalKernel) {
	return tentExpandSSE2, tentHorizontalSSE2, tentVerticalSSE2
}

func tentNRGBAKernel() tentExpandKernel { return tentExpandNRGBASSE2 }

//go:noescape
func tentExpandNRGBASSE2(dst *[4]float64, src *byte, size int)

//go:noescape
func tentExpandSSE2(dst *[4]float64, src *byte, size int)

//go:noescape
func tentHorizontalSSE2(dst, src *[4]float64, spans *tentSpan, weights *float64, width int)

//go:noescape
func tentVerticalSSE2(dst *byte, rows **[4]float64, weights *float64, taps, width int, inverse float64)
