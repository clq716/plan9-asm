//go:build arm64 || plan9_record

package fp448

import (
	"fmt"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(z, x, y *Elt)

type portInput struct {
	group string
	x, y  Elt
}

func portInputs(t *testing.T) (list []portInput) {
	r := golden.NewRand(448)
	hits := map[int]int{}
	add := func(in portInput) int {
		refReset()
		refMul(refLoad(&in.x), refLoad(&in.y))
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
	for i := 0; i < 800; i++ {
		x, y := portRandom(r, i%3 == 1), portRandom(r, i%2 == 1)
		if i%6 == 0 {
			x, y = portNear(r), portNear(r)
		}
		add(portInput{fmt.Sprint("n", i/50), x, y})
	}
	for _, event := range []int{refRippled, refHalf, refWrapped} {
		for n := 0; n < 10; {
			y := portRandom(r, false)
			x := portOver(portTarget(r, event, false), portBig(&y))
			if add(portInput{fmt.Sprint("event", event), portElt(x), y})&event != 0 {
				n++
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
			x, y, z := golden.New[Elt](k), golden.New[Elt](k+1), golden.New[Elt](k)
			*x, *y = in.x, in.y
			var want Elt
			refStore(&want, refMul(refLoad(x), refLoad(y)))
			c := rec.Case(im.Name, in.group, x, y)
			im.Fn(z, x, y)
			if *z != want {
				t.Fatalf("%s x=%x y=%x: got %x want %x", im.Name, *x, *y, *z, want)
			}
			c.Out(z)
			a, b := *x, *y
			im.Fn(&a, &a, y) // z aliases x
			im.Fn(&b, x, &b) // z aliases y
			if a != want || b != want {
				t.Fatalf("%s: aliased operands give another result", im.Name)
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	r := golden.NewRand(3)
	x, y := portRandom(r, false), portRandom(r, false)
	golden.Bench(b, impls, "chained", 56, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&x, &x, &y)
		}
	})
	golden.Ref(b, "go", "chained", 56, func(N int) {
		for i := 0; i < N; i++ {
			portMul(&x, &x, &y)
		}
	})
}
