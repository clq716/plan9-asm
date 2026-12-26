//go:build (amd64 || arm64) && !generic && !constantTime

package bn254

import "testing"

func TestGFPMul(t *testing.T) {
	enabled := hasBMI2
	defer func() { hasBMI2 = enabled }()
	modes := []bool{false}
	if enabled {
		modes = append(modes, true)
	}
	top := gfP(p2)
	top[0]--
	values := []gfP{
		{}, {1}, {2}, {^uint64(0), 17, 0, 3},
		{1, 2, 3, 4}, {0, 0, 0, 1}, top,
	}
	for _, bmi2 := range modes {
		hasBMI2 = bmi2
		for i, x := range values {
			for j, y := range values {
				var got, want gfP
				a, b := x, y
				referenceMul(&want, &a, &b)
				gfpMul(&got, &a, &b)
				if got != want || a != x || b != y {
					t.Fatalf("inputs %d and %d, BMI2=%t, got %x, want %x", i, j, bmi2, got, want)
				}
				a, b = x, y
				gfpMul(&a, &a, &b)
				if a != want || b != y {
					t.Fatalf("left alias %d,%d BMI2=%t", i, j, bmi2)
				}
				a, b = x, y
				gfpMul(&b, &a, &b)
				if b != want || a != x {
					t.Fatalf("right alias %d,%d BMI2=%t", i, j, bmi2)
				}
			}
		}
	}
}

func BenchmarkGFPMul(b *testing.B) {
	a, c := gfP{1, 2, 3, 4}, gfP{5, 6, 7, 8}
	var got gfP
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		gfpMul(&got, &a, &c)
	}
}
