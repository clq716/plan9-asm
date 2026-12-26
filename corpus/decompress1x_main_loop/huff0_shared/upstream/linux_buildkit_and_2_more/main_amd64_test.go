//go:build (amd64) && !appengine && !noasm && gc

package huff0

import "testing"

func TestDecompress1xMainAmd64(t *testing.T) {
	test1xKernel(t, "decompress1x_main_loop_amd64", decompress1x_main_loop_amd64, "x100_4096", 9, fastSymbols)
}

func TestDecompress1xMainBmi2(t *testing.T) {
	test1xKernel(t, "decompress1x_main_loop_bmi2", decompress1x_main_loop_bmi2, "x100_4096", 9, fastSymbols)
}

func BenchmarkDecompress1xMainAmd64(b *testing.B) {
	bench1xKernel(b, decompress1x_main_loop_amd64, "x100_4096", 9)
}

func BenchmarkDecompress1xMainBmi2(b *testing.B) {
	bench1xKernel(b, decompress1x_main_loop_bmi2, "x100_4096", 9)
}
