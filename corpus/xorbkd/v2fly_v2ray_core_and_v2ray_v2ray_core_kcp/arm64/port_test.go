//go:build arm64 || plan9_record

// Origin: refBkd from v2fly/v2ray-core, transport/internet/kcp/xor.go (MIT).

package kcp

import (
	"bytes"
	"fmt"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

type portFn = func(x []byte)

// refBkd is the plain Go loop of upstream's xor.go.
func refBkd(x []byte) {
	for i := len(x) - 1; i >= 4; i-- {
		x[i] ^= x[i-4]
	}
}

// refBkdWords is the fastest plain Go version, for multiples of 4.
func refBkdWords(x []byte) {
	if len(x) < 4 {
		return
	}
	var last uint32
	w := unsafe.Slice((*uint32)(unsafe.Pointer(&x[0])), len(x)/4)
	for i, v := range w {
		w[i] = v ^ last
		last = v
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for n := 8; n <= 780; n += 4 {
			for k := 0; k < 6; k++ {
				x := golden.Place[byte](k, n)
				golden.Fill(rng, x)
				switch k {
				case 4: // one word is set
					clear(x)
					x[rng.IntN(n)] = 0x81
				case 5:
					x = golden.Off[byte](4*(n/4%16), n)
					golden.Fill(rng, x)
				}
				want := bytes.Clone(x)
				refBkd(want)
				c := rec.Case(im.Name, fmt.Sprint("n", n), x)
				im.Fn(x)
				if d := golden.Diff(x, want); d != "" {
					t.Fatalf("%s n=%d k=%d: %s", im.Name, n, k, d)
				}
				c.Out(x)
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{8, 28, 100, 1352, 16384} {
		// several buffers in turn, so that no call waits for the stores of the last one
		const bufs = 8
		var p [bufs][]byte
		for i := range p {
			p[i] = make([]byte, n)
			golden.Fill(golden.NewRand(1), p[i])
		}
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(p[i%bufs])
			}
		})
		golden.Ref(b, "go", label, n, func(N int) {
			for i := 0; i < N; i++ {
				refBkdWords(p[i%bufs])
			}
		})
	}
}
