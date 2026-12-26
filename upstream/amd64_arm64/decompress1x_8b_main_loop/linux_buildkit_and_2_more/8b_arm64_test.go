//go:build (arm64) && !appengine && !noasm && gc

package huff0

import "testing"

func TestDecompress1x8bArm64(t *testing.T) {
	test1xKernel(t, "decompress1x_8b_main_loop_arm64", decompress1x_8b_main_loop_arm64, "x64_4096", 6, fast8bSymbols)
}

func BenchmarkDecompress1x8bArm64(b *testing.B) {
	bench1xKernel(b, decompress1x_8b_main_loop_arm64, "x64_4096", 6)
}
