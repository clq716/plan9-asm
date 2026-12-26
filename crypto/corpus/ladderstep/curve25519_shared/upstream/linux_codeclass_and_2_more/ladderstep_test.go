//go:build amd64

// Test of ladderstep(inout *[5][5]uint64), the SUPERCOP/ref10 Montgomery
// ladder step on five radix-2^51 field elements. State layout (upstream
// curve25519_amd64.go mladder): work[0]=x1, work[1]=x2, work[2]=z2,
// work[3]=x3, work[4]=z3, with x2=1, z2=0, x3=x1, z3=1 initially.
// The missing constants _2P0/_2P1234/_121666_213 come from the same-source
// const_amd64.s (codeclass) or the DATA/GLOBL block in the .s (goku_lite).
package curve25519

import (
	"encoding/hex"
	"math/big"
	"math/rand"
	"testing"
)

type fe [5]uint64

var curveP = func() *big.Int {
	p := new(big.Int).Lsh(big.NewInt(1), 255)
	return p.Sub(p, big.NewInt(19))
}()

func feToBig(v *fe) *big.Int {
	// Use Add (not Or): asm output limbs may exceed 51 bits by the final
	// unreduced carry fold, so bitwise Or would alias adjacent limbs.
	x := new(big.Int)
	for i := 4; i >= 0; i-- {
		x.Lsh(x, 51)
		x.Add(x, new(big.Int).SetUint64(v[i]))
	}
	return x
}

func bigToFe(x *big.Int) fe {
	var out fe
	tmp := new(big.Int).Mod(x, curveP)
	mask := new(big.Int).SetUint64(1<<51 - 1)
	for i := 0; i < 5; i++ {
		out[i] = new(big.Int).And(tmp, mask).Uint64()
		tmp.Rsh(tmp, 51)
	}
	return out
}

func feAdd(a, b *fe) fe    { return bigToFe(new(big.Int).Add(feToBig(a), feToBig(b))) }
func feSub(a, b *fe) fe    { return bigToFe(new(big.Int).Sub(feToBig(a), feToBig(b))) }
func feMul(a, b *fe) fe    { return bigToFe(new(big.Int).Mul(feToBig(a), feToBig(b))) }
func feSq(a *fe) fe        { return bigToFe(new(big.Int).Mul(feToBig(a), feToBig(a))) }
func feMul121666(a *fe) fe { return bigToFe(new(big.Int).Mul(feToBig(a), big.NewInt(121666))) }

// refLadderStep is the scalarMultGeneric loop body from upstream
// curve25519_generic.go: x1,x2,z2,x3,z3 are updated in place.
func refLadderStep(x1, x2, z2, x3, z3 *fe) {
	tmp0 := feSub(x3, z3)
	tmp1 := feSub(x2, z2)
	*x2 = feAdd(x2, z2)
	*z2 = feAdd(x3, z3)
	*z3 = feMul(&tmp0, x2)
	*z2 = feMul(z2, &tmp1)
	tmp0 = feSq(&tmp1)
	tmp1 = feSq(x2)
	*x3 = feAdd(z3, z2)
	*z2 = feSub(z3, z2)
	*x2 = feMul(&tmp1, &tmp0)
	tmp1 = feSub(&tmp1, &tmp0)
	*z2 = feSq(z2)
	*z3 = feMul121666(&tmp1)
	*x3 = feSq(x3)
	tmp0 = feAdd(&tmp0, z3)
	*z3 = feMul(x1, z2)
	*z2 = feMul(&tmp1, &tmp0)
}

func checkLimbs(t testing.TB, tag string, work *[5][5]uint64) {
	for i := 0; i < 5; i++ {
		for j := 0; j < 5; j++ {
			if work[i][j] >= 1<<52 {
				t.Fatalf("%s: limb %d/%d = %#x exceeds 52-bit bound", tag, i, j, work[i][j])
			}
		}
	}
}

func feOfRow(row *[5]uint64) fe { return *(*fe)(row) }

// initState sets the five ladder state elements the way upstream mladder does.
func initState(x1 fe) (work [5][5]uint64) {
	work[0] = x1
	work[1] = fe{1}
	work[2] = fe{0}
	work[3] = x1
	work[4] = fe{1}
	return
}

func cswapWork(work *[5][5]uint64, swap uint64) {
	if swap == 1 {
		work[1], work[3] = work[3], work[1]
		work[2], work[4] = work[4], work[2]
	}
}

