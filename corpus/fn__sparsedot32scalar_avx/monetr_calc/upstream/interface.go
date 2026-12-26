//go:build amd64 && !nosimd

package calc

//go:noescape
func __sparseDot32Scalar_AVX(dense *float32, denseLength int, indices *int32, values *float32, count int) float32
