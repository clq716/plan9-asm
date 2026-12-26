//go:build arm64 || plan9_record

package rc4

import (
	"crypto/rc4"
	"encoding/hex"
	"fmt"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(dst, src *byte, n int, state *[256]uint32, i, j *uint8)

func goXOR(dst, src []byte, s *[256]uint32, pi, pj *uint8) {
	i, j := *pi, *pj
	dst = dst[:len(src)]
	for k, v := range src {
		i++
		x := s[i]
		j += uint8(x)
		y := s[j]
		s[i], s[j] = y, x
		dst[k] = v ^ uint8(s[uint8(x+y)])
	}
	*pi, *pj = i, j
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		check := func(k, n int, start uint8, group string) {
			src, dst := golden.Place[byte](k, n), golden.Place[byte](k/2, n)
			golden.Fill(rng, src)
			if k%3 == 2 {
				dst = src
			}
			s, i, j := golden.New[[256]uint32](k), golden.New[uint8](k/2), golden.New[uint8](k/4)
			for x, v := range rng.Perm(256) {
				s[x] = uint32(v)
			}
			*i, *j = start, uint8(rng.Uint32())
			ws, wi, wj, want := *s, *i, *j, make([]byte, n)
			goXOR(want, src, &ws, &wi, &wj)
			p, q := new(byte), new(byte) // not accessed if n is 0
			if n > 0 {
				p, q = &src[0], &dst[0]
			}
			c := rec.Case(im.Name, group, src, s[:], *i, *j)
			im.Fn(q, p, n, s, i, j)
			if d := golden.Diff(dst, want); d != "" {
				t.Fatalf("%s n=%d i=%d: %s", im.Name, n, start, d)
			}
			if *s != ws || *i != wi || *j != wj {
				t.Fatalf("%s n=%d i=%d: wrong state, i or j", im.Name, n, start)
			}
			c.Out(dst, s[:], *i, *j)
		}
		for k, n := range golden.Lens(70, 255, 256, 257, 300, 1000) {
			check(k, n, uint8(rng.Uint32()), fmt.Sprint("n/16=", n/16))
		}
		for i := 0; i < 256; i++ { // every start, most lengths up to 63
			check(i, i*37%64, uint8(i), fmt.Sprint("i/16=", i/16))
		}
	})
}

// TestPortState uses states that are not permutations: all zero as after Reset, and
// words with many equal values, for which j often meets the words read ahead.
func TestPortState(t *testing.T) {
	rec := golden.Open(t, "state")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(2)
		for k := 0; k < 600; k++ {
			kind, n := k%6, 1+rng.IntN(90)
			if k%50 == 0 {
				n = 1500
			}
			s := golden.New[[256]uint32](k)
			for x := range s {
				switch kind {
				case 0:
					s[x] = 0
				case 1:
					s[x] = rng.Uint32N(256)
				case 2:
					s[x] = rng.Uint32N(3)
				case 3:
					s[x] = 255
				case 4:
					s[x] = uint32(k) & 255
				case 5:
					s[x] = uint32(x)
				}
			}
			src, dst := golden.Place[byte](k, n), golden.Place[byte](k/2, n)
			golden.Fill(rng, src)
			i, j := golden.New[uint8](k), golden.New[uint8](k/2)
			*i, *j = uint8(rng.Uint32()), uint8(rng.Uint32())
			ws, wi, wj, want := *s, *i, *j, make([]byte, n)
			goXOR(want, src, &ws, &wi, &wj)
			c := rec.Case(im.Name, fmt.Sprint("kind=", kind), src, s[:], *i, *j)
			im.Fn(&dst[0], &src[0], n, s, i, j)
			if d := golden.Diff(dst, want); d != "" {
				t.Fatalf("%s kind=%d n=%d: %s", im.Name, kind, n, d)
			}
			if *s != ws || *i != wi || *j != wj {
				t.Fatalf("%s kind=%d n=%d: wrong state, i or j", im.Name, kind, n)
			}
			c.Out(dst, s[:], *i, *j)
		}
	})
}

// TestPortVector uses the keystream for the key 01 02 03 04 05 of RFC 6229.
func TestPortVector(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		var s [256]uint32
		for i := range s {
			s[i] = uint32(i)
		}
		for i, j := 0, 0; i < 256; i++ {
			j = (j + int(s[i]) + i%5 + 1) & 255
			s[i], s[j] = s[j], s[i]
		}
		var i, j uint8
		buf := make([]byte, 32)
		im.Fn(&buf[0], &buf[0], 32, &s, &i, &j)
		const want = "b2396305f03dc027ccc3524a0a1118a86982944f18fc82d589c403a47a0d0919"
		if got := hex.EncodeToString(buf); got != want {
			t.Fatalf("%s: got %s want %s", im.Name, got, want)
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{4, 16, 64, 1024, 16384} {
		label, p := fmt.Sprint("n=", n), make([]byte, n)
		s, i, j := new([256]uint32), new(uint8), new(uint8)
		for x, v := range golden.NewRand(1).Perm(256) {
			s[x] = uint32(v)
		}
		golden.Bench(b, impls, label, n, func(fn portFn, N int) {
			for k := 0; k < N; k++ {
				fn(&p[0], &p[0], n, s, i, j)
			}
		})
		golden.Ref(b, "go", label, n, func(N int) {
			for k := 0; k < N; k++ {
				goXOR(p, p, s, i, j)
			}
		})
		golden.Ref(b, "std", label, n, func(N int) {
			c, err := rc4.NewCipher([]byte{1, 2, 3, 4, 5})
			if err != nil {
				b.Fatal(err)
			}
			for k := 0; k < N; k++ {
				c.XORKeyStream(p, p)
			}
		})
	}
}
