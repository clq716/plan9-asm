package math

// archHypot returns max*sqrt(1+(min/max)^2) of |p| and |q|, each operation rounded
// separately, bit-identical to amd64: +Inf if either argument is infinite, else NaN
// if either is NaN, +0 if both are zero.
//
//go:noescape
func archHypot(p, q float64) float64
