//go:build (arm64) && !appengine && !noasm && gc

package huff0

import "testing"

func TestDecompress1xMainArm64(t *testing.T) {
	test1xKernel(t, "decompress1x_main_loop_arm64", decompress1x_main_loop_arm64, "x100_4096", 9, fastSymbols)
}

func BenchmarkDecompress1xMainArm64(b *testing.B) {
	bench1xKernel(b, decompress1x_main_loop_arm64, "x100_4096", 9)
}
