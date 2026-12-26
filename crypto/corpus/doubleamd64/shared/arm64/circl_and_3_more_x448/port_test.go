//go:build arm64 || plan9_record

package x448

import (
	"fmt"
	"math/big"
	"math/rand/v2"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(x, z *Elt)

// refDouble doubles a point on Curve448 in projective x coordinates, from the
// definition: x' = (x+z)^2 (x-z)^2, z' = E (39082 E + (x-z)^2), E = (x+z)^2 - (x-z)^2.
func refDouble(xp, zp *Elt) {
	refReset()
	x, z := refLoad(xp), refLoad(zp)
	A, B := refAdd(x, z), refSub(x, z) // 0, 1
	S, T := refMul(A, A), refMul(B, B) // 2, 3
	E := refSub(S, T)                  // 4
	F := refAdd(refMulA24(E), T)       // 5, 6
	x, z = refMul(S, T), refMul(E, F)  // 7, 8
	refScale(E, T)                     // 9: product and addition folded together
	refStore(xp, x)
	refStore(zp, z)
}

type portInput struct {
	group string
	x, z  Elt
}

// portSolve returns inputs for which operation op of refDouble is likely to have the
// given event; the exact result of that operation must be a special number modulo p.
func portSolve(r *rand.Rand, op, event int) (x, z Elt, ok bool) {
	A, B := portRandBig(r), portRandBig(r)
	switch op {
	case 0:
		x, z = portSum(r, event)
		return x, z, true
	case 1:
		x, z = portDif(r, event)
		return x, z, true
	case 2:
		A = portRoot(r, event)
	case 3:
		B = portRoot(r, event)
	case 4: // A^2-B^2 = (A-B)*(A+B) = target
		v := portOver(portTarget(r, event, true), A)
		A, B = portTimes(portPlus(A, v), portHalf), portTimes(portMinus(A, v), portHalf)
	case 7: // (A*B)^2 = target
		B = portOver(portRoot(r, event), A)
	case 8, 9:
		var S, T *big.Int
		if op == 8 { // E*(39082*E+T) = target
			T = portMinus(portOver(portTarget(r, event, false), A), portTimes(A, big.NewInt(39082)))
			S = portPlus(A, T)
		} else { // 39082*E+T = target
			T = portTimes(B, B)
			S = portPlus(portOver(portMinus(portTarget(r, event, false), T), big.NewInt(39082)), T)
		}
		if big.Jacobi(S, portPrime) != 1 || big.Jacobi(T, portPrime) != 1 {
			return x, z, false
		}
		A.ModSqrt(S, portPrime)
		B.ModSqrt(T, portPrime)
	}
	return portLift(r, portTimes(portPlus(A, B), portHalf)), portLift(r, portTimes(portMinus(A, B), portHalf)), true
}

func portInputs(t *testing.T) (list []portInput) {
	r := golden.NewRand(448)
	for i := 0; i < 900; i++ {
		x, z := portRandom(r, i%3 == 1), portRandom(r, i%2 == 1)
		if i%5 == 4 {
			x = portNear(r)
		}
		if i%10 > 6 {
			z = portNear(r)
		}
		list = append(list, portInput{fmt.Sprint("random", i/30), x, z})
	}
	for op := range 10 {
		for _, event := range []int{refRippled, refHalf, refWrapped} {
			if op == 5 || op == 6 || op == 4 && event == refWrapped {
				// 5 and 6 do not exist in the port, 9 replaces them. 4 cannot
				// borrow twice, see suba24 in csrc/gen.py.
				continue
			}
			try := 0
			for n := 0; n < 3; {
				if try++; try > 200 {
					t.Fatalf("operation %d never has event %d", op, event)
				}
				x, z, ok := portSolve(r, op, event)
				if !ok {
					continue
				}
				rx, rz := x, z
				if refDouble(&rx, &rz); refEvents[op]&event != 0 {
					list = append(list, portInput{fmt.Sprint("op", op), x, z})
					n++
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
	golden.Bench(b, impls, "chained", 112, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&x, &z)
		}
	})
	golden.Ref(b, "go", "chained", 112, func(N int) {
		for i := 0; i < N; i++ {
			portDouble(&x, &z)
		}
	})
}
