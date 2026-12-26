//go:build arm64 || plan9_record

package x25519

import (
	"fmt"
	"math/big"
	"math/rand/v2"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(w *[5]Elt, b uint)

// refLadder is the Montgomery ladder step on w = (x1,x2,z2,x3,z3) from the
// definition of Curve25519: (x3,z3) = P2+P3 and (x2,z2) = 2*(b == 0 ? P2 : P3).
func refLadder(w *[5]Elt, b uint) {
	refReset()
	x1, x2, z2, x3, z3 := refLoad(&w[0]), refLoad(&w[1]), refLoad(&w[2]), refLoad(&w[3]), refLoad(&w[4])
	A, B := refAdd(x2, z2), refSub(x2, z2)     // 0, 1
	C, D := refAdd(x3, z3), refSub(x3, z3)     // 2, 3
	AD, CB := refMul(A, D), refMul(C, B)       // 4, 5
	sum, dif := refAdd(AD, CB), refSub(AD, CB) // 6, 7
	x3 = refMul(sum, sum)                      // 8
	dd := refMul(dif, dif)                     // 9
	z3 = refMul(x1, dd)                        // 10
	if b != 0 {
		A, B = C, D
	}
	S, T := refMul(A, A), refMul(B, B)  // 11, 12
	E := refSub(S, T)                   // 13
	F := refAdd(refMulA24(E), T)        // 14, 15
	x2, z2 = refMul(S, T), refMul(E, F) // 16, 17
	refFold(refScale(E, 121666, T))     // 18: product and addition folded together
	refStore(&w[1], x2)
	refStore(&w[2], z2)
	refStore(&w[3], x3)
	refStore(&w[4], z3)
}

type portInput struct {
	group string
	w     [5]Elt
	b     uint
}

// portWork builds a w with x2+z2 = A, x2-z2 = B, x3+z3 = C, x3-z3 = D (mod p),
// swapping the two points for b != 0 so that A and B are always the selected pair.
func portWork(r *rand.Rand, b uint, x1, A, B, C, D *big.Int) (w [5]Elt) {
	if b != 0 {
		A, B, C, D = C, D, A, B
	}
	two := big.NewInt(2)
	w[0] = portLift(r, x1)
	w[1], w[2] = portLift(r, portOver(portPlus(A, B), two)), portLift(r, portOver(portMinus(A, B), two))
	w[3], w[4] = portLift(r, portOver(portPlus(C, D), two)), portLift(r, portOver(portMinus(C, D), two))
	return w
}

// portTargets solves for inputs that make the last carry of one operation fold
// back: its exact result must be
// small modulo p (portTarget), or for a sum (difference)
// the operands must lie just above 2p. Keys are operation numbers in refLadder.
var portTargets = map[int]func(r *rand.Rand, b uint, wide bool) ([5]Elt, bool){
	4: func(r *rand.Rand, b uint, wide bool) ([5]Elt, bool) {
		return portProduct(r, portTarget(r, wide), portRandBig(r)), true
	},
	5: func(r *rand.Rand, b uint, wide bool) ([5]Elt, bool) {
		return portProduct(r, portRandBig(r), portTarget(r, wide)), true
	},
	6: func(r *rand.Rand, b uint, wide bool) ([5]Elt, bool) {
		return portProduct(r, big.NewInt(25+r.Int64N(13)), big.NewInt(25+r.Int64N(13))), true
	},
	7: func(r *rand.Rand, b uint, wide bool) ([5]Elt, bool) { // D is exactly 0, C*B lands just above 2p
		x3, x := portRandom(r, false), portRandBig(r)
		B := portOver(big.NewInt(1+r.Int64N(37)), portPlus(portBig(&x3), portBig(&x3)))
		return [5]Elt{portRandom(r, false), portLift(r, x), portLift(r, portMinus(x, B)), x3, x3}, true
	},
	8: func(r *rand.Rand, b uint, wide bool) ([5]Elt, bool) { // A*D + C*B = root
		A, B, D := portRandBig(r), portRandBig(r), portRandBig(r)
		C := portOver(portMinus(portRoot(r, wide), portTimes(A, D)), B)
		return portWork(r, b, portRandBig(r), A, B, C, D), true
	},
	9: func(r *rand.Rand, b uint, wide bool) ([5]Elt, bool) { // A*D - C*B = root
		A, B, D := portRandBig(r), portRandBig(r), portRandBig(r)
		C := portOver(portMinus(portTimes(A, D), portRoot(r, wide)), B)
		return portWork(r, b, portRandBig(r), A, B, C, D), true
	},
	10: func(r *rand.Rand, b uint, wide bool) ([5]Elt, bool) {
		A, B, C, D := portRandBig(r), portRandBig(r), portRandBig(r), portRandBig(r)
		d := portMinus(portTimes(A, D), portTimes(C, B))
		return portWork(r, b, portOver(portTarget(r, wide), portTimes(d, d)), A, B, C, D), true
	},
	11: func(r *rand.Rand, b uint, wide bool) ([5]Elt, bool) {
		return portWork(r, b, portRandBig(r), portRoot(r, wide), portRandBig(r), portRandBig(r), portRandBig(r)), true
	},
	12: func(r *rand.Rand, b uint, wide bool) ([5]Elt, bool) {
		return portWork(r, b, portRandBig(r), portRandBig(r), portRoot(r, wide), portRandBig(r), portRandBig(r)), true
	},
	13: func(r *rand.Rand, b uint, wide bool) ([5]Elt, bool) { // A^2-B^2 = (A-B)*(A+B)
		u := portRandBig(r)
		v := portOver(portGap(r), u)
		two := big.NewInt(2)
		return portWork(r, b, portRandBig(r), portOver(portPlus(u, v), two), portOver(portMinus(u, v), two), portRandBig(r), portRandBig(r)), true
	},
	16: func(r *rand.Rand, b uint, wide bool) ([5]Elt, bool) {
		A := portRandBig(r)
		return portWork(r, b, portRandBig(r), A, portOver(portRoot(r, wide), A), portRandBig(r), portRandBig(r)), true
	},
	17: func(r *rand.Rand, b uint, wide bool) ([5]Elt, bool) { // E*(121666*E+T) = target
		E := portRandBig(r)
		T := portMinus(portOver(portTarget(r, wide), E), portTimes(E, big.NewInt(121666)))
		return portRoots(r, b, portPlus(E, T), T)
	},
	18: func(r *rand.Rand, b uint, wide bool) ([5]Elt, bool) { // 121666*E+T = target
		B := portRandBig(r)
		T := portTimes(B, B)
		E := portOver(portMinus(portTarget(r, wide), T), big.NewInt(121666))
		return portRoots(r, b, portPlus(E, T), T)
	},
}

// portProduct chooses (x2+z2)*(x3-z3) = ad and (x3+z3)*(x2-z2) = cb.
func portProduct(r *rand.Rand, ad, cb *big.Int) [5]Elt {
	A, B := portRandBig(r), portRandBig(r)
	return portWork(r, 0, portRandBig(r), A, B, portOver(cb, B), portOver(ad, A))
}

// portRoots returns inputs with S = A^2 and T = B^2 if both are squares.
func portRoots(r *rand.Rand, b uint, S, T *big.Int) (w [5]Elt, ok bool) {
	if big.Jacobi(S, portPrime) != 1 || big.Jacobi(T, portPrime) != 1 {
		return w, false
	}
	A, B := new(big.Int).ModSqrt(S, portPrime), new(big.Int).ModSqrt(T, portPrime)
	return portWork(r, b, portRandBig(r), A, B, portRandBig(r), portRandBig(r)), true
}

func portInputs(t *testing.T) (list []portInput) {
	r := golden.NewRand(25519)
	hit := map[string]bool{}
	add := func(group string, w [5]Elt, b uint) {
		ref := w
		refLadder(&ref, b)
		for op, rare := range refRare {
			if rare {
				hit[fmt.Sprint(op, "b", min(b, 1))] = true
			}
		}
		list = append(list, portInput{group, w, b})
	}
	for i := 0; i < 600; i++ {
		var w [5]Elt
		for j := range w {
			switch {
			case i%3 == 2 && r.IntN(2) == 0:
				w[j] = portNear(r)
			default:
				w[j] = portRandom(r, i%3 == 1)
			}
		}
		b := uint(i / 3 % 2)
		if i%13 == 0 { // any nonzero b selects the other point
			b = []uint{2, 1 << 32, 1 << 63, ^uint(0)}[i/13%4]
		}
		add(fmt.Sprint("random", i/20), w, b)
	}
	// The sums and differences of one point: both coordinates close to 0 or 2^256.
	for op := range 4 {
		for n, try := 0, 0; n < 4 && try < 1000; try++ {
			var w [5]Elt
			for j := range w {
				w[j] = portRandom(r, false)
			}
			w[1+op/2*2], w[2+op/2*2] = portNear(r), portNear(r)
			b := uint(n % 2)
			ref := w
			refLadder(&ref, b)
			if refRare[op] {
				add(fmt.Sprint("fold", op), w, b)
				n++
			}
		}
	}
	for op := range 19 {
		solve := portTargets[op]
		if solve == nil {
			continue
		}
		for n, try := 0, 0; n < 12 && try < 1000; try++ {
			b := uint(n % 2)
			w, ok := solve(r, b, n >= 6)
			if !ok {
				continue
			}
			ref := w
			refLadder(&ref, b)
			ok = n < 6 && refRare[op] || n >= 6 && (refWrap[op] || op == 6 || op == 7)
			if op == 13 { // no second fold, but a borrow through 1, 2 or 3 limbs
				ok = refBorrows == 1+n%3
			}
			if ok {
				add(fmt.Sprint("fold", op), w, b)
				n++
			}
		}
	}
	for op := range 19 {
		if op >= 13 && op <= 15 {
			// 14 and 15 do not exist in the port, 18 replaces them. 13 cannot fold twice:
			// S < 38 needs x+z <= 6 without a carry, and then (x-z)^2 <= S.
			continue
		}
		for b := range 2 {
			if !hit[fmt.Sprint(op, "b", b)] {
				t.Errorf("no input folds the last carry of operation %d with b=%d", op, b)
			}
		}
	}
	return list
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	inputs := portInputs(t)
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for k, in := range inputs {
			w := golden.New[[5]Elt](k)
			*w = in.w
			want := in.w
			refLadder(&want, in.b)
			c := rec.Case(im.Name, in.group, w, in.b)
			im.Fn(w, in.b)
			if *w != want {
				t.Fatalf("%s %s b=%d w=%x:\n got %x\nwant %x", im.Name, in.group, in.b, in.w, *w, want)
			}
			c.Out(w)
		}
	})
}

func BenchmarkPort(b *testing.B) {
	r := golden.NewRand(3)
	var w [5]Elt
	for i := range w {
		w[i] = portRandom(r, false)
	}
	golden.Bench(b, impls, "chained", 160, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&w, uint(i&1))
		}
	})
	golden.Ref(b, "go", "chained", 160, func(N int) {
		for i := 0; i < N; i++ {
			portLadderStep(&w, uint(i&1))
		}
	})
}
