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

// refDiffAdd works on w = (mu,x1,z1,x2,z2): after exchanging the points for
// b != 0, (x1,z1) = (z2*(A+M)^2, x2*(A-M)^2) with A = x1+z1, M = mu*(x1-z1).
func refDiffAdd(w *[5]Elt, b uint) {
	refReset()
	if b != 0 {
		w[1], w[2], w[3], w[4] = w[3], w[4], w[1], w[2]
	}
	mu, x1, z1, x2, z2 := refLoad(&w[0]), refLoad(&w[1]), refLoad(&w[2]), refLoad(&w[3]), refLoad(&w[4])
	A, B := refAdd(x1, z1), refSub(x1, z1) // 0, 1
	M := refMul(B, mu)                     // 2
	P, Q := refAdd(A, M), refSub(A, M)     // 3, 4
	R, V := refMul(P, P), refMul(Q, Q)     // 5, 6
	refStore(&w[1], refMul(R, z2))         // 7
	refStore(&w[2], refMul(V, x2))         // 8
}

type portInput struct {
	group string
	w     [5]Elt
	b     uint
}

// portSolve returns (mu,x1,z1,x2,z2), after the exchange, for which operation op of
// refDiffAdd is likely to have the given event; the exact result of that operation
// must be a special number modulo p.
func portSolve(r *rand.Rand, op, event int) (w [5]Elt) {
	for j := range w {
		w[j] = portRandom(r, false)
	}
	switch op {
	case 0:
		w[1], w[2] = portSum(r, event)
		return w
	case 1:
		w[1], w[2] = portDif(r, event)
		return w
	}
	j192 := new(big.Int).Lsh(big.NewInt(1+r.Int64N(1<<31)), 192)
	if event == refWrapped && op == 3 { // x1+z1 = 2^448-1 and M = p + j*2^192
		w[2] = w[1]
		for i := range w[1] {
			w[2][i] ^= 0xff
		}
	}
	if event == refWrapped && op == 4 { // x1+z1 = 7 and M = p + 7 + j*2^192
		w[1], w[2] = Elt{3}, Elt{4}
	}
	x, z := portBig(&w[1]), portBig(&w[2])
	A, B, M := portPlus(x, z), portMinus(x, z), new(big.Int)
	switch op {
	case 2:
		M = portTarget(r, event, false)
	case 3:
		if M = portMinus(portTarget(r, event, false), A); event == refWrapped {
			M = j192
		}
	case 4:
		if M = portMinus(A, portTarget(r, event, true)); event == refWrapped {
			M = j192.Add(j192, big.NewInt(7))
		}
	case 5: // A+M = root
		M = portMinus(portRoot(r, event), A)
	case 6: // A-M = root
		M = portMinus(A, portRoot(r, event))
	case 7, 8: // x1' = z2*(A+M)^2, z1' = x2*(A-M)^2
		M = portTimes(B, portBig(&w[0]))
		P := portPlus(A, M)
		if op == 8 {
			P = portMinus(A, M)
		}
		w[11-op] = portElt(portOver(portTarget(r, event, false), portTimes(P, P)))
		return w
	}
	w[0] = portLift(r, portOver(M, B))
	return w
}

func portInputs(t *testing.T) (list []portInput) {
	r := golden.NewRand(448)
	for i := 0; i < 700; i++ {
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
		if i%13 == 0 { // any nonzero b exchanges the points
			b = []uint{2, 1 << 32, 1 << 63, ^uint(0)}[i/13%4]
		}
		list = append(list, portInput{fmt.Sprint("random", i/20), w, b})
	}
	for op := range 9 {
		for _, event := range []int{refRippled, refHalf, refWrapped} {
			try := 0
			for b := uint(0); b < 2; {
				if try++; try > 200 {
					t.Fatalf("operation %d never has event %d", op, event)
				}
				w := portSolve(r, op, event)
				if b != 0 {
					w[1], w[2], w[3], w[4] = w[3], w[4], w[1], w[2]
				}
				ref := w
				if refDiffAdd(&ref, b); refEvents[op]&event != 0 {
					list = append(list, portInput{fmt.Sprint("op", op), w, b})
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
			refDiffAdd(&want, in.b)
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
			portDiffAdd(&w, uint(i&1))
		}
	})
}
