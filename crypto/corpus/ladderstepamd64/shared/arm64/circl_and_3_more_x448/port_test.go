//go:build arm64 || plan9_record

package x448

import (
	"fmt"
	"math/big"
	"math/rand/v2"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(w *[5]Elt, b uint)

// refLadder is the Montgomery ladder step on w = (x1,x2,z2,x3,z3) from the
// definition of Curve448: (x3,z3) = P2+P3 and (x2,z2) = 2*(b == 0 ? P2 : P3).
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
	refScale(E, T)                      // 18: product and addition folded together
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
// exchanging the two points for b != 0 so that A and B are always the selected pair.
func portWork(r *rand.Rand, b uint, x1, A, B, C, D *big.Int) (w [5]Elt) {
	if b != 0 {
		A, B, C, D = C, D, A, B
	}
	w[0] = portLift(r, x1)
	w[1], w[2] = portLift(r, portTimes(portPlus(A, B), portHalf)), portLift(r, portTimes(portMinus(A, B), portHalf))
	w[3], w[4] = portLift(r, portTimes(portPlus(C, D), portHalf)), portLift(r, portTimes(portMinus(C, D), portHalf))
	return w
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

// portSolve returns inputs for which operation op of refLadder is likely to have the
// given event; the exact result of that operation must be a special number modulo p.
func portSolve(r *rand.Rand, op, event int, b uint) (w [5]Elt, ok bool) {
	A, B, C, D := portRandBig(r), portRandBig(r), portRandBig(r), portRandBig(r)
	x1 := portRandBig(r)
	switch op {
	case 0, 1, 2, 3:
		for j := range w {
			w[j] = portRandom(r, false)
		}
		if op%2 == 0 {
			w[1+op], w[2+op] = portSum(r, event)
		} else {
			w[op], w[1+op] = portDif(r, event)
		}
	case 4:
		w = portProduct(r, portTarget(r, event, false), A)
	case 5:
		w = portProduct(r, A, portTarget(r, event, false))
	case 6:
		if event == refWrapped { // both products lie between p and 2^448
			A.Rsh(A, 448-190)
			B.Sub(portPhi, A)
			A.Add(A, C.Lsh(big.NewInt(1+r.Int64N(1<<30)), 192))
		} else {
			B = portMinus(portTarget(r, event, false), A)
		}
		w = portProduct(r, A, B)
	case 7:
		if event == refWrapped { // D is exactly 0, C*B = p + j*2^192
			for j := range w {
				w[j] = portRandom(r, false)
			}
			w[4] = w[3]
			j := new(big.Int).Lsh(big.NewInt(1+r.Int64N(1<<31)), 192)
			w[2] = portElt(portMinus(portBig(&w[1]), portOver(j, portPlus(portBig(&w[3]), portBig(&w[3])))))
		} else {
			w = portProduct(r, A, portMinus(A, portTarget(r, event, true)))
		}
	case 8: // A*D + C*B = root
		w = portWork(r, b, x1, A, B, portOver(portMinus(portRoot(r, event), portTimes(A, D)), B), D)
	case 9: // A*D - C*B = root
		w = portWork(r, b, x1, A, B, portOver(portMinus(portTimes(A, D), portRoot(r, event)), B), D)
	case 10:
		d := portMinus(portTimes(A, D), portTimes(C, B))
		w = portWork(r, b, portOver(portTarget(r, event, false), portTimes(d, d)), A, B, C, D)
	case 11:
		w = portWork(r, b, x1, portRoot(r, event), B, C, D)
	case 12:
		w = portWork(r, b, x1, A, portRoot(r, event), C, D)
	case 13: // A^2-B^2 = (A-B)*(A+B) = target
		v := portOver(portTarget(r, event, true), A)
		w = portWork(r, b, x1, portTimes(portPlus(A, v), portHalf), portTimes(portMinus(A, v), portHalf), C, D)
	case 16: // (A*B)^2 = target
		w = portWork(r, b, x1, A, portOver(portRoot(r, event), A), C, D)
	case 17: // E*(39082*E+T) = target
		T := portMinus(portOver(portTarget(r, event, false), A), portTimes(A, big.NewInt(39082)))
		return portRoots(r, b, portPlus(A, T), T)
	case 18: // 39082*E+T = target
		T := portTimes(B, B)
		return portRoots(r, b, portPlus(portOver(portMinus(portTarget(r, event, false), T), big.NewInt(39082)), T), T)
	}
	return w, true
}

func portInputs(t *testing.T) (list []portInput) {
	r := golden.NewRand(448)
	add := func(group string, w [5]Elt, b uint) { list = append(list, portInput{group, w, b}) }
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
	for op := range 19 {
		for _, event := range []int{refRippled, refHalf, refWrapped} {
			if op == 14 || op == 15 || op == 13 && event == refWrapped {
				// 14 and 15 do not exist in the port, 18 replaces them. 13 cannot
				// borrow twice, see suba24 in csrc/gen.py.
				continue
			}
			try := 0
			for b := uint(0); b < 2; {
				if try++; try > 200 {
					t.Fatalf("operation %d never has event %d", op, event)
				}
				w, ok := portSolve(r, op, event, b)
				if !ok {
					continue
				}
				ref := w
				if refLadder(&ref, b); refEvents[op]&event != 0 {
					add(fmt.Sprint("op", op), w, b)
					b++
				}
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
	golden.Bench(b, impls, "chained", 280, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&w, uint(i&1))
		}
	})
	golden.Ref(b, "go", "chained", 280, func(N int) {
		for i := 0; i < N; i++ {
			portLadderStep(&w, uint(i&1))
		}
	})
}
