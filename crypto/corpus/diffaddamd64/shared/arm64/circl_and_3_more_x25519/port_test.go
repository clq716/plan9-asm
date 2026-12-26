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

// portTargets solves for (mu,x1,z1,x2,z2), after the exchange, such that the last
// carry of one operation of refDiffAdd folds back: its exact result must be
// small modulo p (portTarget), or for a sum (difference) M must lie just above 2p.
var portTargets = map[int]func(r *rand.Rand, w *[5]Elt, wide bool){
	2: func(r *rand.Rand, w *[5]Elt, wide bool) {
		w[0] = portLift(r, portOver(portTarget(r, wide), portMinus(portBig(&w[1]), portBig(&w[2]))))
	},
	3: func(r *rand.Rand, w *[5]Elt, wide bool) { // A = 2^256-1
		w[1] = Elt{}
		for i := range w[2] {
			w[2][i] = 0xff
		}
		w[0] = portLift(r, portOver(big.NewInt(1+r.Int64N(37)), portMinus(portBig(&w[1]), portBig(&w[2]))))
	},
	4: func(r *rand.Rand, w *[5]Elt, wide bool) { // A = 1..12
		x, z := big.NewInt(r.Int64N(6)), big.NewInt(1+6+r.Int64N(6))
		w[1], w[2] = portElt(x), portElt(z)
		w[0] = portLift(r, portOver(big.NewInt(20+r.Int64N(18)), portMinus(x, z)))
	},
	5: func(r *rand.Rand, w *[5]Elt, wide bool) { // A+M = root
		x, z := portBig(&w[1]), portBig(&w[2])
		w[0] = portLift(r, portOver(portMinus(portRoot(r, wide), portPlus(x, z)), portMinus(x, z)))
	},
	6: func(r *rand.Rand, w *[5]Elt, wide bool) { // A-M = root
		x, z := portBig(&w[1]), portBig(&w[2])
		w[0] = portLift(r, portOver(portMinus(portPlus(x, z), portRoot(r, wide)), portMinus(x, z)))
	},
	7: func(r *rand.Rand, w *[5]Elt, wide bool) { w[4] = portFactor(r, w, 1, wide) },
	8: func(r *rand.Rand, w *[5]Elt, wide bool) { w[3] = portFactor(r, w, -1, wide) },
}

// portFactor returns target / (A + sign*M)^2.
func portFactor(r *rand.Rand, w *[5]Elt, sign int64, wide bool) Elt {
	x, z := portBig(&w[1]), portBig(&w[2])
	M := portTimes(portMinus(x, z), portBig(&w[0]))
	P := portPlus(portPlus(x, z), portTimes(M, big.NewInt(sign)))
	return portLift(r, portOver(portTarget(r, wide), portTimes(P, P)))
}

func portInputs(t *testing.T) (list []portInput) {
	r := golden.NewRand(25519)
	hit := map[int]bool{}
	add := func(group string, w [5]Elt, b uint) {
		ref := w
		refDiffAdd(&ref, b)
		for op, rare := range refRare {
			hit[op] = hit[op] || rare
		}
		list = append(list, portInput{group, w, b})
	}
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
		add(fmt.Sprint("random", i/20), w, b)
	}
	for op := range 9 {
		solve := portTargets[op]
		if solve == nil {
			continue
		}
		for n, try := 0, 0; n < 12 && try < 1000; try++ {
			var w [5]Elt
			for j := range w {
				w[j] = portRandom(r, false)
			}
			solve(r, &w, n >= 6)
			b := uint(n % 2)
			if b != 0 {
				w[1], w[2], w[3], w[4] = w[3], w[4], w[1], w[2]
			}
			ref := w
			if refDiffAdd(&ref, b); n < 6 && refRare[op] || n >= 6 && (refWrap[op] || op == 3 || op == 4) {
				add(fmt.Sprint("fold", op), w, b)
				n++
			}
		}
	}
	for op := range 9 {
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
	golden.Bench(b, impls, "chained", 160, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&w, uint(i&1))
		}
	})
	golden.Ref(b, "go", "chained", 160, func(N int) {
		for i := 0; i < N; i++ {
			portDiffAdd(&w, uint(i&1))
		}
	})
}
