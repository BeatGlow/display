// The tent-filter arithmetic follows golang.org/x/image/draw, copyright 2015
// The Go Authors. See the BSD license notice in the repository's LICENSE.md.

package draw

import (
	"image"
	"image/color"
	"math"

	xdraw "golang.org/x/image/draw"
)

// resampleBlit limits the separable tent filter's intermediate image to the
// columns and source rows needed by a small redraw. All filter centers are
// expressed in the original transform so that the clip cannot change a pixel.
func resampleBlit(dst *image.RGBA, dr image.Rectangle, src image.Image, sr image.Rectangle) {
	clip := dst.Bounds().Sub(dr.Min)
	_, uniform := src.(*image.Uniform)
	if uniform || (clip.Dx() > dr.Dx()/2 && clip.Dy() > dr.Dy()/2) {
		xdraw.BiLinear.Scale(dst, dr, src, sr, xdraw.Src, nil)
		return
	}

	xSpans, xWeights := tentSpans(clip.Min.X, clip.Max.X, dr.Dx(), sr.Dx())
	ySpans, yWeights := tentSpans(clip.Min.Y, clip.Max.Y, dr.Dy(), sr.Dy())
	firstRow := ySpans[0].first
	last := ySpans[len(ySpans)-1]
	rowCount := last.first + last.end - last.start - firstRow
	width := clip.Dx()
	horizontal := make([][4]float64, width*rowCount)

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
		switch im.SubsampleRatio {
		case image.YCbCrSubsampleRatio444, image.YCbCrSubsampleRatio422, image.YCbCrSubsampleRatio420, image.YCbCrSubsampleRatio440:
			opaque = true
		}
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
			normalize := span.inverse / 0xffff
			row[x] = [4]float64{r * normalize, g * normalize, b * normalize, a * normalize}
			if opaque {
				row[x][3] = 1
			}
		}
	}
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
	kernel := xdraw.BiLinear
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
