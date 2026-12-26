//go:build amd64

// Tests for the isolated _neg entry.
//
// Upstream: Consensys-inc-archive/quorum, crypto/bls12381/arithmetic_x86.s,
// TEXT ·_neg. The body subtracts a from the six limbs of the BLS12-381 base
// field modulus p with a plain SUBQ/SBBQ borrow chain. It uses no ADX
// instruction, so no extra build tag is needed.
//
// Semantics: c = p - a (mod 2^384). Upstream wraps the call in neg(), which
// handles a == 0 in Go (c = a) precisely because _neg returns p for a == 0;
// the "zero" vectors below therefore expect p.
package bls12381

import (
	"encoding/binary"
	"math/big"
	"math/rand"
	"testing"
)

// fe mirrors the upstream field element layout (field_element.go: type fe
// [6]uint64): six little-endian 64-bit limbs, c[0] least significant.
type fe [6]uint64

const modulusHex = "1a0111ea397fe69a4b1ba7b6434bacd764774b84f38512bf6730d2a0f6b0f6241eabfffeb153ffffb9feffffffffaaab"

var modulus = mustBig(modulusHex)

func mustBig(hex string) *big.Int {
	x, ok := new(big.Int).SetString(hex, 16)
	if !ok {
		panic("bad constant: " + hex)
	}
	return x
}

func limbsToBig(l *fe) *big.Int {
	var be [48]byte
	for i := 0; i < 6; i++ {
		binary.BigEndian.PutUint64(be[40-8*i:], l[i])
	}
	return new(big.Int).SetBytes(be[:])
}

func bigToLimbs(x *big.Int) (l fe) {
	b := x.Bytes()
	if len(b) > 48 {
		panic("value wider than 384 bits")
	}
	var be [48]byte
	copy(be[48-len(b):], b)
	for i := 0; i < 6; i++ {
		l[i] = binary.BigEndian.Uint64(be[40-8*i : 48-8*i])
	}
	return l
}

// negRef is the independent reference: c = p - a (mod 2^384).
func negRef(a *fe) fe {
	two384 := new(big.Int).Lsh(big.NewInt(1), 384)
	want := new(big.Int).Sub(modulus, limbsToBig(a))
	want.Mod(want, two384)
	return bigToLimbs(want)
}

const guardWord = 0x5a5a5a5a5a5a5a5a

// guarded catches writes past the six output limbs.
type guarded struct {
	c    fe
	post [2]uint64
}

func newGuarded() guarded {
	return guarded{
		c:    fe{guardWord, guardWord, guardWord, guardWord, guardWord, guardWord},
		post: [2]uint64{guardWord, guardWord},
	}
}

var pLimbs = fe{
	0xb9feffffffffaaab, 0x1eabfffeb153ffff, 0x6730d2a0f6b0f624,
	0x64774b84f38512bf, 0x4b1ba7b6434bacd7, 0x1a0111ea397fe69a,
}

// Known vectors with literal expected limbs, independent of negRef.
var knownVectors = []struct {
	name string
	a    fe
	want fe
}{
	{"zero->p", fe{}, pLimbs},
	{"one->p-1", fe{1}, fe{
		0xb9feffffffffaaaa, 0x1eabfffeb153ffff, 0x6730d2a0f6b0f624,
		0x64774b84f38512bf, 0x4b1ba7b6434bacd7, 0x1a0111ea397fe69a,
	}},
	{"p-1->one", fe{
		0xb9feffffffffaaaa, 0x1eabfffeb153ffff, 0x6730d2a0f6b0f624,
		0x64774b84f38512bf, 0x4b1ba7b6434bacd7, 0x1a0111ea397fe69a,
	}, fe{1}},
	{"p->zero", pLimbs, fe{}},
	{"p+1->max", fe{
		0xb9feffffffffaaac, 0x1eabfffeb153ffff, 0x6730d2a0f6b0f624,
		0x64774b84f38512bf, 0x4b1ba7b6434bacd7, 0x1a0111ea397fe69a,
	}, fe{^uint64(0), ^uint64(0), ^uint64(0), ^uint64(0), ^uint64(0), ^uint64(0)}},
}

func TestNegKnownVectors(t *testing.T) {
	for _, v := range knownVectors {
		g := newGuarded()
		a := v.a
		_neg(&g.c, &a)
		if g.c != v.want {
			t.Errorf("%s: _neg(%x) = %x, want %x", v.name, v.a, g.c, v.want)
		}
		if g.post != [2]uint64{guardWord, guardWord} {
			t.Errorf("%s: wrote past the output limbs: %x", v.name, g.post)
		}
		if a != v.a {
			t.Errorf("%s: input modified: %x", v.name, a)
		}
	}
}

func TestNegReference(t *testing.T) {
	var vectors []fe
	// Every limb of a exceeds the matching limb of p: full borrow chain.
	var chain fe
	for i := range chain {
		chain[i] = pLimbs[i] + 1
	}
	vectors = append(vectors, chain, fe{^uint64(0), ^uint64(0), ^uint64(0), ^uint64(0), ^uint64(0), ^uint64(0)})
	for i := 0; i < 6; i++ {
		var one fe
		one[i] = 1
		vectors = append(vectors, one)
		var max fe
		max[i] = ^uint64(0)
		vectors = append(vectors, max)
	}
	rng := rand.New(rand.NewSource(20261222))
	for i := 0; i < 2000; i++ {
		var a fe
		for j := range a {
			a[j] = rng.Uint64()
		}
		vectors = append(vectors, a)
	}

	for i, v := range vectors {
		want := negRef(&v)
		g := newGuarded()
		a := v
		_neg(&g.c, &a)
		if g.c != want {
			t.Fatalf("case %d: _neg(%x) = %x, want %x", i, v, g.c, want)
		}
		if g.post != [2]uint64{guardWord, guardWord} {
			t.Fatalf("case %d: wrote past the output limbs: %x", i, g.post)
		}
		if a != v {
			t.Fatalf("case %d: input modified: %x", i, a)
		}
	}
}

func TestNegInPlace(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	for i := 0; i < 256; i++ {
		var a fe
		for j := range a {
			a[j] = rng.Uint64()
		}
		want := negRef(&a)
		_neg(&a, &a)
		if a != want {
			t.Fatalf("case %d: in-place _neg = %x, want %x", i, a, want)
		}
	}
}

func BenchmarkNeg(b *testing.B) {
	var c, a fe
	a = pLimbs
	a[0]--
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_neg(&c, &a)
	}
}
