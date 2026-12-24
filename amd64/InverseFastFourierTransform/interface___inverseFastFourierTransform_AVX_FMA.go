//go:build amd64 && !nosimd

package calc

//go:noescape
func __inverseFastFourierTransform_AVX_FMA(dst, src []complex128)
