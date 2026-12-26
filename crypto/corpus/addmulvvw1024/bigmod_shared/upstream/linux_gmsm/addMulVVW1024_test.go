package bigmod

import (
	"math/big"
	"math/rand"
	"testing"
)

// supportADX mirrors upstream gmsm/tango bigmod nat_asm.go; the amd64 kernel
// branches on it (CMPB ·supportADX+0(SB)). Tests flip it to cover both the
// baseline MULQ and the ADX/BMI2 path on amd64.
var supportADX = true

// refBig computes z + x*y with 1024-bit operands as an independent oracle and
// returns the expected z words plus the carry beyond 16 words.
func refBig(z, x []uint, y uint) ([]uint, uint) {
	zb := new(big.Int)
	xb := new(big.Int)
	for i := len(z) - 1; i >= 0; i-- {
		zb.Lsh(zb, 64)
		zb.Or(zb, new(big.Int).SetUint64(uint64(z[i])))
		xb.Lsh(xb, 64)
		xb.Or(xb, new(big.Int).SetUint64(uint64(x[i])))
	}
	prod := new(big.Int).Mul(xb, new(big.Int).SetUint64(uint64(y)))
	prod.Add(prod, zb)
	mask := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), uint(64*len(z))), big.NewInt(1))
	carry := new(big.Int).Rsh(prod, uint(64*len(z)))
	lo := new(big.Int).And(prod, mask)
	out := make([]uint, len(z))
	tmp := new(big.Int)
	wordMask := new(big.Int).SetUint64(^uint64(0))
	for i := 0; i < len(z); i++ {
		tmp.And(lo, wordMask)
		out[i] = uint(tmp.Uint64())
		lo.Rsh(lo, 64)
	}
	return out, uint(carry.Uint64())
}

func fillW(b []uint, seed uint64) {
	for i := range b {
		seed = seed*6364136223846793005 + 1442695040888963407
		b[i] = uint(seed)
	}
}

func checkOne(t *testing.T, tag string, z, x []uint, y uint) {
	t.Helper()
	zOrig := append([]uint(nil), z...)
	xOrig := append([]uint(nil), x...)
	wantZ, wantC := refBig(zOrig, xOrig, y)
	gotC := addMulVVW1024(&z[0], &x[0], y)
	if gotC != wantC {
		t.Fatalf("%s: carry = %#x, want %#x", tag, gotC, wantC)
	}
	for i := range z {
		if z[i] != wantZ[i] {
			t.Fatalf("%s: z[%d] = %#x, want %#x (y=%#x x0=%#x z0=%#x)", tag, i, z[i], wantZ[i], y, xOrig[0], zOrig[0])
		}
	}
	for i := range x {
		if x[i] != xOrig[i] {
			t.Fatalf("%s: x modified at %d", tag, i)
		}
	}
	// mutate z further must change result (proves kernel reads current z)
	z2 := append([]uint(nil), zOrig...)
	for i := range z2 {
		z2[i] ^= 0x5a5a5a5a5a5a5a5a
	}
	wantZ2, wantC2 := refBig(z2, xOrig, y)
	gotC2 := addMulVVW1024(&z2[0], &x[0], y)
	if gotC2 != wantC2 {
		t.Fatalf("%s: xor-z carry = %#x, want %#x", tag, gotC2, wantC2)
	}
	for i := range z2 {
		if z2[i] != wantZ2[i] {
			t.Fatalf("%s: xor-z z[%d] = %#x, want %#x", tag, i, z2[i], wantZ2[i])
		}
	}
}

func runAddMulVVWSuite(t *testing.T, tag string) {
	t.Helper()
	const words = 16 // 1024 bits = 16 uint64 words
	rng := rand.New(rand.NewSource(20261223))
	for iter := 0; iter < 12; iter++ {
		z := make([]uint, words)
		x := make([]uint, words)
		rng.Read(bytesOf(z))
		rng.Read(bytesOf(x))
		y := uint(rng.Uint64())
		if iter == 0 {
			y = 0
		}
		if iter == 1 {
			y = ^uint(0)
		}
		checkOne(t, tag+" random", z, x, y)
	}
	// carry/overflow edges
	edges := []struct {
		name string
		z, x uint
		y    uint
	}{
		{"all-ones*1", ^uint(0), ^uint(0), 1},
		{"all-ones*max", ^uint(0), ^uint(0), ^uint(0)},
		{"zeros*max", 0, ^uint(0), ^uint(0)},
		{"max*0", ^uint(0), ^uint(0), 0},
		{"mix", 0xfedcba9876543210, 0x0123456789abcdef, 0x8000000000000001},
	}
	for _, e := range edges {
		z := make([]uint, words)
		x := make([]uint, words)
		for i := range z {
			z[i], x[i] = e.z, e.x
		}
		checkOne(t, tag+" "+e.name, z, x, e.y)
	}
	// single-word carry propagation chain: x[0]=max,y=max, z all max
	z := make([]uint, words)
	x := make([]uint, words)
	x[0] = ^uint(0)
	for i := range z {
		z[i] = ^uint(0)
	}
	checkOne(t, tag+" carry-chain", z, x, ^uint(0))
}

func bytesOf(u []uint) []byte {
	return unsafeSlice(u)
}

func TestAddMulVVW1024(t *testing.T) {
	// Baseline path (supportADX=false) and ADX path (supportADX=true). On
	// arm64 the second variable is not read by the kernel; both calls still
	// check the same 64-bit-word result.
	for _, adx := range []bool{false, true} {
		supportADX = adx
		name := "mulq"
		if adx {
			name = "adx"
		}
		runAddMulVVWSuite(t, name)
	}
	supportADX = true
}

var sinkCarry uint

func BenchmarkAddMulVVW1024(b *testing.B) {
	z := make([]uint, 16)
	x := make([]uint, 16)
	fillW(z, 1)
	fillW(x, 2)
	b.SetBytes(8 * 16)
	b.ResetTimer()
	var c uint
	for i := 0; i < b.N; i++ {
		c = addMulVVW1024(&z[0], &x[0], uint(i))
	}
	sinkCarry = c
}
