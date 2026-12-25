package guard

// geluSVE sets row[i] = gelu(row[i]+bias[i])*smooth[i] for i < n, where
// gelu(x) = 0.5*x*(1+erf(x/sqrt(2))) uses the polynomials of the amd64
// geluAVX2. Every operation is rounded on its own, so the results equal the
// original bit for bit; only the payload of a NaN may differ.
//
// Every n >= 0 is valid, the original needs a multiple of 8. row may overlap bias and
// smooth if it starts at or before them. Any other overlap may give wrong results. k
// must be the table of the original: 23 constants, each repeated in all eight lanes.
// Rows 1, 12, 13, 14 and 22 are not read, their values are built in. It needs a CPU
// with SVE.
//
//go:noescape
func geluSVE(row, bias, smooth *float32, n int, k *[23][8]uint32)
