//go:build arm64 || plan9_record

package fp448

import (
	"fmt"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(z, x *Elt)

type portInput struct {
	group string
	x     Elt
}

func portInputs(t *testing.T) (list []portInput) {
	r := golden.NewRand(448)
	hits := map[int]int{}
	add := func(in portInput) int {
		refReset()
		refMul(refLoad(&in.x), refLoad(&in.x))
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
	for i := 0; i < 1000; i++ {
		x := portRandom(r, i%3 != 0)
		if i%8 == 0 {
			x = portNear(r)
		}
		add(portInput{fmt.Sprint("n", i/50), x})
	}
	for _, event := range []int{refRippled, refHalf, refWrapped} {
		for n := 0; n < 10; {
			if add(portInput{fmt.Sprint("event", event), portElt(portRoot(r, event))})&event != 0 {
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
			x, z := golden.New[Elt](k), golden.New[Elt](k+1)
			*x = in.x
			var want Elt
			refStore(&want, refMul(refLoad(x), refLoad(x)))
			c := rec.Case(im.Name, in.group, x)
			im.Fn(z, x)
			if *z != want {
				t.Fatalf("%s x=%x: got %x want %x", im.Name, *x, *z, want)
			}
			c.Out(z)
			a := *x
			if im.Fn(&a, &a); a != want {
				t.Fatalf("%s: z == x gives another result", im.Name)
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	r := golden.NewRand(3)
	x := portRandom(r, false)
	golden.Bench(b, impls, "chained", 56, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&x, &x)
		}
	})
	golden.Ref(b, "go", "chained", 56, func(N int) {
		for i := 0; i < N; i++ {
			portSqr(&x, &x)
		}
	})
}
