package field4x64

import (
	"encoding/binary"
	"math/big"
	"math/rand"
	"testing"
)

// p = 2^256 - 0x1000003D1, the secp256k1 field prime: squareReduceADX folds
// the 512-bit square twice with the constant 0x1000003D1 = 2^256 mod p and
// subtracts p once conditionally.
var fieldP = new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(0x1000003D1))

func limbsToBig(l *[4]uint64) *big.Int {
	v := new(big.Int)
	for i := 3; i >= 0; i-- {
		v.Lsh(v, 64)
		v.Or(v, new(big.Int).SetUint64(l[i]))
	}
	return v
}

func bigToLimbs(v *big.Int) [4]uint64 {
	var l [4]uint64
	mask := new(big.Int).SetUint64(^uint64(0))
	for i := 0; i < 4; i++ {
		l[i] = new(big.Int).And(new(big.Int).Rsh(v, uint(64*i)), mask).Uint64()
	}
	return l
}

// refSquareReduce returns a*a mod p.
func refSquareReduce(a *[4]uint64) [4]uint64 {
	x := limbsToBig(a)
	x.Mul(x, x)
	x.Mod(x, fieldP)
	return bigToLimbs(x)
}

type squareCase struct {
	a [4]uint64
	r [4]uint64
}

// Frozen vectors: r = a*a mod p, computed with Python big integers.
var squareVectors = []squareCase{
	{[4]uint64{1, 0, 0, 0}, [4]uint64{1, 0, 0, 0}},
	{[4]uint64{2, 0, 0, 0}, [4]uint64{4, 0, 0, 0}},
	{[4]uint64{3, 0, 0, 0}, [4]uint64{9, 0, 0, 0}},
	{[4]uint64{7, 0, 0, 0}, [4]uint64{49, 0, 0, 0}},
	// p-1 and p-2
	{[4]uint64{18446744069414583342, 18446744073709551615, 18446744073709551615, 18446744073709551615}, [4]uint64{1, 0, 0, 0}},
	{[4]uint64{18446744069414583341, 18446744073709551615, 18446744073709551615, 18446744073709551615}, [4]uint64{4, 0, 0, 0}},
	// 2^255
	{[4]uint64{0, 0, 0, 9223372036854775808}, [4]uint64{4611688115445408564, 0, 0, 4611686018427387904}},
	// 2^256-1
	{[4]uint64{18446744073709551615, 18446744073709551615, 18446744073709551615, 18446744073709551615}, [4]uint64{8383777114368, 1, 0, 0}},
	{[4]uint64{9255003132036915216, 16208702246097035408, 18296678255634148267, 5124095576030430}, [4]uint64{14566330526774733752, 13320069524344592163, 13651382479287257864, 122819249526401755}},
	{[4]uint64{17485029721327973432, 7283207964119141687, 890727360438182992, 15149836622520594227}, [4]uint64{12530749416110527688, 8505139802724016736, 3204982110434437090, 10257364895426478167}},
	{[4]uint64{1736392818365009963, 10750541312280087032, 16781078052021535861, 3960482443532127989}, [4]uint64{15632801551401775376, 15244857778836742799, 8041723415080933581, 17922400644461587862}},
	{[4]uint64{1585446675937841368, 7713914763314685786, 4439448776366754703, 10165027665383847897}, [4]uint64{7269507365641432876, 17495170886874870384, 10263526755493094812, 5939634663247655624}},
}

func TestSquareReduceADX(t *testing.T) {
	for i, c := range squareVectors {
		// The reference must agree with the frozen vector.
		if got := refSquareReduce(&c.a); got != c.r {
			t.Fatalf("vector %d: reference %v != frozen %v", i, got, c.r)
		}
		var r [4]uint64
		squareReduceADX(&r, &c.a)
		if r != c.r {
			t.Fatalf("vector %d: a=%v got %v, want %v", i, c.a, r, c.r)
		}
	}

	// Differential against math/big over the whole 256-bit input range.
	rng := rand.New(rand.NewSource(11))
	for i := 0; i < 200; i++ {
		var raw [32]byte
		rng.Read(raw[:])
		var a [4]uint64
		for j := range a {
			a[j] = binary.LittleEndian.Uint64(raw[8*j:])
		}
		var r [4]uint64
		squareReduceADX(&r, &a)
		want := refSquareReduce(&a)
		if r != want {
			t.Fatalf("case %d: a=%v got %v, want %v", i, a, r, want)
		}
		if limbsToBig(&r).Cmp(fieldP) >= 0 {
			t.Fatalf("case %d: result is not reduced: %v", i, r)
		}
	}

	// r and a may alias: the input is read before the output is written.
	var a [4]uint64 = squareVectors[8].a
	squareReduceADX(&a, &a)
	if a != squareVectors[8].r {
		t.Fatalf("aliased: got %v, want %v", a, squareVectors[8].r)
	}
}

func BenchmarkSquareReduceADX(b *testing.B) {
	a := squareVectors[8].a
	var r [4]uint64
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		squareReduceADX(&r, &a)
	}
}
