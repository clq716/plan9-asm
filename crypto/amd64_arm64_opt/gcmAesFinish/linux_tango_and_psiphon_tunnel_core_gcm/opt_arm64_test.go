package gcm

import (
	"encoding/binary"
	"fmt"
	"math/bits"
	"math/rand/v2"
	"testing"
	"unsafe"

	upstream "plan9asm/amd64_arm64_opt/gcmAesFinish/linux_tango_and_psiphon_tunnel_core_gcm/upstream"
	"plan9asm/amd64_arm64_opt/internal/check"
)

type optFn = func(productTable *[256]byte, tagMask, T *[16]byte, pLen, dLen uint64)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialGcmAesFinish)},
	{Name: "opt", Need: "pmull sha3", Fn: gcmAesFinish},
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

// refFinish: the length block in the internal form, one multiplication by H, back to
// bytes, XOR with the tag mask.
func refFinish(tbl *[256]byte, mask, T *[16]byte, pLen, dLen uint64) (out [16]byte) {
	x := xor(ld(T[:]), lanes{dLen << 3, pLen << 3})
	x = mulH(x, ld(tbl[224:]), ld(tbl[240:]))
	st(out[:], lanes{bits.ReverseBytes64(x[0]), bits.ReverseBytes64(x[1])})
	for i := range out {
		out[i] ^= mask[i]
	}
	return
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1)
		for k := 0; k < 300; k++ {
			tbl := table(rng, k)
			mask, T := check.New[[16]byte](k), check.New[[16]byte](k+1)
			fill8(rng, mask[:])
			fill8(rng, T[:])
			pLen, dLen := rng.Uint64()>>rng.IntN(64), rng.Uint64()>>rng.IntN(64)
			switch k % 5 {
			case 0:
				pLen, dLen = 0, 0
			case 1:
				pLen, dLen = uint64(k), 13
			case 2:
				pLen, dLen = 1<<36-32, ^uint64(0)
			}
			want := refFinish(tbl, mask, T, pLen, dLen)
			c := rec.Case(im.Name, fmt.Sprint("k", k%5), tbl, mask, T, pLen, dLen)
			im.Fn(tbl, mask, T, pLen, dLen)
			if *T != want {
				t.Fatalf("%s k=%d: %x want %x", im.Name, k, *T, want)
			}
			c.Out(T)
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	// as the corpus benchmark: the tag of the previous call is the next accumulator
	mem := make([]uint64, 40) // the table at 8 mod 16, as in Go's GCM struct
	off := (16 - uintptr(unsafe.Pointer(&mem[0]))%16) % 16
	tbl := (*[256]byte)(unsafe.Add(unsafe.Pointer(&mem[0]), off+8))
	var h, mask, T [16]byte
	binary.BigEndian.PutUint64(h[:], 0x66e94bd4ef8a2c3b)
	*tbl = makeTable(h)
	check.Bench(b, impls, "finish", 16, func(fn optFn, N int) {
		for i := 0; i < N; i++ {
			fn(tbl, &mask, &T, 0, 128)
		}
	})
}
