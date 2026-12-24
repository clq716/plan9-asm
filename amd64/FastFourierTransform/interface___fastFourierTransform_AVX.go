//go:build amd64 && !nosimd

package calc

//go:noescape
func __fastFourierTransform_AVX(dst, src []complex128)
