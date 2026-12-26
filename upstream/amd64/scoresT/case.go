package guard

import "testing"

func sample(n int) ([]float32, []float32, []float32) {
	p, v, c := make([]float32, 32), make([]float32, n*32), make([]float32, n)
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
	for _, n := range []int{16, 32, 48, 64, 80, 128} {
		p, v, c := sample(n)
		want := make([]float32, len(c))

		for i := range want {
			for j, s := range p {
				want[i] += s * v[j*len(c)+i]
			}
		}
		scoresAVX2(&p[0], &v[0], n, &c[0])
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

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		scoresAVX2(&p[0], &v[0], n, &c[0])
	}
}
