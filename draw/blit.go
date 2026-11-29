package draw

import (
	"image"
	"image/color"

	"golang.org/x/image/draw"

	"github.com/BeatGlow/display/pixel"
)

// DitherMode selects how a blit quantizes colors for a low-depth destination.
type DitherMode uint8

const (
	// DitherNone uses the destination's standard color conversion.
	DitherNone DitherMode = iota
	// DitherNearest rounds to the nearest representable channel or gray level.
	DitherNearest
	// DitherBlueNoise uses a fixed threshold tile anchored at the image origin.
	DitherBlueNoise
	// DitherFloydSteinberg diffuses error across the image in alternating directions.
	DitherFloydSteinberg
)

// BlitOptions controls an individual [Blit].
type BlitOptions struct {
	Dither DitherMode

	// Clip limits writes without changing the image transform or dither origin.
	// A nil Clip uses the entire destination rectangle.
	Clip *image.Rectangle

	// DiffusionCache optionally reuses a packed Floyd–Steinberg render across
	// clips and translations. Call Reset after changing the source pixels.
	DiffusionCache *FloydSteinbergCache
}

// Blit replaces pixels in dr with the source region sr, which must be within
// src.Bounds(). When their sizes differ, Blit resamples with a tent filter.
// A nil opts uses standard conversion and the entire destination rectangle,
// clipped to dst.Bounds().
// Alpha is handled as in [Src]: packed opaque destinations receive the
// premultiplied color, equivalent to compositing over black.
//
// Dither modes apply to packed RGB/BGR555, RGB/BGR565, Mono, Gray2, Gray3Level,
// and Gray4 destinations. Other color models use standard conversion. Source
// and destination storage must not overlap when scaling or applying a dither mode.
//
// Keep dr and sr at their full image extents when repainting a subregion,
// using Clip to select that region. For scrolling, translate dr and keep sr
// fixed. Without a DiffusionCache, Floyd–Steinberg replays preceding diffusion
// through the last row written.
func Blit(dst Image, dr image.Rectangle, src image.Image, sr image.Rectangle, opts *BlitOptions) {
	if opts == nil {
		opts = &BlitOptions{}
	}
	write := dr.Intersect(dst.Bounds())
	if opts.Clip != nil {
		write = write.Intersect(*opts.Clip)
	}
	if write.Empty() || sr.Empty() || !sr.In(src.Bounds()) {
		return
	}

	model := dst.ColorModel()
	ramps := blitRamps(model)
	scaled := dr.Size() != sr.Size()
	if opts.Dither == DitherNone || opts.Dither > DitherFloydSteinberg || ramps[0] == nil {
		if scaled {
			samples := image.NewRGBA(write)
			resampleBlit(samples, dr, src, sr)
			Draw(dst, write, samples, write.Min, Src)
		} else {
			Draw(dst, write, src, sr.Min.Add(write.Min.Sub(dr.Min)), Src)
		}
		return
	}

	read := write
	if opts.Dither == DitherFloydSteinberg {
		if cache := opts.DiffusionCache; cache != nil && cache.blit(dst, dr, src, sr, write, model) {
			return
		}
		read = dr
		read.Max.Y = write.Max.Y
	}
	rgba, direct := src.(*image.RGBA)
	origin := sr.Min.Add(read.Min.Sub(dr.Min))
	if scaled || !direct {
		rgba = image.NewRGBA(read)
		origin = read.Min
		if scaled {
			resampleBlit(rgba, dr, src, sr)
		} else {
			draw.Draw(rgba, read, src, sr.Min.Add(read.Min.Sub(dr.Min)), draw.Src)
		}
	}

	target := blitTarget{image: dst, gray: ramps[1] == nil}
	if packed, ok := dst.(pixel.FastImage); ok {
		if opts.Dither != DitherFloydSteinberg {
			view := packed.PixelView()
			if view.Bounds == dst.Bounds() {
				phase := read.Min.Sub(dr.Min)
				if !target.gray && supported16Bit(view) {
					table := &rgbBlitLookups[view.Format]
					if table.green == ramps[1] {
						blitPackedRGB(view, rgba, origin, read, phase, opts.Dither, table)
						return
					}
				}
				if target.gray {
					if kernel := orderedGrayKernel(view.Format); kernel != nil {
						writer, valid := pixel.NewPackedWriter(packed)
						if valid && blitPackedGray(kernel, view, writer, rgba, origin, read, phase, opts.Dither, ramps[0]) {
							return
						}
					}
				}
			}
		}
		target.packed, target.fast = pixel.NewPackedWriter(packed)
		target.fast = target.fast && target.packed.Bounds() == dst.Bounds()
	}
	if opts.Dither == DitherFloydSteinberg {
		diffuseBlit(target, rgba, origin, read, write, ramps)
		return
	}
	for y := range read.Dy() {
		row := rgba.Pix[rgba.PixOffset(origin.X, origin.Y+y):][:read.Dx()*4]
		destY := read.Min.Y + y
		for x := range read.Dx() {
			destX := read.Min.X + x
			rank := nearestBlitRank
			if opts.Dither == DitherBlueNoise {
				rank = blueNoiseRank(destX-dr.Min.X, destY-dr.Min.Y)
			}
			sample := row[x*4:][:3]
			if target.gray {
				target.putGray(destX, destY, ramps[0].quantize(luma(sample), rank))
			} else {
				target.putRGB(destX, destY, color.RGBA{
					R: ramps[0].quantize(sample[0], rank),
					G: ramps[1].quantize(sample[1], rank),
					B: ramps[2].quantize(sample[2], rank),
					A: 255,
				})
			}
		}
	}
}

