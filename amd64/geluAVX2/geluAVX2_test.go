package guard

// expf and gelu are copied verbatim from upstream yetone/magpie
// internal/pii/guard/kernel.go; the constant table below from
// kernel_amd64.go (avxK), so expectations are the same float32 operations
// in the same order as the assembly.

import (
	"math"
	"testing"
)

func expf(x float32) float32 {
	if x < -87.3 {
		return 0
	}
	if x > 88.7 {
		return float32(math.Inf(1))
	}
	n := float32(math.Floor(float64(x*1.44269504088896341 + 0.5)))
	x -= n * 0.693359375
	x -= n * -2.12194440e-4
	z := x * x
	y := ((((1.9875691500e-4*x+1.3981999507e-3)*x+8.3334519073e-3)*x+4.1665795894e-2)*x+1.6666665459e-1)*x + 5.0000001201e-1
	y = y*z + x + 1
	return math.Float32frombits(math.Float32bits(y) + uint32(int32(n))<<23)
}

func geluRef(x float32) float32 {
	z := x * 0.70710678118654752
	a := z
	if a < 0 {
		a = -a
	}
	t := 1 / (1 + 0.3275911*a)
	e := 1 - (((((1.061405429*t-1.453152027)*t)+1.421413741)*t-0.284496736)*t+0.254829592)*t*expf(-a*a)
	if z < 0 {
		e = -e
	}
	return 0.5 * x * (1 + e)
}

// expTable is the [23][8]uint32 constant table the assembly reads.
func expTable() *[23][8]uint32 {
	f := math.Float32bits
	var k [23][8]uint32
	for i, v := range [23]uint32{
		f(1.44269504088896341), f(0.5), f(0.693359375), f(-2.12194440e-4),
		f(1.9875691500e-4), f(1.3981999507e-3), f(8.3334519073e-3), f(4.1665795894e-2), f(1.6666665459e-1), f(5.0000001201e-1),
		f(1), f(-87.3), f(88.7), 0x7f800000, 0x80000000,
		f(0.70710678118654752), f(0.3275911),
		f(1.061405429), f(1.453152027), f(1.421413741), f(0.284496736), f(0.254829592),
		0x7fffffff,
	} {
		for j := range k[i] {
			k[i][j] = v
		}
	}
	return &k
}

func fillF32(a []float32, seed uint64) float32 {
	mx := a[0]
	for i := range a {
		seed = seed*6364136223846793005 + 1442695040888963407
		a[i] = float32(int32(seed>>33)) / 8388608.0 // [-256, 256)
		if a[i] > mx {
			mx = a[i]
		}
	}
	return mx
}

func checkClose(t *testing.T, got, want []float32) {
	t.Helper()
	for i := range got {
		d := got[i] - want[i]
		if d < 0 {
			d = -d
		}
		if d > 1e-5*(1+float32(math.Abs(float64(want[i])))) {
			t.Fatalf("p[%d] = %v, want %v", i, got[i], want[i])
		}
	}
}


func TestGeluAVX2(t *testing.T) {
	const n = 24 // multiple of 8
	row := make([]float32, n)
	bias := make([]float32, n)
	smooth := make([]float32, n)
	fillF32(row, 0x1234)
	fillF32(bias, 0x5678)
	fillF32(smooth, 0x9ABC)
	for i := range smooth { // keep smooth small and positive
		smooth[i] = smooth[i]/64 + 1.5
	}
	want := make([]float32, n)
	for i := range want {
		want[i] = geluRef(row[i]+bias[i]) * smooth[i]
	}
	geluAVX2(&row[0], &bias[0], &smooth[0], n, expTable())
	checkClose(t, row, want)
}

func BenchmarkGeluAVX2(b *testing.B) {
	const n = 128
	row := make([]float32, n)
	bias := make([]float32, n)
	smooth := make([]float32, n)
	fillF32(row, 1)
	fillF32(bias, 2)
	fillF32(smooth, 3)
	k := expTable()
	b.SetBytes(4 * n)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		geluAVX2(&row[0], &bias[0], &smooth[0], n, k)
	}
}
