package guard

// expSubSVE sets p[i] = expf(p[i]-mx) for i < n: 0 below -87.3, +Inf above 88.7,
// NaN for NaN. Every operation is rounded on its own as in the amd64 expSubAVX2,
// so the results equal the original bit for bit; only the payload of a NaN may
// differ.
//
// Every n >= 0 is valid, the original needs a multiple of 8. k must be the table
// of the original: 23 constants, each repeated in all eight lanes. Rows 0 to 9
// and 11 to 13 are used, except that 0.5 (row 1) and 1 (row 10) are built in. It
// needs a CPU with SVE.
//
//go:noescape
func expSubSVE(p *float32, n int, mx float32, k *[23][8]uint32)
