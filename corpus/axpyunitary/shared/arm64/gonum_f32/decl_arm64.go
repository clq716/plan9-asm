package f32

// AxpyUnitary sets y[i] += alpha*x[i] for i < min(len(x), len(y)); elements of
// the longer slice beyond that are not touched. The product and the sum are
// rounded separately, so the results equal the amd64 original bit for bit; only
// the payload of a NaN may differ. y may overlap x if it starts at or before it or at
// least 16 elements behind it. Any other overlap may give wrong results. It needs a CPU
// with SVE.
//
//go:noescape
func AxpyUnitary(alpha float32, x, y []float32)
