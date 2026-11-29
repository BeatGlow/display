package draw

import _ "embed"

// This 64×64 tile stores the top eight bits of each void-and-cluster rank.
// It was generated offline with a periodic Gaussian (sigma 1.5), relaxed
// from 410 positions seeded by xorshift32 (0x31415926), then ranked by
// cluster removal and void filling.
//
//go:embed blue_noise_64.lut
var blueNoiseTile string

func blueNoiseRank(x, y int) int {
	return int(blueNoiseTile[(y&63)*64+(x&63)])
}

func blueNoiseRow(y int) string {
	start := (y & 63) * 64
	return blueNoiseTile[start : start+64]
}
