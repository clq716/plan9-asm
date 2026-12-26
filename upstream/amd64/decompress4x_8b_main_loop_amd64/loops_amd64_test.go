//go:build amd64 && !appengine && !noasm && gc

package huff0

import "testing"

func TestDecompress4x8bAmd64(t *testing.T) {
	testOld4xKernel(t, "decompress4x_8b_main_loop_amd64", decompress4x_8b_main_loop_amd64,
		[]huff0Sample8b{{"u64_4096", 6, 4096}, {"u128_8192", 7, 8192}})
}

func BenchmarkDecompress4x8bAmd64(b *testing.B) {
	benchOld4xKernel(b, decompress4x_8b_main_loop_amd64, "u128_8192", 8192, 7)
}
