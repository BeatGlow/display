//go:build purego || (!arm64 && !amd64)

package draw

func tentKernels() (tentExpandKernel, tentHorizontalKernel, tentVerticalKernel) {
	return nil, nil, nil
}

func tentNRGBAKernel() tentExpandKernel { return nil }

func tentYCbCrKernel() tentYCbCrExpandKernel { return nil }
