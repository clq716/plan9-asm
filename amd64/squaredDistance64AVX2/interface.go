//go:build amd64 && !purego

package vecmath

//go:noescape
func squaredDistance64AVX2(a, b []float64) float64
