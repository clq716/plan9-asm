package calc

// __inverseFastFourierTransformNEON writes the inverse discrete Fourier transform of
// src to dst: dst[k] = sum of src[n]/4096*exp(2*pi*i*n*k/4096). Both slices must
// hold 4096 values, whatever their length says, and must not overlap. The values
// are divided before they are added, as on amd64, so large inputs do not overflow.
// The results may differ from amd64 in the last bits (the amd64 versions differ
// from each other as well). If an input is NaN or infinite, no output is
// finite. The CPU must have the complex number instructions (FEAT_FCMA).
//
//go:noescape
func __inverseFastFourierTransformNEON(dst, src []complex128)
