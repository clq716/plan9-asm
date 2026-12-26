package sm2ec

import (
	"encoding/binary"
	"math/big"
	"math/rand"
	"testing"
)

// p256OrdElement mirrors the upstream 4-word order element type (little-endian
// limb order: element[0] is the least significant word).
type p256OrdElement = [4]uint64

// sm2n is the SM2 group order n (matches the constant table in the asm).
var sm2n = func() *big.Int {
	w := []uint64{
		0x53bbf40939d54123, 0x7203df6b21c6052b,
		0xffffffffffffffff, 0xfffffffeffffffff,
	}
	v := new(big.Int)
	for i := len(w) - 1; i >= 0; i-- {
		v.Lsh(v, 64)
		v.Or(v, new(big.Int).SetUint64(w[i]))
	}
	return v
}()

// ordFromBE converts a 32-byte big-endian scalar to the little-endian limb
// element, mirroring upstream p256OrdBigToLittle.
func ordFromBE(b [32]byte) (e p256OrdElement) {
	e[3] = binary.BigEndian.Uint64(b[0:8])
	e[2] = binary.BigEndian.Uint64(b[8:16])
	e[1] = binary.BigEndian.Uint64(b[16:24])
	e[0] = binary.BigEndian.Uint64(b[24:32])
	return e
}

// ordToBE is the inverse (upstream p256OrdLittleToBig).
func ordToBE(e p256OrdElement) (out [32]byte) {
	binary.BigEndian.PutUint64(out[0:8], e[3])
	binary.BigEndian.PutUint64(out[8:16], e[2])
	binary.BigEndian.PutUint64(out[16:24], e[1])
	binary.BigEndian.PutUint64(out[24:32], e[0])
	return out
}

func beToBig(b [32]byte) *big.Int { return new(big.Int).SetBytes(b[:]) }
func bigToBE(v *big.Int) (out [32]byte) {
	v.FillBytes(out[:])
	return out
}

func TestP256OrdReduce(t *testing.T) {
	rng := rand.New(rand.NewSource(2837308))
	// Byte-order roundtrip of the BE <-> little-endian limb conversion.
	for i := 0; i < 32; i++ {
		var b [32]byte
		rng.Read(b[:])
		e := ordFromBE(b)
		if got := ordToBE(e); got != b {
			t.Fatalf("byte-order roundtrip mismatch: %x != %x", got, b)
		}
	}
	check := func(v *big.Int, tag string) {
		wantBE := bigToBE(v)
		wantElem := ordFromBE(wantBE)
		// Reference and target start from the same snapshot value.
		snap := wantElem
		sAsm := snap
		sRef := snap
		p256OrdReduce(&sAsm)
		// Reference: one conditional subtraction of n; n > 2^255 so any
		// 32-byte input is < 2n.
		ref := new(big.Int).Set(v)
		if ref.Cmp(sm2n) >= 0 {
			ref.Sub(ref, sm2n)
		}
		want := ordFromBE(bigToBE(ref))
		sRef = want
		if sAsm != want {
			t.Fatalf("%s: got %016x want %016x", tag, sAsm, want)
		}
		if sRef != sAsm {
			t.Fatalf("%s: snapshot mismatch", tag)
		}
		// Result is in [0, n-1] and congruent to the input mod n.
		gotBE := ordToBE(sAsm)
		got := beToBig(gotBE)
		if got.Cmp(sm2n) >= 0 {
			t.Fatalf("%s: result %x >= n", tag, gotBE)
		}
		if new(big.Int).Mod(v, sm2n).Cmp(got) != 0 {
			t.Fatalf("%s: result not congruent mod n", tag)
		}
	}
	check(big.NewInt(0), "zero")
	check(big.NewInt(1), "one")
	check(new(big.Int).Sub(sm2n, big.NewInt(1)), "n-1")
	check(sm2n, "n")
	check(new(big.Int).Add(sm2n, big.NewInt(1)), "n+1")
	max := new(big.Int).Lsh(big.NewInt(1), 256)
	max.Sub(max, big.NewInt(1))
	check(max, "2^256-1")
	for i := 0; i < 200; i++ {
		b := make([]byte, 32)
		rng.Read(b)
		check(new(big.Int).SetBytes(b), "random")
	}
}

func BenchmarkP256OrdReduce(b *testing.B) {
	var s p256OrdElement
	rng := rand.New(rand.NewSource(1))
	for j := range s {
		s[j] = rng.Uint64()
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		p256OrdReduce(&s)
	}
}
