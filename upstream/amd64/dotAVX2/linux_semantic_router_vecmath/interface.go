//go:build amd64 && !purego

package vecmath

//go:noescape
func dotAVX2(a, b []float32) float32
