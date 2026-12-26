package calc

import "testing"

type vectors struct {
	x, values, norms []float32
	signature        uint64
	norm             float32
	signatures       []uint64
	offsets, indices []int32
}

func sample(n int) vectors {
	v := vectors{x: make([]float32, 64), signatures: make([]uint64, n), norms: make([]float32, n), offsets: make([]int32, n+1)}
	for j := 0; j < 5; j++ {
		v.x[j] = float32(j+1) / 4
		v.signature |= 1 << j
		v.norm += v.x[j] * v.x[j]
	}
	for i := 0; i < n; i++ {
		for j := 0; j <= i%7; j++ {
			k := (i%11 + j) % 64
			f := float32(j+1) / 4
			v.signatures[i] |= 1 << k
			v.indices = append(v.indices, int32(k))
			v.values = append(v.values, f)
			v.norms[i] += f * f
		}
		v.offsets[i+1] = int32(len(v.indices))
	}
	return v
}
func (v vectors) reference(epsilon float32) []int32 {
	var matches []int32
	for i, sig := range v.signatures {
		if sig&v.signature == 0 {
			continue
		}
		var dot float32
		for j := v.offsets[i]; j < v.offsets[i+1]; j++ {
			dot += v.x[v.indices[j]] * v.values[j]
		}
		if v.norm+v.norms[i]-2*dot <= epsilon {
			matches = append(matches, int32(i))
		}
	}
	return matches
}
func Check___sparseNeighbors32_AVX(t *testing.T) {
	for _, n := range []int{0, 1, 3, 4, 7, 8, 9, 15, 16, 17, 33, 128, 257} {
		v := sample(n)
		for _, eps := range []float32{0, 0.5, 1, 2, 32} {
			want := v.reference(eps)
			out := make([]int32, n+16)
			for i := range out {
				out[i] = -1
			}
			got := __sparseNeighbors32_AVX(v.x, v.signature, v.norm, eps, v.signatures, v.norms, v.offsets, v.indices, v.values, out[:n:n])
			if got != len(want) {
				t.Fatalf("n=%d epsilon=%g got %d matches want %d", n, eps, got, len(want))
			}
			for i, j := range want {
				if out[i] != j {
					t.Fatalf("match %d got %d want %d", i, out[i], j)
				}
			}
			for i, a := range out[n:] {
				if a != -1 {
					t.Fatalf("write beyond output at %d", n+i)
				}
			}
		}
	}
}
func Measure___sparseNeighbors32_AVX(b *testing.B) {
	v := sample(1024)
	out := make([]int32, len(v.signatures))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		__sparseNeighbors32_AVX(v.x, v.signature, v.norm, 1, v.signatures, v.norms, v.offsets, v.indices, v.values, out)
	}
}

func Check___sparseNeighbors32_AVX512(t *testing.T) {
	for _, n := range []int{0, 1, 3, 4, 7, 8, 9, 15, 16, 17, 33, 128, 257} {
		v := sample(n)
		for _, eps := range []float32{0, 0.5, 1, 2, 32} {
			want := v.reference(eps)
			out := make([]int32, n+16)
			for i := range out {
				out[i] = -1
			}
			got := __sparseNeighbors32_AVX512(v.x, v.signature, v.norm, eps, v.signatures, v.norms, v.offsets, v.indices, v.values, out[:n:n])
			if got != len(want) {
				t.Fatalf("n=%d epsilon=%g got %d matches want %d", n, eps, got, len(want))
			}
			for i, j := range want {
				if out[i] != j {
					t.Fatalf("match %d got %d want %d", i, out[i], j)
				}
			}
			for i, a := range out[n:] {
				if a != -1 {
					t.Fatalf("write beyond output at %d", n+i)
				}
			}
		}
	}
}
func Measure___sparseNeighbors32_AVX512(b *testing.B) {
	v := sample(1024)
	out := make([]int32, len(v.signatures))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		__sparseNeighbors32_AVX512(v.x, v.signature, v.norm, 1, v.signatures, v.norms, v.offsets, v.indices, v.values, out)
	}
}

func Check___sparseNeighbors32_AVX512VL(t *testing.T) {
	for _, n := range []int{0, 1, 3, 4, 7, 8, 9, 15, 16, 17, 33, 128, 257} {
		v := sample(n)
		for _, eps := range []float32{0, 0.5, 1, 2, 32} {
			want := v.reference(eps)
			out := make([]int32, n+16)
			for i := range out {
				out[i] = -1
			}
			got := __sparseNeighbors32_AVX512VL(v.x, v.signature, v.norm, eps, v.signatures, v.norms, v.offsets, v.indices, v.values, out[:n:n])
			if got != len(want) {
				t.Fatalf("n=%d epsilon=%g got %d matches want %d", n, eps, got, len(want))
			}
			for i, j := range want {
				if out[i] != j {
					t.Fatalf("match %d got %d want %d", i, out[i], j)
				}
			}
			for i, a := range out[n:] {
				if a != -1 {
					t.Fatalf("write beyond output at %d", n+i)
				}
			}
		}
	}
}
func Measure___sparseNeighbors32_AVX512VL(b *testing.B) {
	v := sample(1024)
	out := make([]int32, len(v.signatures))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		__sparseNeighbors32_AVX512VL(v.x, v.signature, v.norm, 1, v.signatures, v.norms, v.offsets, v.indices, v.values, out)
	}
}
