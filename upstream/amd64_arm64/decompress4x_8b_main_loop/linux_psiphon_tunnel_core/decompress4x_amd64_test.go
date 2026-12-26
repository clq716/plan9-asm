//go:build amd64 && !appengine && !noasm && gc

package huff0

import (
	"testing"
)

func TestDecompress4x8bPAmd64(t *testing.T) {
	kernelSuite(t, "decompress4x_8b_main_loop_amd64", decompress4x_8b_main_loop_amd64)
}
func TestDecompress4x8bPBmi2(t *testing.T) {
	kernelSuite(t, "decompress4x_8b_main_loop_bmi2", decompress4x_8b_main_loop_bmi2)
}

func BenchmarkDecompress4x8bPAmd64(b *testing.B) {
	benchKernel(b, decompress4x_8b_main_loop_amd64)
}
func BenchmarkDecompress4x8bPBmi2(b *testing.B) {
	benchKernel(b, decompress4x_8b_main_loop_bmi2)
}
