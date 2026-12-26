package calc

// __fastFourierTransformNEON writes the discrete Fourier transform of src to
// dst: dst[k] = sum of src[n]*exp(-2*pi*i*n*k/4096), without scaling. Both
// slices must hold 4096 values, whatever their length says, and must not
// overlap. The results may differ from amd64 in the last bits (the amd64
// versions differ from each other as well). No intermediate value overflows if
// every exact result, as a complex number, has a magnitude below the largest
// float64 by more than the rounding error. If one is larger, others may be infinite
// or NaN although their exact values are finite; this is so on amd64 too, but not
// for the same results. If an input is NaN or infinite, no output is finite. The CPU
// must have the complex number instructions (FEAT_FCMA).
//
//go:noescape
func __fastFourierTransformNEON(dst, src []complex128)
