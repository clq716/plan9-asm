//go:build arm64 || plan9_record

package pixelconv

import (
	"encoding/binary"
	"fmt"
	"math/bits"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(dst, src []byte)

// refSwap exchanges bytes 0 and 2 of every whole pixel and sets byte 3 to 0xff.
func refSwap(dst, src []byte) {
	for i := range src[:len(src)&^3] {
		if dst[i] = 0xff; i%4 < 3 {
			dst[i] = src[i&^3+2-i%4]
		}
	}
}

// goSwap reverses the bytes of two pixels at once and undoes the exchange of the
// pixels with a rotation. Then byte 3 is in front and the others follow in the wanted order.
func goSwap(dst, src []byte) {
	dst = dst[:len(src)]
	for len(src) >= 8 && len(dst) >= 8 {
		p := binary.LittleEndian.Uint64(src)
		q := bits.RotateLeft64(bits.ReverseBytes64(p), 32)
		binary.LittleEndian.PutUint64(dst, q>>8|0xff<<24|0xff<<56)
		src, dst = src[8:], dst[8:]
	}
	refSwap(dst, src)
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	rec16 := golden.Open(t, "floor16")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range golden.Lens(290, 511, 512, 1000, 1024, 4096) {
			for k := 0; k < 5; k++ {
				ns, nd := n, n
				switch k {
				case 1:
					ns += rng.IntN(70)
				case 2:
					nd += rng.IntN(70)
				}
				src, dst := golden.Place[byte](k, ns), golden.Place[byte](k+k/2, nd)
				off := rng.IntN(64)
				if k == 3 {
					src, dst = golden.Off[byte](off, ns), golden.Off[byte](off/2*2+1, nd)
				}
				if nt := im.Name == "avx2nt"; nt { // aligned stores only
					dst = golden.Off[byte](0, nd)
				}
				golden.Fill(rng, src)
				golden.Fill(rng, dst)
				in := append([]byte(nil), src...)
				if k == 4 && im.Name != "avx2nt" { // in place
					dst = src
				} else if k == 4 {
					copy(dst, src)
				}
				// The AVX2 versions stop at a multiple of 32, SSSE3 and the port at 16.
				done, r := n&^15, rec
				if n&16 != 0 {
					if r = rec16; im.Need == "avx2" {
						done = n &^ 31
					}
				}
				want := append([]byte(nil), dst...)
				refSwap(want[:done], in[:done])
				if r == rec16 && im.Need == "avx2" {
					im.Fn(dst, src)
				} else {
					c := r.Case(im.Name, fmt.Sprint("n", n/8), dst, src)
					im.Fn(dst, src)
					c.Out(dst)
				}
				if d := golden.Diff(dst, want); d != "" {
					t.Fatalf("%s n=%d k=%d: %s", im.Name, n, k, d)
				}
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{16, 48, 240, 1024, 65536, 16 << 20} {
		label, src, dst := fmt.Sprint("n=", n), golden.Off[byte](0, n), golden.Off[byte](0, n)
		golden.Bench(b, impls, label, n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(dst, src)
			}
		})
		golden.Ref(b, "go", label, n, func(N int) {
			for i := 0; i < N; i++ {
				goSwap(dst, src)
			}
		})
	}
}
