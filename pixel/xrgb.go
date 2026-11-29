package pixel

import (
	"encoding/binary"
	"image"
	"image/color"
)

// XRGB8888Model converts colors to opaque 8-bit RGB. Translucent input is
// composited over black using the premultiplied components of color.Color.
var XRGB8888Model = color.ModelFunc(func(c color.Color) color.Color {
	r, g, b, _ := c.RGBA()
	return color.RGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: 255}
})

// XRGB8888Image is an opaque image with native-endian 0x00RRGGBB words.
// In memory the bytes are B, G, R, X on little-endian systems and X, R, G, B
// on big-endian systems. Reads ignore X and writes set it to zero. The first
// word corresponds to Rect.Min, and Stride is the byte distance between rows.
type XRGB8888Image struct {
	Buffer
}

// NewXRGB8888 allocates an opaque black image with the given bounds.
func NewXRGB8888(bounds image.Rectangle) *XRGB8888Image {
	rgba := image.NewRGBA(bounds)
	return &XRGB8888Image{Buffer: Buffer{Pix: rgba.Pix, Stride: rgba.Stride, Rect: bounds}}
}

func (*XRGB8888Image) ColorModel() color.Model { return XRGB8888Model }

func (p *XRGB8888Image) At(x, y int) color.Color { return p.RGBAAt(x, y) }

// RGBAAt returns an opaque color for pixels within the image.
func (p *XRGB8888Image) RGBAAt(x, y int) color.RGBA {
	if !image.Pt(x, y).In(p.Rect) {
		return color.RGBA{}
	}
	word := binary.NativeEndian.Uint32(p.Pix[p.PixOffset(x, y):])
	return color.RGBA{R: uint8(word >> 16), G: uint8(word >> 8), B: uint8(word), A: 255}
}

func (p *XRGB8888Image) Set(x, y int, c color.Color) {
	if !image.Pt(x, y).In(p.Rect) {
		return
	}
	r, g, b, _ := c.RGBA()
	word := (r>>8)<<16 | (g>>8)<<8 | b>>8
	binary.NativeEndian.PutUint32(p.Pix[p.PixOffset(x, y):], word)
}

// PixOffset gives the byte offset of the pixel at (x, y).
func (p *XRGB8888Image) PixOffset(x, y int) int {
	return (y-p.Rect.Min.Y)*p.Stride + (x-p.Rect.Min.X)*4
}

// PixelView borrows the image's native-endian packed storage.
func (p *XRGB8888Image) PixelView() PixelView {
	return PixelView{
		Pix: p.Pix, Stride: p.Stride, Bounds: p.Rect,
		Format: FormatXRGB8888, Order: binary.NativeEndian,
	}
}
