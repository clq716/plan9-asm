package aes

import (
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"testing"
	"unsafe"

	upstream "plan9asm/amd64_arm64_opt/gcmAesEnc/linux_ehoney_aes/upstream"
	"plan9asm/amd64_arm64_opt/internal/check"
)

type optFn = func(productTable *[256]byte, dst, src []byte, ctr, T *[16]byte, ks []uint32)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialGcmAesEnc)},
	{Name: "opt", Need: "aes pmull sha3 sve", Fn: gcmAesEnc},
}

const decrypt = false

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
		for _, nr := range []int{10, 12, 14} {
			for _, n := range check.Lens(256, 257, 300, 383, 384, 385, 511, 512, 1040, 2047) {
				k++
				ks := check.Place[uint32](k, 4*(nr+1))
				check.Fill(rng, ks)
				tbl := table(rng, k)
				ctr, T := check.New[[16]byte](k), check.New[[16]byte](k+1)
				fill8(rng, ctr[:])
				fill8(rng, T[:])
				switch k % 4 { // the low byte and the 32-bit counter wrap
				case 1:
					binary.BigEndian.PutUint32(ctr[12:], 0xfffffff0+uint32(rng.IntN(16)))
				case 2:
					ctr[15] = byte(0xf0 + rng.IntN(16))
				}
				// as in the Go version of this package (Seal): dst has room for the tag,
				// and the last partial block is stored whole, zero-padded
				buf := check.Place[byte](k, n+16)
				fill8(rng, buf)
				src, dst := buf[:n], buf
				if k%3 != 0 {
					dst = check.Place[byte](k+1, n+16)
					fill8(rng, dst)
				}
				want, wantT := append([]byte(nil), dst...), *T
				refCrypt(tbl, want[:n], src, ctr, &wantT, ks, decrypt)
				clear(want[n : (n+15)&^15])
				c := rec.Case(im.Name, fmt.Sprint("nr", nr, "b", min(n/16, 40)), tbl, src, ctr, T, ks)
				im.Fn(tbl, dst, src, ctr, T, ks)
				if d := check.Diff(dst, want); d != "" || *T != wantT {
					t.Fatalf("%s nr=%d n=%d inplace=%v: dst %s, T %x want %x", im.Name, nr, n, k%3 == 0, d, *T, wantT)
				}
				c.Out(dst, T)
			}
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	for _, c := range []struct{ nr, n int }{{10, 16}, {10, 64}, {10, 256}, {10, 1024}, {10, 8192}, {14, 1024}} {
		rng := check.NewRand(7)
		ks := make([]uint32, 4*(c.nr+1))
		check.Fill(rng, ks)
		mem := make([]uint64, 40) // the table at 8 mod 16, as in Go's GCM struct
		off := (16 - uintptr(unsafe.Pointer(&mem[0]))%16) % 16
		tbl := (*[256]byte)(unsafe.Add(unsafe.Pointer(&mem[0]), off+8))
		var h [16]byte
		*tbl = makeTable(h)
		src, dst := make([]byte, c.n), make([]byte, c.n+16)
		var ctr, T [16]byte
		check.Bench(b, impls, fmt.Sprintf("aes%d-n=%d", 32*c.nr-192, c.n), c.n, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(tbl, dst, src, &ctr, &T, ks)
			}
		})
	}
}
