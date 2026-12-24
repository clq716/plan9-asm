//go:build (arm64) && !appengine && !noasm && gc

package huff0

import "testing"

func TestDecompress1x4bArm64(t *testing.T) {
	test1xKernel(t, "decompress1x_4b_main_loop_arm64", decompress1x_4b_main_loop_arm64, "x16_4096", 4, fast4bSymbols)
}

func BenchmarkDecompress1x4bArm64(b *testing.B) {
	bench1xKernel(b, decompress1x_4b_main_loop_arm64, "x16_4096", 4)
}
