package cell

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"testing"
	"unsafe"

	"plan9asm/crypto/internal/check"
	upstream "plan9asm/crypto/corpus/sha256blocks/tonutils_go_cell/arm64/upstream"
)

type optFn = func(dst *Hash, p []byte)

var impls = []check.Impl[optFn]{
	{Name: "official", Need: "sha2", Fn: check.Cast[optFn](upstream.OfficialSha256Blocks)},
	{Name: "opt", Need: "sha1 sha2", Fn: sha256Blocks},
}

// The padding of a message is what the caller appends before the call.
func pad(msg []byte, to []byte) {
	n := copy(to, msg)
	clear(to[n:])
	to[n] = 0x80
	bits := uint64(len(msg)) * 8
	for i := 0; i < 8; i++ {
		to[len(to)-1-i] = byte(bits >> (8 * i))
	}
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		for k, n := range []int{0, 1, 3, 55, 56, 63, 64, 65, 119, 120, 127, 128, 200, 247, 248, 300, 511, 512, 1000, 2000} {
			for j := 0; j < 4; j++ {
				msg := make([]byte, n)
				check.Fill(rng, msg)
				if j == 3 {
					for i := range msg {
						msg[i] = 0xff
					}
				}
				p := check.Place[byte](k+j, (n+9+63)/64*64)
				pad(msg, p)
				want := sha256.Sum256(msg)
				dst := check.New[Hash](j)
				c := rec.Case(im.Name, fmt.Sprint("n", n), p)
				im.Fn(dst, p)
				if got := *(*[32]byte)(unsafe.Pointer(dst)); got != want {
					t.Fatalf("%s n=%d: got %x want %x", im.Name, n, got, want)
				}
				c.Out(dst)
			}
		}
	})
}

var zero uint32

func BenchmarkOpt(b *testing.B) {
	for _, n := range []int{64, 128, 192, 320, 1024} {
		p := make([]byte, n)
		check.Fill(check.NewRand(3), p)
		var h Hash
		check.Bench(b, impls, fmt.Sprint("n=", n), n, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(&h, p)
			}
		})
		// chained: the next message starts where the digest says, so calls do not overlap
		q := make([]byte, n+64)
		check.Bench(b, impls, fmt.Sprint("chained n=", n), n, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(&h, q[h[0]&zero:][:n])
			}
		})
	}
	// cells: the way tonutils-go hashes cells, a preimage of 30 to 266 bytes is
	// copied into a buffer and padded, then hashed; the hashes are independent.
	for _, sizes := range [][]int{{30, 50}, {70, 100}, {140, 180}, {200, 266}, {30, 70, 100, 140, 266}} {
		rng := check.NewRand(5)
		var pre [][]byte
		for i := 0; i < 64; i++ {
			b := make([]byte, sizes[i%len(sizes)])
			check.Fill(rng, b)
			pre = append(pre, b)
		}
		buf := make([]byte, 320)
		out := make([]Hash, len(pre))
		check.Bench(b, impls, fmt.Sprint("cells ", sizes), 0, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				k := i % len(pre)
				m := pre[k]
				n := copy(buf, m)
				end := (n + 9 + 63) &^ 63
				buf[n] = 0x80
				clear(buf[n+1 : end-8])
				binary.BigEndian.PutUint64(buf[end-8:], uint64(n)<<3)
				var h Hash
				fn(&h, buf[:end])
				out[k] = h
			}
		})
	}
}
