// The tent-filter arithmetic follows golang.org/x/image/draw, copyright 2015
// The Go Authors. See the BSD license notice in the repository's LICENSE.md.

package draw

import (
	"image"
	"image/color"
	"math"

	"golang.org/x/image/draw"
)

// resampleBlit limits the separable tent filter's intermediate image to the
// columns and source rows needed by a small redraw. All filter centers are
// expressed in the original transform so that the clip cannot change a pixel.
func resampleBlit(dst *image.RGBA, dr image.Rectangle, src image.Image, sr image.Rectangle) {
	clip := dst.Bounds().Sub(dr.Min)
	_, uniform := src.(*image.Uniform)
	source, supported := tentSourceFor(src)
	expandKernel, horizontalKernel, verticalKernel := tentKernels()
	native := supported && expandKernel != nil
	if uniform || (!native && clip.Dx() > dr.Dx()/2 && clip.Dy() > dr.Dy()/2) {
		draw.BiLinear.Scale(dst, dr, src, sr, draw.Src, nil)
		return
	}

	xSpans, xWeights := tentSpans(clip.Min.X, clip.Max.X, dr.Dx(), sr.Dx())
	ySpans, yWeights := tentSpans(clip.Min.Y, clip.Max.Y, dr.Dy(), sr.Dy())
	for i := range xSpans {
		xSpans[i].inverse /= 0xffff
	}
	if native {
		tentSIMDSource(dst, source, sr, xSpans, ySpans, xWeights, yWeights, expandKernel, horizontalKernel, verticalKernel)
		return
	}

	firstRow := ySpans[0].first
	last := ySpans[len(ySpans)-1]
	rowCount := last.first + last.end - last.start - firstRow
	width := clip.Dx()
	horizontal := make([][4]float64, width*rowCount)

	tentHorizontalScalar(horizontal, width, firstRow, rowCount, src, sr, xSpans, xWeights)
	tentVerticalScalar(dst, horizontal, width, firstRow, ySpans, yWeights)
}

func tentSIMDSource(dst *image.RGBA, src tentSource, sr image.Rectangle, xSpans, ySpans []tentSpan, xWeights, yWeights []float64, expand tentExpandKernel, horizontal tentHorizontalKernel, vertical tentVerticalKernel) {
	firstColumn := xSpans[0].first
	last := xSpans[len(xSpans)-1]
	columns := last.first + last.end - last.start - firstColumn
	for i := range xSpans {
		xSpans[i].first -= firstColumn
	}
	expanded := make([][4]float64, columns)
	width := len(xSpans)
	maxRows := 0
	for _, span := range ySpans {
		maxRows = max(maxRows, span.end-span.start)
	}
	// Vertical spans advance monotonically. Keep the overlapping
	// horizontal rows in a ring and pass them in source order.
	ring := make([][4]float64, maxRows*width)
	rows := make([]*[4]float64, maxRows)
	nrgba := tentNRGBAKernel()
	ycbcr := tentYCbCrKernel()
	next := ySpans[0].first
	for y, span := range ySpans {
		taps := span.end - span.start
		for next = max(next, span.first); next < span.first+taps; next++ {
			point := image.Pt(sr.Min.X+firstColumn, sr.Min.Y+next)
			src.expand(expanded, point, expand, nrgba, ycbcr)
			row := ring[next%maxRows*width:][:width]
			horizontal(&row[0], &expanded[0], &xSpans[0], &xWeights[0], width)
			if src.opaque {
				for i := range row {
					row[i][3] = 1 // Match x/image/draw's opaque YCbCr horizontal paths.
				}
			}
		}
		for i := range taps {
			rows[i] = &ring[(span.first+i)%maxRows*width]
		}
		vertical(&dst.Pix[y*dst.Stride], &rows[0], &yWeights[span.start], taps, width, span.inverse)
	}
}

func tentHorizontalScalar(horizontal [][4]float64, width, firstRow, rowCount int, src image.Image, sr image.Rectangle, xSpans []tentSpan, xWeights []float64) {
	sample := func(x, y int) color.RGBA64 {
		r, g, b, a := src.At(x, y).RGBA()
		return color.RGBA64{R: uint16(r), G: uint16(g), B: uint16(b), A: uint16(a)}
	}
	if img, ok := src.(image.RGBA64Image); ok {
		sample = img.RGBA64At
	}
	opaque := false
	switch im := src.(type) {
	case *image.Gray:
		opaque = true
	case *image.YCbCr:
		_, opaque = tentYCbCrLayout(im.SubsampleRatio)
	}
	for y := range rowCount {
		row := horizontal[y*width:][:width]
		for x, span := range xSpans {
			var r, g, b, a float64
			for i, weight := range xWeights[span.start:span.end] {
				p := sample(sr.Min.X+span.first+i, sr.Min.Y+firstRow+y)
				// Keep the rounding order of x/image/draw, including on FMA targets.
				r += float64(float64(p.R) * weight)
				g += float64(float64(p.G) * weight)
				b += float64(float64(p.B) * weight)
				a += float64(float64(p.A) * weight)
			}
			normalize := span.inverse
			row[x] = [4]float64{r * normalize, g * normalize, b * normalize, a * normalize}
			if opaque {
				row[x][3] = 1
			}
		}
	}
}

func tentVerticalScalar(dst *image.RGBA, horizontal [][4]float64, width, firstRow int, ySpans []tentSpan, yWeights []float64) {
	for y, span := range ySpans {
		row := dst.Pix[y*dst.Stride:][:width*4]
		start := (span.first - firstRow) * width
		for x := range width {
			var r, g, b, a float64
			for i, weight := range yWeights[span.start:span.end] {
				p := horizontal[start+i*width+x]
				r += float64(p[0] * weight)
				g += float64(p[1] * weight)
				b += float64(p[2] * weight)
				a += float64(p[3] * weight)
			}
			d := row[4*x:][:4]
			d[0] = tentByte(min(r, a) * span.inverse)
			d[1] = tentByte(min(g, a) * span.inverse)
			d[2] = tentByte(min(b, a) * span.inverse)
			d[3] = tentByte(a * span.inverse)
		}
	}
}

type tentSpan struct {
	first, start, end int
	inverse           float64
}

func tentSpans(start, end, dstSize, srcSize int) ([]tentSpan, []float64) {
	ratio := float64(srcSize) / float64(dstSize)
	kernel := draw.BiLinear
	stretch := max(1, ratio)
	radius, argument := kernel.Support*stretch, 1/stretch
	spans := make([]tentSpan, end-start)
	weights := make([]float64, 0, 2*len(spans))
	for i := range spans {
		center := float64((float64(start+i)+0.5)*ratio) - 0.5
		left := max(0, int(math.Floor(center-radius)))
		right := min(srcSize, int(math.Ceil(center+radius)))
		from := len(weights)
		first, total := left, 0.0
		for x := left; x < right; x++ {
			distance := math.Abs((center - float64(x)) * argument)
			if distance >= kernel.Support {
				continue
			}
			weight := kernel.At(distance)
			if weight == 0 {
				continue
			}
			if len(weights) == from {
				first = x
			}
			total += weight
			weights = append(weights, weight)
		}
		spans[i] = tentSpan{first: first, start: from, end: len(weights), inverse: 1 / total}
	}
	return spans, weights
}

func tentByte(value float64) uint8 {
	rounded := int32(float64(0xffff*value) + 0.5)
	return uint8(min(max(rounded, 0), 0xffff) >> 8)
}
