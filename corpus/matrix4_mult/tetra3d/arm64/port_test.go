//go:build arm64 || plan9_record

package tetra3d

import (
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(matrix, other Matrix4) Matrix4

func refMult(m, o *Matrix4) (r Matrix4) {
	for i := range r {
		for j := range r[i] {
			s := float32(m[i][0] * o[0][j])
			for k := 1; k < 4; k++ {
				s += float32(m[i][k] * o[k][j])
			}
			r[i][j] = s
		}
	}
	return r
}

func portFlat(m *Matrix4) []float32 {
	var s []float32
	for i := range m {
		s = append(s, m[i][:]...)
	}
	return s
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for i := 0; i < 400; i++ {
			var a, b Matrix4
			for r := range a {
				golden.FillF32(rng, a[r][:], i%4 == 1)
				golden.FillF32(rng, b[r][:], i%4 == 2)
			}
			group := "random"
			if i%4 > 0 {
				group = "special"
			}
			want := refMult(&a, &b)
			c := rec.Case(im.Name, group, portFlat(&a), portFlat(&b))
			got := im.Fn(a, b)
			if d := golden.Diff(portFlat(&got), portFlat(&want)); d != "" {
				t.Fatalf("%s case %d: %s", im.Name, i, d)
			}
			c.Out(portFlat(&got))
		}
	})
}

// portGo is the unrolled product with the signature of the assembly function.
//
//go:noinline
func portGo(m, o Matrix4) (r Matrix4) {
	for i := range r {
		a, b, c, d := m[i][0], m[i][1], m[i][2], m[i][3]
		r[i][0] = a*o[0][0] + b*o[1][0] + c*o[2][0] + d*o[3][0]
		r[i][1] = a*o[0][1] + b*o[1][1] + c*o[2][1] + d*o[3][1]
		r[i][2] = a*o[0][2] + b*o[1][2] + c*o[2][2] + d*o[3][2]
		r[i][3] = a*o[0][3] + b*o[1][3] + c*o[2][3] + d*o[3][3]
	}
	return r
}

// portGoPtr takes pointers, which saves copies of the operands.
//
//go:noinline
func portGoPtr(m, o *Matrix4) (r Matrix4) {
	for i := range r {
		a, b, c, d := m[i][0], m[i][1], m[i][2], m[i][3]
		r[i][0] = a*o[0][0] + b*o[1][0] + c*o[2][0] + d*o[3][0]
		r[i][1] = a*o[0][1] + b*o[1][1] + c*o[2][1] + d*o[3][1]
		r[i][2] = a*o[0][2] + b*o[1][2] + c*o[2][2] + d*o[3][2]
		r[i][3] = a*o[0][3] + b*o[1][3] + c*o[2][3] + d*o[3][3]
	}
	return r
}

// BenchmarkPort measures independent products and a chain in which each product
// is an operand of the next.
func BenchmarkPort(b *testing.B) {
	var x [8]Matrix4
	rng := golden.NewRand(1)
	for i := range x {
		for r := range x[i] {
			golden.FillF32(rng, x[i][r][:], false)
		}
	}
	var out [8]Matrix4
	golden.Bench(b, impls, "independent", 64, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			out[i&7] = fn(x[i&7], x[(i+1)&7])
		}
	})
	// A call by name, which can be inlined as in a normal program.
	golden.Ref(b, "by-name", "independent", 64, func(N int) {
		for i := 0; i < N; i++ {
			out[i&7] = Matrix4_Mult(x[i&7], x[(i+1)&7])
		}
	})
	golden.Ref(b, "go", "independent", 64, func(N int) {
		for i := 0; i < N; i++ {
			out[i&7] = portGo(x[i&7], x[(i+1)&7])
		}
	})
	golden.Ref(b, "go-ptr", "independent", 64, func(N int) {
		for i := 0; i < N; i++ {
			out[i&7] = portGoPtr(&x[i&7], &x[(i+1)&7])
		}
	})
	turn := Matrix4{{0, 1}, {-1, 0}, {2: 1}, {3: 1}}
	golden.Bench(b, impls, "chain", 64, func(fn portFn, N int) {
		m := x[0]
		for i := 0; i < N; i++ {
			m = fn(m, turn)
		}
		out[0] = m
	})
	golden.Ref(b, "by-name", "chain", 64, func(N int) {
		m := x[0]
		for i := 0; i < N; i++ {
			m = Matrix4_Mult(m, turn)
		}
		out[0] = m
	})
	golden.Ref(b, "go", "chain", 64, func(N int) {
		m := x[0]
		for i := 0; i < N; i++ {
			m = portGo(m, turn)
		}
		out[0] = m
	})
	golden.Ref(b, "go-ptr", "chain", 64, func(N int) {
		m := x[0]
		for i := 0; i < N; i++ {
			m = portGoPtr(&m, &turn)
		}
		out[0] = m
	})
}
