//go:build arm64 || plan9_record

package extensions

import (
	"fmt"
	"testing"
	"unsafe"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(res *[24]uint64, a *E6, N uint64)

// refSum is the scalar definition: word j of every block of 48 words goes to
// res[j%24]; an incomplete block at the end is ignored.
func refSum(res *[24]uint64, a []E6) {
	*res = [24]uint64{}
	for i, e := range a[:len(a)/8*8] {
		for j, x := range e {
			res[(i*len(e)+j)%24] += uint64(x)
		}
	}
}

// refFast handles one block at a time.
func refFast(res *[24]uint64, a []E6) {
	*res = [24]uint64{}
	for ; len(a) >= 8; a = a[8:] {
		w := (*[48]uint32)(unsafe.Pointer(&a[0]))
		for j := range res {
			res[j] += uint64(w[j]) + uint64(w[j+24])
		}
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range golden.Lens(41) {
			for k := 0; k < 6; k++ {
				a := golden.Place[E6](k, n)
				words := unsafe.Slice((*uint32)(unsafe.Pointer(unsafe.SliceData(a))), n*len(E6{}))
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
				var want [24]uint64
				refSum(&want, a)
				res := golden.New[[24]uint64](k / 2)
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
	for _, n := range []int{8, 4 * 8, 16 * 8, 1024} {
		a := make([]E6, n)
		golden.Fill(golden.NewRand(1), unsafe.Slice((*uint32)(unsafe.Pointer(&a[0])), n*len(E6{})))
		res := make([][24]uint64, 8)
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