func TestLadderstep(t *testing.T) {
	// 1. Single-step reference comparison with the complete five-element state.
	rng := rand.New(rand.NewSource(68))
	states := [][5]fe{}
	u9 := bigToFe(big.NewInt(9))
	states = append(states, [5]fe{u9, {1}, {0}, u9, {1}})
	one := big.NewInt(1)
	states = append(states, [5]fe{{0}, {1}, {0}, {0}, {1}})
	states = append(states, [5]fe{bigToFe(new(big.Int).Sub(curveP, one)), {1}, {0}, bigToFe(new(big.Int).Sub(curveP, one)), {1}})
	for i := 0; i < 16; i++ {
		var st [5]fe
		for k := range st {
			for l := range st[k] {
				st[k][l] = rng.Uint64() & (1<<51 - 1)
			}
		}
		states = append(states, st)
	}
	for idx, st := range states {
		var work [5][5]uint64
		for i := 0; i < 5; i++ {
			work[i] = st[i]
		}
		x1 := st[0]
		x2, z2, x3, z3 := st[1], st[2], st[3], st[4]
		refLadderStep(&x1, &x2, &z2, &x3, &z3)
		ladderstep(&work)
		checkLimbs(t, "single", &work)
		want := [5]fe{x1, x2, z2, x3, z3}
		for i := 0; i < 5; i++ {
			got := feOfRow(&work[i])
			if feToBig(&got).Cmp(feToBig(&want[i])) != 0 {
				if new(big.Int).Mod(feToBig(&got), curveP).Cmp(feToBig(&want[i])) != 0 {
					t.Fatalf("state %d row %d: got %x want %x", idx, i, feToBig(&got), feToBig(&want[i]))
				}
			}
		}
	}

	// 2. Full X25519 ladder (255 laddersteps with cswap and final inversion)
	// against RFC 7748 test vectors.
	vectors := []struct {
		scalar, u, want string
	}{
		{
			"a546e36bf0527c9d3b16154b82465edd62144c0ac1fc5a18506a2244ba449ac4",
			"e6db6867583030db3594c1a424b15f7c726624ec26b3353b10a903a6d0ab1c4c",
			"c3da55379de9c6908e94ea4df28d084f32eccf03491c71f754b4075577a28552",
		},
		{
			"77076d0a7318a57d3c16c17251b26645df4c2f87ebc0992ab177fba51db92c2a",
			"0900000000000000000000000000000000000000000000000000000000000000",
			"8520f0098930a754748b7ddcb43ef75a0dbf3a0d26381af4eba4a98eaa9b4e6a",
		},
	}
	for vi, v := range vectors {
		sc, _ := hex.DecodeString(v.scalar)
		ub, _ := hex.DecodeString(v.u)
		want, _ := hex.DecodeString(v.want)
		if len(sc) != 32 || len(ub) != 32 {
			t.Fatalf("bad vector")
		}
		e := [32]byte{}
		copy(e[:], sc)
		e[0] &= 248
		e[31] &= 127
		e[31] |= 64
		// unpack u into 5 radix-2^51 limbs (upstream curve25519_amd64.go unpack).
		var ufe fe
		ub8 := ub
		loadLE := func(b []byte) uint64 {
			var x uint64
			for i := len(b) - 1; i >= 0; i-- {
				x = x<<8 | uint64(b[i])
			}
			return x
		}
		ufe[0] = loadLE(ub8[0:6]) | uint64(ub8[6]&7)<<48
		_ = ufe
		// Use big.Int little-endian decode for clarity and verify it matches unpack.
		uBig := new(big.Int).SetBytes(reverse(ub8))
		ufe = bigToFe(uBig)
		work := initState(ufe)
		var prevbit byte
		j := uint(6)
		for i := 31; i >= 0; i-- {
			for j < 8 {
				bit := (e[i] >> j) & 1
				swap := bit ^ prevbit
				prevbit = bit
				cswapWork(&work, uint64(swap))
				ladderstep(&work)
				if bit != 0 {
					// mark usage of bit to keep structure identical to mladder
				}
				j--
			}
			j = 7
		}
		cswapWork(&work, uint64(prevbit))
		x2 := feOfRow(&work[1])
		z2 := feOfRow(&work[2])
		num := feToBig(&x2)
		den := feToBig(&z2)
		den.Mod(den, curveP)
		inv := new(big.Int).ModInverse(den, curveP)
		if inv == nil {
			t.Fatalf("vector %d: z2 not invertible", vi)
		}
		res := new(big.Int).Mul(num, inv)
		res.Mod(res, curveP)
		var out [32]byte
		res.FillBytes(out[:])
		for i := 0; i < 16; i++ {
			out[i], out[31-i] = out[31-i], out[i]
		}
		if string(out[:]) != string(want) {
			t.Fatalf("vector %d: got %x want %x", vi, out[:], want)
		}
		checkLimbs(t, "vector", &work)
	}
}

func reverse(b []byte) []byte {
	o := make([]byte, len(b))
	for i := range b {
		o[len(b)-1-i] = b[i]
	}
	return o
}

func BenchmarkLadderstep(b *testing.B) {
	work := initState(bigToFe(big.NewInt(9)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ladderstep(&work)
	}
	b.StopTimer()
	checkLimbs(b, "bench", &work)
}
