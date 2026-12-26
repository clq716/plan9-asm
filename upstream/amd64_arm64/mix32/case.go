package guard

import "testing"

func sample(n int) ([]float32, []float32, []float32) {
	p, v, c := make([]float32, n), make([]float32, n*32), make([]float32, 32)
	for i := range p {
		p[i] = float32(i*7%27-13) / 8
	}
	for i := range v {
		v[i] = float32(i*3%17-8) / 4
	}
	for i := range c {
		c[i] = float32(i%9 + 1)
	}
	return p, v, c
}
func Check(t *testing.T) {
	for _, n := range []int{1, 2, 3, 7, 16, 33, 127} {
		p, v, c := sample(n)
		want := make([]float32, len(c))
		copy(want, c)
		for i := range want {
			for j, s := range p {
				want[i] += s * v[j*len(c)+i]
			}
		}
		mix32(&c[0], &p[0], &v[0], n)
		for i, u := range want {
			if c[i] != u {
				t.Fatalf("n=%d index=%d got=%v want=%v", n, i, c[i], u)
			}
		}
	}
}
func Measure(b *testing.B) {
	const n = 128
	p, v, c := sample(n)
	copy(v[32:], v[:32])
	p[0], p[1] = 1, -1
	for i := 2; i < len(p); i++ {
		p[i] = 0
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		mix32(&c[0], &p[0], &v[0], n)
	}
}
