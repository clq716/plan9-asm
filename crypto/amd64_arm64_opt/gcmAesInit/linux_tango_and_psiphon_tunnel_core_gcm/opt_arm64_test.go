package gcm

import (
	"fmt"
	"math/rand/v2"
	"testing"
	"unsafe"

	upstream "plan9asm/amd64_arm64_opt/gcmAesInit/linux_tango_and_psiphon_tunnel_core_gcm/upstream"
	"plan9asm/amd64_arm64_opt/internal/check"
)

type optFn = func(productTable *[256]byte, ks []uint32)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialGcmAesInit)},
	{Name: "opt", Need: "aes pmull sha3", Fn: gcmAesInit},
}

func newRand(seed uint64) *rand.Rand { return check.NewRand(seed) }
func fill8(r *rand.Rand, b []byte)   { check.Fill(r, b) }

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1)
		for k := 0; k < 150; k++ {
			nr := []int{10, 12, 14}[k%3]
			ks := check.Place[uint32](k, 4*(nr+1))
			if k%5 == 0 { // a real key schedule
				key := make([]byte, 4*(nr-6))
				fill8(rng, key)
				copy(ks, keyWords(expand(key)))
			} else {
				check.Fill(rng, ks)
			}
			var tbl *[256]byte
			if k%2 == 0 {
				tbl = check.New[[256]byte](k)
			} else {
				tbl = (*[256]byte)(check.Off[byte](8, 256))
			}
			fill8(rng, tbl[:])
			want := makeTable(aesBlock(keyBytes(ks), [16]byte{}))
			c := rec.Case(im.Name, fmt.Sprint("nr", nr), ks)
			im.Fn(tbl, ks)
			if *tbl != want {
				t.Fatalf("%s nr=%d k=%d: table\n%x want\n%x", im.Name, nr, k, *tbl, want)
			}
			c.Out(tbl)
		}
	})
}

func keyWords(b []byte) []uint32 {
	w := make([]uint32, len(b)/4)
	for i := range w {
		w[i] = uint32(b[4*i]) | uint32(b[4*i+1])<<8 | uint32(b[4*i+2])<<16 | uint32(b[4*i+3])<<24
	}
	return w
}

func BenchmarkOpt(b *testing.B) {
	mem := make([]uint64, 40) // the table at 8 mod 16, as in Go's GCM struct
	off := (16 - uintptr(unsafe.Pointer(&mem[0]))%16) % 16
	tbl := (*[256]byte)(unsafe.Add(unsafe.Pointer(&mem[0]), off+8))
	for _, nr := range []int{10, 14} {
		ks := make([]uint32, 4*(nr+1))
		check.Fill(check.NewRand(3), ks)
		check.Bench(b, impls, fmt.Sprint("aes", 32*nr-192), 256, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(tbl, ks)
			}
		})
	}
}
