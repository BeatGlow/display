package draw

import (
	"encoding/binary"
	"image"
	"image/color"
	"image/draw"

	"github.com/BeatGlow/display/pixel"
)

// Surface wraps a draw.Image with packed row operations for software rendering.
// Renderers can use Image for standard drawing and use rows for hot loops.
// The image's bounds, stride and backing storage must stay fixed while it is wrapped.
type Surface struct {
	img    Image
	bounds image.Rectangle
	pix    []byte
	stride int
	layout surfaceLayout
}

type surfaceLayout struct {
	red, green, blue, extra uint
	rgbOffset, alpha        uint8
}

var rgbaLayout = surfaceLayout{red: 0, green: 8, blue: 16, extra: 24, alpha: 255}

// RGBASurface wraps an RGBA image and shares its storage.
func RGBASurface(img *image.RGBA) Surface {
	return Surface{img: img, bounds: img.Bounds(), pix: img.Pix, stride: img.Stride, layout: rgbaLayout}
}

// XRGBSurface wraps an XRGB8888 image and shares its storage.
func XRGBSurface(img *pixel.XRGB8888Image) Surface {
	layout := surfaceLayout{red: 16, green: 8, blue: 0, extra: 24}
	if binary.NativeEndian.Uint32([]byte{1, 0, 0, 0}) != 1 {
		layout = surfaceLayout{red: 8, green: 16, blue: 24, rgbOffset: 1}
	}
	return Surface{img: img, bounds: img.Bounds(), pix: img.Pix, stride: img.Stride, layout: layout}
}

// Image returns the wrapped image for use with standard drawing operations.
func (s Surface) Image() Image { return s.img }

// Bounds returns the drawing bounds of the surface.
func (s Surface) Bounds() image.Rectangle { return s.bounds }

// NewCompatible allocates a surface with the same bounds and pixel layout.
func (s Surface) NewCompatible() Surface {
	if s.layout == rgbaLayout {
		return RGBASurface(image.NewRGBA(s.Bounds()))
	}
	return XRGBSurface(pixel.NewXRGB8888(s.Bounds()))
}

// Encode packs a color for Set and Fill operations on this surface's rows.
// The RGB components of c are premultiplied, as in color.RGBA.
func (s Surface) Encode(c color.RGBA) uint32 {
	layout := s.layout
	return uint32(c.R)<<layout.red | uint32(c.G)<<layout.green | uint32(c.B)<<layout.blue |
		uint32(c.A&layout.alpha)<<layout.extra
}

// SetRGBA sets one pixel, clipping coordinates outside the surface.
func (s Surface) SetRGBA(x, y int, c color.RGBA) {
	bounds := s.Bounds()
	if image.Pt(x, y).In(bounds) {
		s.Row(y).Set(x-bounds.Min.X, s.Encode(c))
	}
}

// FillRect replaces the pixels in r with c, clipping r to the surface.
func (s Surface) FillRect(r image.Rectangle, c color.RGBA) {
	bounds := s.Bounds()
	r = r.Intersect(bounds)
	if r.Empty() {
		return
	}
	ink := s.Encode(c)
	start, end := (r.Min.X-bounds.Min.X)*4, (r.Max.X-bounds.Min.X)*4
	for y := r.Min.Y; y < r.Max.Y; y++ {
		offset := (y - bounds.Min.Y) * s.stride
		row := s.pix[offset+start : offset+end]
		binary.LittleEndian.PutUint32(row, ink)
		for n := 4; n < len(row); {
			n += copy(row[n:], row[:n])
		}
	}
}

// CopyFrom copies a frame into this surface, aligning their upper-left
// corners. Source and destination may be the same surface or disjoint.
func (s Surface) CopyFrom(src Surface) {
	bounds, source := s.Bounds(), src.Bounds()
	if s.layout != src.layout {
		draw.Draw(s.img, bounds, src.img, source.Min, draw.Src)
		return
	}
	width, height := min(bounds.Dx(), source.Dx())*4, min(bounds.Dy(), source.Dy())
	if width == 0 || height == 0 {
		return
	}
	if width == s.stride && width == src.stride {
		copy(s.pix[:width*height], src.pix[:width*height])
		return
	}
	for y := range height {
		di, si := y*s.stride, y*src.stride
		copy(s.pix[di:di+width], src.pix[si:si+width])
	}
}

// Row borrows the pixels at y, which must be within the surface's bounds.
func (s Surface) Row(y int) SurfaceRow {
	bounds := s.Bounds()
	start := (y - bounds.Min.Y) * s.stride
	return SurfaceRow{pix: s.pix[start : start+bounds.Dx()*4], rgb: int(s.layout.rgbOffset)}
}

// SurfaceRow contains one row of pixels. Its methods take offsets relative to
// the left edge, in the range [0, width).
type SurfaceRow struct {
	pix []byte
	rgb int
}

// Set replaces a pixel with a color encoded by the parent surface.
func (r SurfaceRow) Set(x int, ink uint32) {
	binary.LittleEndian.PutUint32(r.pix[x*4:], ink)
}

// BlendOpaque composites encoded opaque ink with the given coverage over an
// opaque destination using 8-bit source-over arithmetic.
func (r SurfaceRow) BlendOpaque(x int, ink uint32, coverage uint8) {
	i := x * 4
	p := r.pix[i+r.rgb : i+r.rgb+3]
	rgb := ink >> (r.rgb * 8)
	a, inverse := uint16(coverage), uint16(255-coverage)
	p[0] = uint8((uint16(uint8(rgb))*a + uint16(p[0])*inverse) / 255)
	p[1] = uint8((uint16(uint8(rgb>>8))*a + uint16(p[1])*inverse) / 255)
	p[2] = uint8((uint16(uint8(rgb>>16))*a + uint16(p[2])*inverse) / 255)
}
