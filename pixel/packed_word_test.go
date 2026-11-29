package pixel_test

import (
	"bytes"
	"encoding/binary"
	"image/color"
	"testing"

	"github.com/BeatGlow/display/pixel"
)

type packedWordFormat struct {
	name     string
	newImage func(int, int, binary.ByteOrder) (pixel.Image, *pixel.Buffer)
	color    func(uint16) color.Color
	mask     uint16
}

var packedWordFormats = []packedWordFormat{
	{
		name: "CBGR15",
		newImage: func(w, h int, order binary.ByteOrder) (pixel.Image, *pixel.Buffer) {
			img := pixel.NewCBGR15Image(w, h)
			img.Order = order
			return img, &img.Buffer
		},
		color: func(v uint16) color.Color { return pixel.CBGR15{V: v} },
		mask:  0x7fff,
	},
	{
		name: "CBGR16",
		newImage: func(w, h int, order binary.ByteOrder) (pixel.Image, *pixel.Buffer) {
			img := pixel.NewCBGR16Image(w, h)
			img.Order = order
			return img, &img.Buffer
		},
		color: func(v uint16) color.Color { return pixel.CBGR16{V: v} },
		mask:  0xffff,
	},
	{
		name: "CRGB15",
		newImage: func(w, h int, order binary.ByteOrder) (pixel.Image, *pixel.Buffer) {
			img := pixel.NewCRGB15Image(w, h)
			img.Order = order
			return img, &img.Buffer
		},
		color: func(v uint16) color.Color { return pixel.CRGB15{V: v} },
		mask:  0x7fff,
	},
	{
		name: "CRGB16",
		newImage: func(w, h int, order binary.ByteOrder) (pixel.Image, *pixel.Buffer) {
			img := pixel.NewCRGB16Image(w, h)
			img.Order = order
			return img, &img.Buffer
		},
		color: func(v uint16) color.Color { return pixel.CRGB16{V: v} },
		mask:  0xffff,
	},
}

type packedWordOrder struct {
	name  string
	order binary.ByteOrder
}

var packedWordOrders = []packedWordOrder{
	{name: "big", order: binary.BigEndian},
	{name: "little", order: binary.LittleEndian},
	{name: "native", order: binary.NativeEndian},
}

// Use a non-comparable byte order with an observable 16-bit encoding.
type customWordOrder struct {
	binary.ByteOrder
	salt []byte
}

func (o customWordOrder) PutUint16(b []byte, v uint16) {
	o.ByteOrder.PutUint16(b, v^uint16(o.salt[0]))
}

func (o customWordOrder) Uint16(b []byte) uint16 {
	return o.ByteOrder.Uint16(b) ^ uint16(o.salt[0])
}

func TestPackedWordImageByteLayout(t *testing.T) {
	orders := append([]packedWordOrder{
		{name: "custom", order: customWordOrder{ByteOrder: binary.BigEndian, salt: []byte{0xe7}}},
	}, packedWordOrders...)
	for _, format := range packedWordFormats {
		for _, order := range orders {
			t.Run(format.name+"/"+order.name, func(t *testing.T) {
				const value = 0xdb37
				img, storage := format.newImage(3, 2, order.order)
				storage.Stride = 7
				storage.Pix = make([]byte, 15)
				c := format.color(value)

				var word [2]byte
				order.order.PutUint16(word[:], value)
				want := make([]byte, len(storage.Pix))
				copy(want[11:], word[:])

				img.Set(2, 1, c)
				img.Set(3, 1, nil)
				if got := storage.Pix; !bytes.Equal(got, want) {
					t.Fatalf("Set storage = %x, want %x", got, want)
				}
				if got, want := img.At(2, 1), format.color(value&format.mask); got != want {
					t.Fatalf("At(2, 1) = %#v, want %#v", got, want)
				}
				if got := img.At(3, 1); got != color.Transparent {
					t.Fatalf("At(3, 1) = %#v, want transparent", got)
				}

				img.Fill(c)
				for i := range want {
					want[i] = word[i%len(word)]
				}
				if got := storage.Pix; !bytes.Equal(got, want) {
					t.Fatalf("Fill storage = %x, want %x", got, want)
				}
			})
		}
	}
}

func BenchmarkPackedImageFill(b *testing.B) {
	sizes := []struct {
		name          string
		width, height int
	}{
		{name: "tile", width: 8, height: 8},
		{name: "frame", width: 240, height: 320},
	}
	rgba := color.RGBA{R: 211, G: 137, B: 79, A: 255}
	for _, format := range packedWordFormats {
		for _, order := range packedWordOrders {
			for _, size := range sizes {
				b.Run("format="+format.name+"/order="+order.name+"/size="+size.name, func(b *testing.B) {
					img, storage := format.newImage(size.width, size.height, order.order)
					c := img.ColorModel().Convert(rgba)
					b.ReportAllocs()
					b.SetBytes(int64(len(storage.Pix)))
					for b.Loop() {
						img.Fill(c)
					}
				})
			}
		}
	}
}
