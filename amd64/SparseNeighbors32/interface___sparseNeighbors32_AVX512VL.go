//go:build amd64 && !nosimd

package calc

//go:noescape
func __sparseNeighbors32_AVX512VL(
	dense []float32,
	signature uint64,
	norm2, epsilon float32,
	signatures []uint64,
	norms []float32,
	offsets []int32,
	indices []int32,
	values []float32,
	output []int32,
) int
