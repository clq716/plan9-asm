package f32

// AxpyUnitaryTo sets dst[i] = alpha*x[i] + y[i] for i < min(len(dst), len(x),
// len(y)); elements of dst beyond that are not touched. The product and the sum
// are rounded separately, so the results equal the amd64 original bit for bit;
// only the payload of a NaN may differ. dst may overlap x and y if it starts at or
// before them or at least 16 elements behind them. Any other overlap may give wrong
// results. It needs a CPU with SVE.
//
//go:noescape
func AxpyUnitaryTo(dst []float32, alpha float32, x, y []float32)
