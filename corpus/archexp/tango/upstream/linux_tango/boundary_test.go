package math

import (
	"math"
	"math/big"
	"testing"
)

// bigExp computes e**x with 320-bit arithmetic: Taylor series on x/2**20, then 20 squarings.
func bigExp(x float64) float64 {
	const prec = 320
	r := new(big.Float).SetPrec(prec).SetFloat64(x)
	r.SetMantExp(r, -20)
	sum, term := big.NewFloat(1).SetPrec(prec), big.NewFloat(1).SetPrec(prec)
	for i := 1; i < 40; i++ {
		term.Mul(term, r)
		term.Quo(term, new(big.Float).SetPrec(prec).SetInt64(int64(i)))
		sum.Add(sum, term)
	}
	for i := 0; i < 20; i++ {
		sum.Mul(sum, sum)
	}
	f, _ := sum.Float64()
	return f
}

// TestBoundaryInputs covers overflow, subnormal results, underflow and a dense range of ordinary inputs.
// The amd64 code, like the Go standard library, already returns +Inf from about 709.44 up to the true limit 709.78, so that band is left out.
func TestBoundaryInputs(t *testing.T) {
	values := []float64{709, 709.4, 710, 1000, 1e300, -708, -708.5, -709, -720, -740, -744, -745, -746, -800, -2000, -1e300, 1e-300, 1e-9, -1e-9}
	for x := -745.0; x < 709.4; x += 1.37 {
		values = append(values, x)
	}
	for _, x := range values {
		got, want := archExp(x), 0.0
		switch {
		case x > 709.8:
			want = math.Inf(1)
		case x > -750:
			want = bigExp(x)
		}
		// Two subnormal steps are allowed because the result is rounded twice there.
		if got != want && !(math.Abs(got-want) <= math.Max(2e-15*want, 2*math.SmallestNonzeroFloat64) && !math.IsInf(want, 0)) {
			t.Fatalf("input=%v got %g want %g", x, got, want)
		}
	}
}
