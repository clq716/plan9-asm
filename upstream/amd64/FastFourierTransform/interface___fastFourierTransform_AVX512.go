//go:build amd64 && !nosimd

package calc

//go:noescape
func __fastFourierTransform_AVX512(dst, src []complex128)
