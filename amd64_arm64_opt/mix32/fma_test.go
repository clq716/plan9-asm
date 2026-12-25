package guard

import "math"

// fma32 is the single-precision fused multiply-add of FMLA, rounded once. The
// float64 FMA is exact up to its own rounding, which changes the float32 result
// only when it lands exactly halfway between two float32 values: ok is false then.
func fma32(a, b, c float32) (r float32, ok bool) {
	x := math.FMA(float64(a), float64(b), float64(c))
	r = float32(x)
	if float64(r) == x {
		return r, true
	}
	g := math.Nextafter32(r, float32(math.Copysign(math.Inf(1), x-float64(r))))
	return r, x-float64(r) != float64(g)-x
}
