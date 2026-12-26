//go:build (amd64) && !appengine && !noasm && gc

package huff0

import "testing"

func TestDecompress1x4bAmd64(t *testing.T) {
	test1xKernel(t, "decompress1x_4b_main_loop_amd64", decompress1x_4b_main_loop_amd64, "x16_4096", 4, fast4bSymbols)
}

func TestDecompress1x4bBmi2(t *testing.T) {
	test1xKernel(t, "decompress1x_4b_main_loop_bmi2", decompress1x_4b_main_loop_bmi2, "x16_4096", 4, fast4bSymbols)
}

func BenchmarkDecompress1x4bAmd64(b *testing.B) {
	bench1xKernel(b, decompress1x_4b_main_loop_amd64, "x16_4096", 4)
}

func BenchmarkDecompress1x4bBmi2(b *testing.B) {
	bench1xKernel(b, decompress1x_4b_main_loop_bmi2, "x16_4096", 4)
}
