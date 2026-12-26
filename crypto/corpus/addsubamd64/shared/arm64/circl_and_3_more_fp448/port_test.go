//go:build arm64 || plan9_record

package fp448

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(x, y *Elt)

type portInput struct {
	group string
	x, y  Elt
}

func portInputs(t *testing.T) (list []portInput) {
	r := golden.NewRand(448)
	hits := map[int]int{}
	add := func(in portInput) int {
		refReset()
		refAdd(refLoad(&in.x), refLoad(&in.y))
		refSub(refLoad(&in.x), refLoad(&in.y))
		event := 0
		for _, e := range refEvents {
			event |= e
		}
		for bit := 1; bit < refAll; bit <<= 1 {
			if event&bit != 0 {
				hits[bit]++
			}
		}
		list = append(list, in)
		return event
	}
	for i := 0; i < 1200; i++ {
		x, y := portRandom(r, i%3 == 1), portRandom(r, i%2 == 1)
		if i%6 == 0 {
			x, y = portNear(r), portNear(r)
		}
		add(portInput{fmt.Sprint("n", i/50), x, y})
	}
	for _, event := range []int{refRippled, refHalf, refWrapped} {
		for i, solve := range []func(*rand.Rand, int) (x, y Elt){portSum, portDif} {
			for n := 0; n < 15; {
				x, y := solve(r, event)
				if add(portInput{fmt.Sprint([]string{"sum", "dif"}[i], event), x, y})&event != 0 {
					n++
				}
			}
		}
	}
	for _, event := range []int{refRippled, refHalf, refWrapped} {
		if hits[event] < 6 {
			t.Errorf("only %d inputs with event %d", hits[event], event)
		}
	}
	return list
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	inputs := portInputs(t)
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for k, in := range inputs {
			x, y := golden.New[Elt](k), golden.New[Elt](k+1)
			*x, *y = in.x, in.y
			var sum, dif Elt
			refStore(&sum, refAdd(refLoad(x), refLoad(y)))
			refStore(&dif, refSub(refLoad(x), refLoad(y)))
			c := rec.Case(im.Name, in.group, x, y)
			im.Fn(x, y)
			if *x != sum || *y != dif {
				t.Fatalf("%s x=%x y=%x: got %x, %x want %x, %x", im.Name, in.x, in.y, *x, *y, sum, dif)
			}
			c.Out(x, y)
		}
	})
}

func BenchmarkPort(b *testing.B) {
	r := golden.NewRand(3)
	x, y := portRandom(r, false), portRandom(r, false)
	golden.Bench(b, impls, "chained", 112, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&x, &y)
		}
	})
	golden.Ref(b, "go", "chained", 112, func(N int) {
		for i := 0; i < N; i++ {
			portAddsub(&x, &y)
		}
	})
}
