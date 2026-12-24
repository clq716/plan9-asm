//go:build (amd64) && !appengine && !noasm && gc

package huff0

import "testing"

func TestDecompress4x4bAmd64(t *testing.T) {
	test4xKernel(t, "decompress4x_4b_main_loop_amd64", decompress4x_4b_main_loop_amd64, []huff0Sample{{"u16_4096", 4, 4096}, {"u16_2048", 4, 2048}}, fast4bSymbols)
}

func TestDecompress4x4bBmi2(t *testing.T) {
	test4xKernel(t, "decompress4x_4b_main_loop_bmi2", decompress4x_4b_main_loop_bmi2, []huff0Sample{{"u16_4096", 4, 4096}, {"u16_2048", 4, 2048}}, fast4bSymbols)
}

func BenchmarkDecompress4x4bAmd64(b *testing.B) {
	bench4xKernel(b, decompress4x_4b_main_loop_amd64, "u16_4096", 4096, 4, fast4bSymbols)
}

func BenchmarkDecompress4x4bBmi2(b *testing.B) {
	bench4xKernel(b, decompress4x_4b_main_loop_bmi2, "u16_4096", 4096, 4, fast4bSymbols)
}
