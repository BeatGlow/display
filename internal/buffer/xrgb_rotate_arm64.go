//go:build arm64

package buffer

var (
	// NEON table lookup leaves packed pixels intact or selects B, G, R, zero.
	// Index 0xff is outside the table, so VTBL emits a zero there.
	keepXRGB = [16]byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}
	packXRGB = [16]byte{2, 1, 0, 0xff, 6, 5, 4, 0xff, 10, 9, 8, 0xff, 14, 13, 12, 0xff}
)

func rotateXRGB90(dst []byte, dstStride int, src []byte, srcStride, width, height int) {
	if width&3 == 0 && height&3 == 0 {
		parallelRotate(dst, dstStride, src, srcStride, width, height, 4, rotateXRGB90ARM64)
		return
	}
	rotateXRGB90Go(dst, dstStride, src, srcStride, width, height)
}

func rotateXRGB270(dst []byte, dstStride int, src []byte, srcStride, width, height int) {
	if width&3 == 0 && height&3 == 0 {
		parallelRotate(dst, dstStride, src, srcStride, width, height, 4, rotateXRGB270ARM64)
		return
	}
	rotateXRGB270Go(dst, dstStride, src, srcStride, width, height)
}

func rotateXRGB180(dst []byte, dstStride int, src []byte, srcStride, width, height int) {
	if width&3 == 0 {
		parallelRotate(dst, dstStride, src, srcStride, width, height, 4, rotateXRGB180ARM64)
		return
	}
	rotateXRGB180Go(dst, dstStride, src, srcStride, width, height)
}

func rotateRGBA180(dst []byte, dstStride int, src []byte, srcStride, width, height int) bool {
	if width&3 != 0 {
		return false
	}
	parallelRotate(dst, dstStride, src, srcStride, width, height, 4, rotateRGBA180ARM64)
	return true
}

func rotateRGBA90(dst []byte, dstStride int, src []byte, srcStride, width, height int) bool {
	if width&3 != 0 || height&3 != 0 {
		return false
	}
	parallelRotate(dst, dstStride, src, srcStride, width, height, 4, rotateRGBA90ARM64)
	return true
}

func rotateRGBA270(dst []byte, dstStride int, src []byte, srcStride, width, height int) bool {
	if width&3 != 0 || height&3 != 0 {
		return false
	}
	parallelRotate(dst, dstStride, src, srcStride, width, height, 4, rotateRGBA270ARM64)
	return true
}

func rotateXRGB90ARM64(dst []byte, dstStride int, src []byte, srcStride, width, height, startY, endY int) {
	rotate90ARM64(dst, dstStride, src, srcStride, width, height, startY, endY, &keepXRGB)
}
func rotateXRGB270ARM64(dst []byte, dstStride int, src []byte, srcStride, width, height, startY, endY int)
func rotateXRGB180ARM64(dst []byte, dstStride int, src []byte, srcStride, width, height, startY, endY int)
func rotateRGBA180ARM64(dst []byte, dstStride int, src []byte, srcStride, width, height, startY, endY int)
func rotateRGBA90ARM64(dst []byte, dstStride int, src []byte, srcStride, width, height, startY, endY int) {
	rotate90ARM64(dst, dstStride, src, srcStride, width, height, startY, endY, &packXRGB)
}

//go:noescape
func rotate90ARM64(dst []byte, dstStride int, src []byte, srcStride, width, height, startY, endY int, shuffle *[16]byte)
func rotateRGBA270ARM64(dst []byte, dstStride int, src []byte, srcStride, width, height, startY, endY int)
