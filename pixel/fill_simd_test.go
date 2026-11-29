package pixel

import (
	"bytes"
	"fmt"
	"slices"
	"testing"
)

func TestFillPatternPreservesSliceBounds(t *testing.T) {
	const pattern = 0x0123456789abcdef
	sizes := make([]int, 273)
	for i := range sizes {
		sizes[i] = i
	}
	sizes = append(sizes, 1023, 1024, 1025, 8191, 8192, 8193, 153600)
	for _, size := range sizes {
		for _, offset := range []int{16, 17, 23, 31} {
			got := bytes.Repeat([]byte{0xa5}, offset+size+16)
			want := slices.Clone(got)
			fillPatternScalar(want[offset:offset+size], pattern)
			fillPattern(got[offset:offset+size], pattern)
			if !bytes.Equal(got, want) {
				t.Fatalf("fill of %d bytes at offset %d wrote incorrect bytes or changed a guard", size, offset)
			}
		}
	}
}

func BenchmarkFillRepeated(b *testing.B) {
	cases := []struct {
		size, offset int
	}{
		{size: 8},
		{size: 16},
		{size: 31},
		{size: 32},
		{size: 64},
		{size: 128},
		{size: 257},
		{size: 257, offset: 3},
		{size: 1024},
		{size: 1024, offset: 3},
		{size: 8192},
		{size: 8192, offset: 3},
		{size: 153600},
		{size: 153600, offset: 3},
		{size: 1024000},
		{size: 2048000},
		{size: 2048000, offset: 3},
	}
	for _, tc := range cases {
		b.Run(fmt.Sprintf("size=%d/offset=%d", tc.size, tc.offset), func(b *testing.B) {
			dst := make([]byte, tc.size+tc.offset)[tc.offset:]
			b.Run("kind=byte", func(b *testing.B) {
				b.SetBytes(int64(len(dst)))
				b.ReportAllocs()
				for b.Loop() {
					fillRepeatedByte(dst, 0x5a)
				}
			})
			b.Run("kind=word", func(b *testing.B) {
				b.SetBytes(int64(len(dst)))
				b.ReportAllocs()
				for b.Loop() {
					fillRepeatedWord(dst, 0x3a, 0xc1)
				}
			})
		})
	}
}
