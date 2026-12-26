package f64

// AddConst sets x[i] += alpha for every i < len(x).
// The results equal the amd64 original bit for bit, only the sign and payload of
// a NaN may differ.
// It needs a CPU with SVE.
//
//go:noescape
func AddConst(alpha float64, x []float64)
