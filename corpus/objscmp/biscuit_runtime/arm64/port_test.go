//go:build arm64 || plan9_record

package runtime

import (
	"fmt"
	"math"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(a *Resobjs_t, b *Resobjs_t) uint

func refObjscmp(a, b *Resobjs_t) (mask uint) {
	for i := range a {
		if int32(a[i]) > int32(b[i]) {
			mask |= 1 << i
		}
	}
	return mask
}

// refFast is plain Go without unpredictable branches.
func refFast(a, b *Resobjs_t) (mask uint) {
	for i := range a {
		// the sign of the 64-bit difference tells whether b[i] < a[i]
		mask |= uint(uint64(int64(int32(b[i]))-int64(int32(a[i])))>>63) << i
	}
	return mask
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		try := func(group string, a, b *Resobjs_t) {
			t.Helper()
			c := rec.Case(im.Name, group, a, b)
			got := im.Fn(a, b)
			if want := refObjscmp(a, b); got != want || refFast(a, b) != want {
				t.Fatalf("%s %s: got %#x want %#x", im.Name, group, got, want)
			}
			c.Out(got)
		}
		for k := 0; k < 400; k++ {
			a, b := golden.New[Resobjs_t](k), golden.New[Resobjs_t](k/2)
			golden.Fill(rng, a[:])
			golden.Fill(rng, b[:])
			switch k % 4 {
			case 1: // sign boundary
				golden.FillEdge(rng, a[:])
				golden.FillEdge(rng, b[:])
			case 2: // neighbours: equal, one more, one less
				for i := range a {
					b[i] = a[i] + uint32(rng.IntN(3)) - 1
				}
			case 3: // differs only in one half or one byte of the element
				for i := range a {
					b[i] = a[i] ^ 1<<rng.IntN(32)
				}
			}
			try(fmt.Sprint("i", k/10), a, b)
		}
		// one element differs, in each position and direction
		low, high := uint32(1<<31), uint32(math.MaxInt32) // MinInt32 and MaxInt32
		for i := 0; i < 24; i++ {
			a, b := golden.New[Resobjs_t](i), golden.New[Resobjs_t](i+1)
			for _, v := range [][2]uint32{{0, 1}, {low, high}, {high, low}, {1<<32 - 1, 0}, {0, 0}} {
				for j := range a {
					a[j], b[j] = v[0], v[0]
				}
				b[i] = v[1]
				try("one", a, b)
				try("one", b, a)
			}
			try("same", a, a)
		}
		for _, v := range [][2]uint32{{0, 1}, {low, high}, {1<<32 - 1, 0}} {
			a, b := golden.New[Resobjs_t](0), golden.New[Resobjs_t](1)
			for j := range a {
				a[j], b[j] = v[0], v[1]
			}
			try("all", a, b)
			try("all", b, a)
		}
	})
}

var portSink uint

func BenchmarkPort(b *testing.B) {
	x := make([]Resobjs_t, 512) // half of it is used as a, half as b
	rng := golden.NewRand(2)
	for i := range x {
		golden.Fill(rng, x[i][:])
	}
	golden.Bench(b, impls, "random", 192, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			portSink += fn(&x[i&255], &x[256+i&255])
		}
	})
	golden.Ref(b, "go", "random", 192, func(N int) {
		for i := 0; i < N; i++ {
			portSink += refFast(&x[i&255], &x[256+i&255])
		}
	})
	golden.Ref(b, "branches", "random", 192, func(N int) {
		for i := 0; i < N; i++ {
			portSink += refObjscmp(&x[i&255], &x[256+i&255])
		}
	})
}
