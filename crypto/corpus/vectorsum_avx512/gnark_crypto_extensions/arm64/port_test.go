//go:build arm64 || plan9_record

package extensions

import (
	"fmt"
	"testing"
	"unsafe"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(res *[4]uint64, a *E4, N uint64)

// refSum is the scalar definition: word j of every block of 8 words goes to
// res[j%4]; an incomplete block at the end is ignored.
func refSum(res *[4]uint64, a []E4) {
	*res = [4]uint64{}
	for i, e := range a[:len(a)/2*2] {
		for j, x := range e {
			res[(i*len(e)+j)%4] += uint64(x)
		}
	}
}

// refFast keeps the sums in registers.
func refFast(res *[4]uint64, a []E4) {
	var s0, s1, s2, s3 uint64
	a = a[:len(a)&^1]
	for i := range a {
		e := &a[i]
		s0 += uint64(e[0])
		s1 += uint64(e[1])
		s2 += uint64(e[2])
		s3 += uint64(e[3])
	}
	*res = [4]uint64{s0, s1, s2, s3}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range golden.Lens(24) {
			for k := 0; k < 6; k++ {
				a := golden.Place[E4](k, n)
				words := unsafe.Slice((*uint32)(unsafe.Pointer(unsafe.SliceData(a))), n*len(E4{}))
				switch k {
				case 0, 1, 2:
					golden.Fill(rng, words)
				case 3, 4:
					golden.FillEdge(rng, words)
				case 5:
					for i := range words {
						words[i] = 1<<32 - 1
					}
				}
				var want [4]uint64
				refSum(&want, a)
				res := golden.New[[4]uint64](k / 2)
				first := unsafe.SliceData(a)
				c := rec.Case(im.Name, fmt.Sprint("n", n), a)
				im.Fn(res, first, uint64(n))
				if d := golden.Diff(res[:], want[:]); d != "" {
					t.Fatalf("%s n=%d k=%d: %s", im.Name, n, k, d)
				}
				c.Out(res)
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{2, 4 * 2, 16 * 2, 1024} {
		a := make([]E4, n)
		golden.Fill(golden.NewRand(1), unsafe.Slice((*uint32)(unsafe.Pointer(&a[0])), n*len(E4{})))
		res := make([][4]uint64, 8)
		label, bytes := fmt.Sprint("n=", n), n*int(unsafe.Sizeof(a[0]))
		golden.Bench(b, impls, label, bytes, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(&res[i&7], &a[0], uint64(n))
			}
		})
		golden.Ref(b, "go", label, bytes, func(N int) {
			for i := 0; i < N; i++ {
				refFast(&res[i&7], a)
			}
		})
	}
}
