//go:build (amd64) && !appengine && !noasm && gc

package huff0

import "testing"

func TestDecompress1x8bAmd64(t *testing.T) {
	test1xKernel(t, "decompress1x_8b_main_loop_amd64", decompress1x_8b_main_loop_amd64, "x64_4096", 6, fast8bSymbols)
}

func TestDecompress1x8bBmi2(t *testing.T) {
	test1xKernel(t, "decompress1x_8b_main_loop_bmi2", decompress1x_8b_main_loop_bmi2, "x64_4096", 6, fast8bSymbols)
}

func BenchmarkDecompress1x8bAmd64(b *testing.B) {
	bench1xKernel(b, decompress1x_8b_main_loop_amd64, "x64_4096", 6)
}

func BenchmarkDecompress1x8bBmi2(b *testing.B) {
	bench1xKernel(b, decompress1x_8b_main_loop_bmi2, "x64_4096", 6)
}
