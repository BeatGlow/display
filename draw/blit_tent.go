package draw

// Expansion converts bytes to the full-range 16-bit values stored as float64.
// The horizontal pass stores normalized float64 RGBA.
// The vertical pass filters those values and packs the final uint8 RGBA.
type tentExpandKernel func(dst *[4]float64, src *byte, size int)
type tentYCbCrExpandKernel func(dst *[4]float64, y, cb, cr *byte, pixels, chromaX int)
type tentHorizontalKernel func(dst, src *[4]float64, spans *tentSpan, weights *float64, width int)
type tentVerticalKernel func(dst *byte, rows **[4]float64, weights *float64, taps, width int, inverse float64)
