//go:build amd64

// Test of the SIMD Matrix4_Mult against a pure Go 4x4 float32 matrix
// multiply (row-major: ret[i][j] = sum_k matrix[i][k] * other[k][j], added in
// the same k=0..3 order as the SSE kernel so results are bit-exact).
// Matrix4 is defined here because only the func declaration ships with the
// corpus entry (upstream SolarLune/tetra3d defines it identically as
// [4][4]float32).
package tetra3d

import (
	"math/rand"
	"testing"
)

type Matrix4 [4][4]float32

func refMult(m, o Matrix4) Matrix4 {
	var r Matrix4
	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			var s float32
			for k := 0; k < 4; k++ {
				s += m[i][k] * o[k][j]
			}
			r[i][j] = s
		}
	}
	return r
}

func randomMatrix(prng *rand.Rand) Matrix4 {
	var m Matrix4
	for i := range m {
		for j := range m[i] {
			// Values exact in float32 so the comparison is bit-exact.
			switch prng.Intn(6) {
			case 0:
				m[i][j] = 0
			case 1:
				m[i][j] = 1
			case 2:
				m[i][j] = -1
			case 3:
				m[i][j] = 2.5
			case 4:
				m[i][j] = -4
			default:
				m[i][j] = 1024
			}
		}
	}
	return m
}

func TestMatrix4MultIdentity(t *testing.T) {
	id := Matrix4{{1, 0, 0, 0}, {0, 1, 0, 0}, {0, 0, 1, 0}, {0, 0, 0, 1}}
	prng := rand.New(rand.NewSource(1))
	m := randomMatrix(prng)
	got := Matrix4_Mult(m, id)
	want := refMult(m, id)
	if got != want {
		t.Fatalf("identity: got %v, want %v", got, want)
	}
}

func TestMatrix4MultFixedVector(t *testing.T) {
	a := Matrix4{{1, 2, 3, 4}, {5, 6, 7, 8}, {9, 10, 11, 12}, {13, 14, 15, 16}}
	b := Matrix4{{1, 0, 2, 0}, {0, 1, 0, 2}, {3, 0, 1, 0}, {0, 3, 0, 1}}
	want := Matrix4{
		{10, 14, 5, 8},
		{26, 30, 17, 20},
		{42, 46, 29, 32},
		{58, 62, 41, 44},
	}
	if got := Matrix4_Mult(a, b); got != want {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestMatrix4MultRandom(t *testing.T) {
	prng := rand.New(rand.NewSource(41))
	for iter := 0; iter < 32; iter++ {
		a := randomMatrix(prng)
		b := randomMatrix(prng)
		want := refMult(a, b)
		got := Matrix4_Mult(a, b)
		if got != want {
			t.Fatalf("iter %d: got %v, want %v", iter, got, want)
		}
	}
}

func TestMatrix4MultNonCommutative(t *testing.T) {
	prng := rand.New(rand.NewSource(2))
	a := randomMatrix(prng)
	b := randomMatrix(prng)
	if Matrix4_Mult(a, b) == Matrix4_Mult(b, a) {
		t.Fatal("product unexpectedly commutative; kernel may ignore operand order")
	}
}

func BenchmarkMatrix4Mult(b *testing.B) {
	prng := rand.New(rand.NewSource(3))
	a := randomMatrix(prng)
	c := randomMatrix(prng)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Matrix4_Mult(a, c)
	}
}
