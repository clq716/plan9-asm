//go:build amd64 && !nosimd

package calc

//go:noescape
func __inverseFastFourierTransform_AVX(dst, src []complex128)
