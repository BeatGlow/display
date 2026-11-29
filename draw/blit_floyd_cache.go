package draw

import (
	"encoding/binary"
	"image"
	"image/color"
	"reflect"
	"sync"

	"github.com/BeatGlow/display/pixel"
)

// FloydSteinbergCache holds the last full packed result of a Floyd–Steinberg
// blit. The first blit prepares the entire image. Subsequent blits reuse it
// at the same size and pixel format, including when the clip or position
// changes. Use a separate cache for each repeatedly drawn source.
//
// Call Reset after changing source pixels in place. Changing the source
// image, source rectangle, destination size or packed format triggers a new
// render automatically. Non-comparable source images use the uncached path.
// The zero value is ready to use. A cache must not be copied after first use.
type FloydSteinbergCache struct {
	mu    sync.Mutex
	key   floydCacheKey
	frame image.Image
}

type floydCacheKey struct {
	source image.Image
	rect   image.Rectangle
	size   image.Point
	model  color.Model
	order  binary.ByteOrder
}

// Reset discards the prepared frame and releases its reference to the source.
func (c *FloydSteinbergCache) Reset() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.key = floydCacheKey{}
	c.frame = nil
}

func (c *FloydSteinbergCache) blit(dst Image, dr image.Rectangle, src image.Image, sr, write image.Rectangle, model color.Model) bool {
	if value := reflect.ValueOf(src); value.Kind() != reflect.Pointer && !value.Comparable() {
		return false
	}
	key := floydCacheKey{source: src, rect: sr, size: dr.Size(), model: model}
	if packed, ok := dst.(pixel.FastImage); ok {
		view := packed.PixelView()
		if view.Bounds == dst.Bounds() && supported16Bit(view) {
			// Match built-in byte orders for direct word copies. Custom orders
			// still get exact colors through ordinary image conversion.
			switch {
			case sameOrder(view.Order, binary.LittleEndian):
				key.order = binary.LittleEndian
			case sameOrder(view.Order, binary.NativeEndian):
				key.order = binary.NativeEndian
			}
		}
	}
	frame := c.render(key)
	Draw(dst, write, frame, write.Min.Sub(dr.Min), Src)
	return true
}

func (c *FloydSteinbergCache) render(key floydCacheKey) image.Image {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.frame != nil && c.key == key {
		return c.frame
	}
	frame := newFloydCacheFrame(key.model, key.size, key.order)
	Blit(frame, frame.Bounds(), key.source, key.rect, &BlitOptions{Dither: DitherFloydSteinberg})
	c.key, c.frame = key, frame
	return frame
}

func newFloydCacheFrame(model color.Model, size image.Point, order binary.ByteOrder) Image {
	if order == nil {
		order = binary.BigEndian
	}
	w, h := size.X, size.Y
	switch model {
	case pixel.CRGB15Model:
		frame := pixel.NewCRGB15Image(w, h)
		frame.Order = order
		return frame
	case pixel.CRGB16Model:
		frame := pixel.NewCRGB16Image(w, h)
		frame.Order = order
		return frame
	case pixel.CBGR15Model:
		frame := pixel.NewCBGR15Image(w, h)
		frame.Order = order
		return frame
	case pixel.CBGR16Model:
		frame := pixel.NewCBGR16Image(w, h)
		frame.Order = order
		return frame
	case pixel.Gray2Model:
		return pixel.NewGray2Image(w, h)
	case pixel.Gray3LevelModel:
		return pixel.NewGray3LevelImage(w, h)
	case pixel.Gray4Model:
		return pixel.NewGray4Image(w, h)
	default: // MonoModel
		return pixel.NewMonoImage(w, h)
	}
}