// Rank 127 rounds fractions of one half or more up.
const nearestBlitRank = 127

type blitTarget struct {
	image      Image
	packed     pixel.PackedWriter
	fast, gray bool
}

func (t blitTarget) putGray(x, y int, value uint8) {
	if t.fast {
		t.packed.SetGray(x, y, value)
	} else {
		t.image.Set(x, y, color.Gray{Y: value})
	}
}

func (t blitTarget) putRGB(x, y int, value color.RGBA) {
	if t.fast {
		t.packed.SetRGBA(x, y, value)
	} else {
		t.image.Set(x, y, value)
	}
}

func luma(rgb []byte) uint8 {
	r, g, b := uint32(rgb[0]), uint32(rgb[1]), uint32(rgb[2])
	return uint8((19595*r + 38470*g + 7471*b + 32768) >> 16)
}

type blitRamp struct {
	bands   [256]blitBand
	nearest [255*16 + 1]uint8
}

type blitBand struct {
	low, high uint8
	threshold uint16
}

func newBlitRamp(levels []uint8) (r blitRamp) {
	for i, high := range levels[1:] {
		low := levels[i]
		for v := int(low); v < int(high); v++ {
			r.bands[v] = blitBand{low, high, uint16((v - int(low)) * 256 / (int(high) - int(low)))}
		}
		for v := int(low) * 16; v < int(high)*16; v++ {
			r.nearest[v] = low
			if v >= (int(low)+int(high))*8 {
				r.nearest[v] = high
			}
		}
	}
	r.bands[255] = blitBand{low: 255, high: 255}
	r.nearest[255*16] = 255
	return r
}

func (r *blitRamp) quantize(value uint8, rank int) uint8 {
	band := r.bands[value]
	if rank < int(band.threshold) {
		return band.high
	}
	return band.low
}

func rgbLevels(bits int) []uint8 {
	levels := make([]uint8, 1<<bits)
	for i := range levels {
		levels[i] = uint8(i<<(8-bits) | i>>(2*bits-8))
	}
	return levels
}

var (
	blitMono  = newBlitRamp([]uint8{0, 255})
	blitGray2 = newBlitRamp([]uint8{0, 85, 170, 255})
	blitGray3 = newBlitRamp([]uint8{0, 128, 255})
	blitGray4 = newBlitRamp(rgbLevels(4))
	blitRGB5  = newBlitRamp(rgbLevels(5))
	blitRGB6  = newBlitRamp(rgbLevels(6))
)

func blitRamps(model color.Model) [3]*blitRamp {
	switch model {
	case pixel.MonoModel:
		return [3]*blitRamp{&blitMono}
	case pixel.Gray2Model:
		return [3]*blitRamp{&blitGray2}
	case pixel.Gray3LevelModel:
		return [3]*blitRamp{&blitGray3}
	case pixel.Gray4Model:
		return [3]*blitRamp{&blitGray4}
	case pixel.CRGB15Model, pixel.CBGR15Model:
		return [3]*blitRamp{&blitRGB5, &blitRGB5, &blitRGB5}
	case pixel.CRGB16Model, pixel.CBGR16Model:
		return [3]*blitRamp{&blitRGB5, &blitRGB6, &blitRGB5}
	default:
		return [3]*blitRamp{}
	}
}

func diffuseBlit(dst blitTarget, src *image.RGBA, origin image.Point, read, write image.Rectangle, ramps [3]*blitRamp) {
	width := read.Dx()
	channels := 3
	if dst.gray {
		channels = 1
	}
	stride := (width + 2) * channels
	rows := make([]int16, 2*stride)
	current, next := rows[:stride], rows[stride:]
	for y := range read.Dy() {
		clear(next)
		row := src.Pix[src.PixOffset(origin.X, origin.Y+y):][:width*4]
		start, end, direction := 0, width, 1
		if y&1 != 0 {
			start, end, direction = width-1, -1, -1
		}
		destY := read.Min.Y + y
		for x := start; x != end; x += direction {
			i, step := (x+1)*channels, direction*channels
			sample := row[x*4:][:3]
			destX := read.Min.X + x
			visible := destY >= write.Min.Y && destX >= write.Min.X && destX < write.Max.X
			if dst.gray {
				value := diffuseChannel(current, next, i, step, luma(sample), ramps[0])
				if visible {
					dst.putGray(destX, destY, value)
				}
			} else {
				r := diffuseChannel(current, next, i, step, sample[0], ramps[0])
				g := diffuseChannel(current, next, i+1, step, sample[1], ramps[1])
				b := diffuseChannel(current, next, i+2, step, sample[2], ramps[2])
				if visible {
					dst.putRGB(destX, destY, color.RGBA{R: r, G: g, B: b, A: 255})
				}
			}
		}
		current, next = next, current
	}
}

func diffuseChannel(current, next []int16, i, step int, value uint8, ramp *blitRamp) uint8 {
	adjusted := int(value)*16 + int(current[i])
	quantized := ramp.nearest[min(max(adjusted, 0), 255*16)]
	err := adjusted - int(quantized)*16
	current[i+step] += int16(err * 7 / 16)
	next[i-step] += int16(err * 3 / 16)
	next[i] += int16(err * 5 / 16)
	next[i+step] += int16(err / 16)
	return quantized
}
