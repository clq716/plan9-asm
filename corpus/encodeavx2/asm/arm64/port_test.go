//go:build arm64 || plan9_record

// Origin: portLUT from segmentio/asm, base64/base64_amd64.go (MIT-0).

package base64

import (
	"encoding/base64"
	"fmt"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(dst []byte, src []byte, lut *int8) (int, int)

// The alphabets that the upstream package accepts: standard, URL and IMAP.
const portLetters = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"

var portAlphabets = []string{portLetters + "+/", portLetters + "-_", portLetters + "+,"}

// portLUT builds the table like enableEncodeAVX2 upstream: the distance from the
// value to its character for A-Z, a-z and each value from 52 on.
func portLUT(k int, alphabet string) *int8 {
	lut := golden.New[[32]int8](k)
	clear(lut[:])
	lut[0], lut[1] = 'A', 'a'-26
	for i, ch := range alphabet[52:] {
		lut[2+i] = int8(ch) - 52 - int8(i)
	}
	return &lut[0]
}

// refBlocks is the number of 24-byte blocks: one, then more while 32 bytes remain.
func refBlocks(n int) int {
	k := 1
	for n -= 24; n >= 32; n -= 24 {
		k++
	}
	return k
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		check := func(group string, k int, src []byte) {
			t.Helper()
			alphabet := portAlphabets[k%3]
			lut := portLUT(k/2, alphabet)
			blocks := refBlocks(len(src))
			dst := golden.Place[byte](k, 32*blocks)
			want := base64.NewEncoding(alphabet).EncodeToString(src[:24*blocks])
			c := rec.Case(im.Name, group, src, lut)
			w, r := im.Fn(dst, src, lut)
			if w != 32*blocks || r != 24*blocks {
				t.Fatalf("%s %s len=%d: got %d, %d want %d, %d", im.Name, group, len(src), w, r, 32*blocks, 24*blocks)
			}
			if d := golden.Diff(dst, []byte(want)); d != "" {
				t.Fatalf("%s %s len=%d k=%d: %s", im.Name, group, len(src), k, d)
			}
			c.Out(w, r, dst)
		}
		for n := 28; n < 300; n++ {
			for k := 0; k < 3; k++ {
				src := golden.Place[byte](k+n, n)
				golden.Fill(rng, src)
				check(fmt.Sprint("n", n), k+n, src)
			}
		}
		for k := 0; k < 12; k++ {
			src := golden.Place[byte](k, 1000+rng.IntN(1000))
			golden.Fill(rng, src)
			check("long", k, src)
		}
		// Every value at every position of the output.
		for v := 0; v < 64; v++ {
			for _, n := range []int{28, 100} {
				src := golden.Place[byte](v, n)
				for i := range src {
					word := 0
					for j := range 4 {
						word = word<<6 | (v+i/3*5+j)&63
					}
					src[i] = byte(word >> (16 - i%3*8))
				}
				check("values", v, src)
			}
		}
	})
}

// portGo encodes three bytes at a time.
func portGo(dst, src []byte, alphabet *[64]byte) {
	for len(src) >= 3 && len(dst) >= 4 {
		v := uint(src[0])<<16 | uint(src[1])<<8 | uint(src[2])
		dst[0], dst[1], dst[2], dst[3] = alphabet[v>>18&63], alphabet[v>>12&63], alphabet[v>>6&63], alphabet[v&63]
		src, dst = src[3:], dst[4:]
	}
}

func BenchmarkPort(b *testing.B) {
	alphabet := [64]byte([]byte(portAlphabets[0]))
	for _, n := range []int{28, 56, 80, 128, 1024, 49152} {
		src := make([]byte, n)
		golden.Fill(golden.NewRand(1), src)
		dst, lut := make([]byte, 2*n), portLUT(0, portAlphabets[0])
		part := src[:24*refBlocks(n)]
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, len(part), func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(dst, src, lut)
			}
		})
		golden.Ref(b, "go", label, len(part), func(N int) {
			for i := 0; i < N; i++ {
				portGo(dst, part, &alphabet)
			}
		})
		golden.Ref(b, "std", label, len(part), func(N int) {
			for i := 0; i < N; i++ {
				base64.StdEncoding.Encode(dst, part)
			}
		})
	}
}
