package x448

import (
	"math/big"
	"math/rand"
	"testing"
)

type Elt [56]byte

var prime = func() *big.Int {
	t := new(big.Int).Lsh(big.NewInt(1), 224)
	return new(big.Int).Sub(new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 448), t), big.NewInt(1))
}()
var A24 = big.NewInt(39082)

func leToBig(x *Elt) *big.Int {
	b := make([]byte, 56)
	for i := 0; i < 56; i++ {
		b[56-1-i] = x[i]
	}
	return new(big.Int).SetBytes(b)
}

func modP(x *Elt) *big.Int { return new(big.Int).Mod(leToBig(x), prime) }

func bigToElt(v *big.Int) (e Elt) {
	b := v.FillBytes(make([]byte, 56))
	for i := 0; i < 56; i++ {
		e[i] = b[56-1-i]
	}
	return
}

func addMod(a, b *big.Int) *big.Int { return new(big.Int).Mod(new(big.Int).Add(a, b), prime) }
func subMod(a, b *big.Int) *big.Int { return new(big.Int).Mod(new(big.Int).Sub(a, b), prime) }
func mulMod(a, b *big.Int) *big.Int { return new(big.Int).Mod(new(big.Int).Mul(a, b), prime) }
func sqrMod(a *big.Int) *big.Int    { return mulMod(a, a) }
func mulA24Ref(a *big.Int) *big.Int { return mulMod(A24, a) }

func randElt(rng *rand.Rand) Elt {
	b := make([]byte, 56)
	rng.Read(b)
	return bigToElt(new(big.Int).Mod(new(big.Int).SetBytes(b), prime))
}

func edges() []Elt {
	list := []Elt{bigToElt(big.NewInt(0)), bigToElt(big.NewInt(1))}
	list = append(list, bigToElt(subMod(prime, big.NewInt(1))))
	list = append(list, bigToElt(prime))
	list = append(list, bigToElt(new(big.Int).Lsh(big.NewInt(1), 254)))
	var m Elt
	for i := range m {
		m[i] = 0xff
	}
	return append(list, m)
}

func refDouble(x, z *Elt) {
	X, Z := leToBig(x), leToBig(z)
	a := addMod(X, Z)
	b := subMod(X, Z)
	sa, sb := sqrMod(a), sqrMod(b)
	t0 := subMod(sa, sb)
	t1 := addMod(mulA24Ref(t0), sb)
	*x = bigToElt(mulMod(sa, sb))
	*z = bigToElt(mulMod(t0, t1))
}

func refDiffAdd(w *[5]Elt, b uint) {
	mu := leToBig(&w[0])
	x1, z1, x2, z2 := leToBig(&w[1]), leToBig(&w[2]), leToBig(&w[3]), leToBig(&w[4])
	if b == 1 {
		x1, x2 = x2, x1
		z1, z2 = z2, z1
	}
	// Cswap operates on w[1]<->w[3] and w[2]<->w[4] in place.
	w[3] = bigToElt(x2)
	w[4] = bigToElt(z2)
	A := addMod(x1, z1)
	B := subMod(x1, z1)
	B = mulMod(B, mu)
	x1n := addMod(A, B)
	z1n := subMod(A, B)
	x1s, z1s := sqrMod(x1n), sqrMod(z1n)
	w[1] = bigToElt(mulMod(x1s, z2))
	w[2] = bigToElt(mulMod(z1s, x2))
}

func refLadderStep(w *[5]Elt, b uint) {
	x1 := leToBig(&w[0])
	x2, z2, x3, z3 := leToBig(&w[1]), leToBig(&w[2]), leToBig(&w[3]), leToBig(&w[4])
	x2a := addMod(x2, z2)
	z2a := subMod(x2, z2)
	x3a := addMod(x3, z3)
	z3a := subMod(x3, z3)
	t0 := mulMod(x2a, z3a)
	t1 := mulMod(x3a, z2a)
	t0a := addMod(t0, t1)
	t1a := subMod(t0, t1)
	if b == 1 {
		x2, z2 = x3a, z3a
	} else {
		x2, z2 = x2a, z2a
	}
	x3n := sqrMod(t0a)
	z3n := sqrMod(t1a)
	z3o := mulMod(x1, z3n)
	x2s, z2s := sqrMod(x2), sqrMod(z2)
	t0n := subMod(x2s, z2s)
	t1n := addMod(mulA24Ref(t0n), z2s)
	x2o := mulMod(x2s, z2s)
	z2o := mulMod(t0n, t1n)
	w[1] = bigToElt(x2o)
	w[2] = bigToElt(z2o)
	w[3] = bigToElt(x3n)
	w[4] = bigToElt(z3o)
}

func TestDoubleAmd64x448(t *testing.T) {
	rng := rand.New(rand.NewSource(0xd0b1e))
	for _, x := range edges() {
		for _, z := range edges() {
			gx, gz := x, z
			rx, rz := x, z
			doubleAmd64(&gx, &gz)
			refDouble(&rx, &rz)
			if modP(&gx).Cmp(modP(&rx)) != 0 || modP(&gz).Cmp(modP(&rz)) != 0 {
				t.Fatalf("edge x/z mismatch: got (%x,%x) want (%x,%x)", modP(&gx), modP(&gz), modP(&rx), modP(&rz))
			}
		}
	}
	for i := 0; i < 128; i++ {
		x, z := randElt(rng), randElt(rng)
		gx, gz := x, z
		rx, rz := x, z
		doubleAmd64(&gx, &gz)
		refDouble(&rx, &rz)
		if modP(&gx).Cmp(modP(&rx)) != 0 || modP(&gz).Cmp(modP(&rz)) != 0 {
			t.Fatalf("iter %d mismatch: got (%x,%x) want (%x,%x)", i, modP(&gx), modP(&gz), modP(&rx), modP(&rz))
		}
	}
}

func BenchmarkDoubleAmd64x448(b *testing.B) {
	rng := rand.New(rand.NewSource(1))
	x, z := randElt(rng), randElt(rng)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		doubleAmd64(&x, &z)
	}
}
