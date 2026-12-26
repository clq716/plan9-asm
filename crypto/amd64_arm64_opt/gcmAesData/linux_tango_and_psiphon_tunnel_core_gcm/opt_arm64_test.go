package gcm

import (
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"testing"
	"unsafe"

	upstream "plan9asm/amd64_arm64_opt/gcmAesData/linux_tango_and_psiphon_tunnel_core_gcm/upstream"
	"plan9asm/amd64_arm64_opt/internal/check"
)

type optFn = func(productTable *[256]byte, data []byte, T *[16]byte)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialGcmAesData)},
	{Name: "opt", Need: "pmull sha3 sve", Fn: gcmAesData},
}

func newRand(seed uint64) *rand.Rand { return check.NewRand(seed) }
func fill8(r *rand.Rand, b []byte)   { check.Fill(r, b) }

// table returns the product table of a random hash key, at an address that is
// 16-byte aligned or 8 mod 16 (as in Go's GCM struct).
func table(rng *rand.Rand, k int) *[256]byte {
	var h [16]byte
	fill8(rng, h[:])
	var t *[256]byte
	if k%2 == 0 {
		t = check.New[[256]byte](k / 2)
	} else {
		t = (*[256]byte)(check.Off[byte](8, 256))
	}
	*t = makeTable(h)
	return t
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1)
		k := 0
		for _, n := range check.Lens(272, 383, 384, 385, 511, 1040, 2047) {
			k++
			tbl := table(rng, k)
			data := check.Place[byte](k, n)
			fill8(rng, data)
			T := check.New[[16]byte](k)
			fill8(rng, T[:]) // output only
			var want [16]byte
			ghash(tbl, want[:], data)
			c := rec.Case(im.Name, fmt.Sprint("b", min(n/16, 20)), tbl, data)
			im.Fn(tbl, data, T)
			if *T != want {
				t.Fatalf("%s n=%d: %x want %x", im.Name, n, *T, want)
			}
			c.Out(T)
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	mem := make([]uint64, 40) // the table at 8 mod 16, as in Go's GCM struct
	off := (16 - uintptr(unsafe.Pointer(&mem[0]))%16) % 16
	tbl := (*[256]byte)(unsafe.Add(unsafe.Pointer(&mem[0]), off+8))
	var h [16]byte
	binary.BigEndian.PutUint64(h[:], 0x66e94bd4ef8a2c3b)
	*tbl = makeTable(h)
	for _, n := range []int{13, 16, 64, 256, 1024, 8192} {
		data := make([]byte, n)
		check.Fill(check.NewRand(5), data)
		var T [16]byte
		check.Bench(b, impls, fmt.Sprint("n=", n), n, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(tbl, data, &T)
			}
		})
	}
}
