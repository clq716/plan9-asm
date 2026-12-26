//go:build arm64 || plan9_record

package x25519

import (
	"fmt"
	"math/big"
	"math/rand/v2"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(x, z *Elt)

// refDouble doubles a point on Curve25519 in projective x coordinates, from the
// definition: x' = (x+z)^2 (x-z)^2, z' = E (121666 E + (x-z)^2), E = (x+z)^2 - (x-z)^2.
func refDouble(xp, zp *Elt) {
	refReset()
	x, z := refLoad(xp), refLoad(zp)
	A, B := refAdd(x, z), refSub(x, z) // 0, 1
	S, T := refMul(A, A), refMul(B, B) // 2, 3
	E := refSub(S, T)                  // 4
	F := refAdd(refMulA24(E), T)       // 5, 6
	x, z = refMul(S, T), refMul(E, F)  // 7, 8
	refFold(refScale(E, 121666, T))    // 9: product and addition folded together
	refStore(xp, x)
	refStore(zp, z)
}

type portInput struct {
	group string
	x, z  Elt
}

// portPoint returns x, z with x+z = A and x-z = B (mod p).
func portPoint(r *rand.Rand, A, B *big.Int) (x, z Elt) {
	two := big.NewInt(2)
	return portLift(r, portOver(portPlus(A, B), two)), portLift(r, portOver(portMinus(A, B), two))
}

// portTargets solves for inputs that make the last carry of one operation of
// refDouble fold back: its exact result must be
// small modulo p (portTarget).
var portTargets = map[int]func(r *rand.Rand, wide bool) (A, B *big.Int){
	2: func(r *rand.Rand, wide bool) (A, B *big.Int) { return portRoot(r, wide), portRandBig(r) },
	3: func(r *rand.Rand, wide bool) (A, B *big.Int) { return portRandBig(r), portRoot(r, wide) },
	4: func(r *rand.Rand, wide bool) (A, B *big.Int) { // A^2-B^2 = (A-B)*(A+B)
		u := portRandBig(r)
		v := portOver(portGap(r), u)
		two := big.NewInt(2)
		return portOver(portPlus(u, v), two), portOver(portMinus(u, v), two)
	},
	7: func(r *rand.Rand, wide bool) (A, B *big.Int) {
		A = portRandBig(r)
		return A, portOver(portRoot(r, wide), A)
	},
	8: func(r *rand.Rand, wide bool) (A, B *big.Int) { // E*(121666*E+T) = target
		E := portRandBig(r)
		T := portMinus(portOver(portTarget(r, wide), E), portTimes(E, big.NewInt(121666)))
		return portRoots(portPlus(E, T), T)
	},
	9: func(r *rand.Rand, wide bool) (A, B *big.Int) { // 121666*E+T = target
		B = portRandBig(r)
		T := portTimes(B, B)
		E := portOver(portMinus(portTarget(r, wide), T), big.NewInt(121666))
		return portRoots(portPlus(E, T), T)
	},
}

// portRoots returns A and B with S = A^2 and T = B^2, or nil if there are none.
func portRoots(S, T *big.Int) (A, B *big.Int) {
	if big.Jacobi(S, portPrime) != 1 || big.Jacobi(T, portPrime) != 1 {
		return nil, nil
	}
	return new(big.Int).ModSqrt(S, portPrime), new(big.Int).ModSqrt(T, portPrime)
}

func portInputs(t *testing.T) (list []portInput) {
	r := golden.NewRand(25519)
	hit := map[int]bool{}
	add := func(in portInput) {
		x, z := in.x, in.z
		refDouble(&x, &z)
		for op, rare := range refRare {
			hit[op] = hit[op] || rare
		}
		list = append(list, in)
	}
	for i := 0; i < 900; i++ {
		x, z := portRandom(r, i%3 == 1), portRandom(r, i%2 == 1)
		if i%5 == 4 {
			x = portNear(r)
		}
		if i%10 > 6 {
			z = portNear(r)
		}
		add(portInput{fmt.Sprint("random", i/30), x, z})
	}
	for op := range 10 {
		solve := portTargets[op]
		if solve == nil {
			continue
		}
		for n, try := 0, 0; n < 12 && try < 1000; try++ {
			A, B := solve(r, n >= 6)
			if A == nil {
				continue
			}
			x, z := portPoint(r, A, B)
			rx, rz := x, z
			refDouble(&rx, &rz)
			ok := n < 6 && refRare[op] || n >= 6 && refWrap[op]
			if op == 4 { // no second fold, but a borrow through 1, 2 or 3 limbs
				ok = refBorrows == 1+n%3
			}
			if ok {
				add(portInput{fmt.Sprint("fold", op), x, z})
				n++
			}
		}
	}
	for _, op := range []int{0, 1, 2, 3, 7, 8, 9} {
		// 5 and 6 do not exist in the port, 9 replaces them. 4 cannot fold twice:
		// S < 38 needs x+z <= 6 without a carry, and then (x-z)^2 <= S.
		if !hit[op] {
			t.Errorf("no input folds the last carry of operation %d", op)
		}
	}
	return list
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	inputs := portInputs(t)
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for k, in := range inputs {
			x, z := golden.New[Elt](k), golden.New[Elt](k+1)
			*x, *z = in.x, in.z
			wantX, wantZ := in.x, in.z
			refDouble(&wantX, &wantZ)
			c := rec.Case(im.Name, in.group, x, z)
			im.Fn(x, z)
			if *x != wantX || *z != wantZ {
				t.Fatalf("%s %s x=%x z=%x:\n got %x, %x\nwant %x, %x", im.Name, in.group, in.x, in.z, *x, *z, wantX, wantZ)
			}
			c.Out(x, z)
		}
	})
}

func BenchmarkPort(b *testing.B) {
	r := golden.NewRand(3)
	x, z := portRandom(r, false), portRandom(r, false)
	golden.Bench(b, impls, "chained", 64, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&x, &z)
		}
	})
	golden.Ref(b, "go", "chained", 64, func(N int) {
		for i := 0; i < N; i++ {
			portDouble(&x, &z)
		}
	})
}
