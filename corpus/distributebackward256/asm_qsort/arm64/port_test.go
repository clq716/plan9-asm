//go:build arm64 || plan9_record

package qsort

import (
	"fmt"
	"math/bits"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

type portItem = struct {
	a uint64
	b uint64
	c uint64
	d uint64
}

type portFn = func(data, scratch []portItem, limit, lo, hi int) int

const portFields = 4

// portWords returns the items as fields, most significant first.
func portWords(s []portItem) []uint64 {
	return unsafe.Slice((*uint64)(unsafe.Pointer(unsafe.SliceData(s))), len(s)*portFields)
}

func refLess(a, b *portItem) bool {
	x, y := (*[portFields]uint64)(unsafe.Pointer(a)), (*[portFields]uint64)(unsafe.Pointer(b))
	for i := range x {
		if x[i] != y[i] {
			return x[i] < y[i]
		}
	}
	return false
}

// refDistribute is the definition: items >= pivot move up over the gaps, the
// others go to scratch from its start. lo itself is not scanned.
func refDistribute(data, scratch []portItem, limit, lo, hi int) (last, count int) {
	pivot := data[0]
	i := hi
	for ; i > lo && count < limit; i-- {
		v := data[i]
		if refLess(&v, &pivot) {
			scratch[count] = v
			count++
		} else {
			data[i+count] = v
		}
	}
	return i + count, count
}

// refFast is the fastest plain Go version found: it stores every item twice, so
// that no branch depends on the data.
func refFast(data, scratch []portItem, limit, lo, hi int) int {
	pivot := data[0]
	count, i := 0, hi
	for ; i > lo && count < limit; i-- {
		v := data[i]
		_, less := bits.Sub64(v.d, pivot.d, 0)
		_, less = bits.Sub64(v.c, pivot.c, less)
		_, less = bits.Sub64(v.b, pivot.b, less)
		_, less = bits.Sub64(v.a, pivot.a, less)
		data[i+count] = v
		scratch[count] = v
		count += int(less)
	}
	return i + count
}

// portKeys fills s with items around the pivot s[0].
func portKeys(rng interface{ Uint64() uint64 }, s []portItem, mode int) {
	w := portWords(s)
	for i := range w {
		w[i] = rng.Uint64()
		if mode&1 != 0 { // few different values in every field, large and small
			w[i] = -(w[i] >> 20 & 1) ^ w[i]>>62
		}
	}
	pivot := *(*[portFields]uint64)(w)
	for f := range pivot {
		switch mode {
		case 2: // the middle of the range
			pivot[f] = 1<<63 - pivot[f]>>63
		case 3, 4: // almost all items on one side
			pivot[f] = -uint64(mode & 1)
		}
	}
	copy(w, pivot[:])
	for i := portFields; i < len(w); i += portFields {
		r := rng.Uint64() >> 30
		if r&3 == 0 || mode == 5 { // differs from the pivot in one field and random later ones
			f := int(r >> 2 % portFields)
			copy(w[i:], pivot[:f])
			w[i+f] = pivot[f] + r>>10%3 - 1
			if r>>20&3 == 0 {
				copy(w[i:i+portFields], pivot[:])
			}
		}
	}
}

func portCheck(t *testing.T, rec *golden.Recorder, im golden.Impl[portFn], group string, data, scratch []portItem, limit, lo, hi int) (count int) {
	t.Helper()
	wantData := append([]portItem(nil), data...)
	wantScratch := append([]portItem(nil), scratch...)
	if len(data) > 0 && len(scratch) > 0 {
		// scratch may be a part of data
		at := (int(uintptr(unsafe.Pointer(&scratch[0]))) - int(uintptr(unsafe.Pointer(&data[0])))) / (8 * portFields)
		if at >= 0 && at < len(data) {
			wantScratch = wantData[at : at+len(scratch)]
		}
	}
	want, count := refDistribute(wantData, wantScratch, limit, lo, hi)
	c := rec.Case(im.Name, group, data, scratch, limit, lo, hi)
	got := im.Fn(data, scratch, limit, lo, hi)
	if got != want {
		t.Fatalf("%s %s limit=%d lo=%d hi=%d: got %d want %d", im.Name, group, limit, lo, hi, got, want)
	}
	if d := golden.Diff(data, wantData); d != "" {
		t.Fatalf("%s %s limit=%d lo=%d hi=%d: data %s", im.Name, group, limit, lo, hi, d)
	}
	if d := golden.Diff(scratch, wantScratch); d != "" {
		t.Fatalf("%s %s limit=%d lo=%d hi=%d: scratch %s", im.Name, group, limit, lo, hi, d)
	}
	c.Out(got, data, scratch)
	return count
}

// TestPort compares the result and all of data and scratch, stale items included.
func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		stopped := 0
		for n := 0; n <= 40; n++ { // items scanned
			for mode := 0; mode < 6; mode++ {
				for _, limit := range []int{1, 2 + rng.IntN(6), 1 + rng.IntN(n+1), n + 1} {
					before, after := rng.IntN(3), rng.IntN(3)
					data := golden.Place[portItem](mode, 1+before+n+after)
					portKeys(rng, data, mode)
					scratch := golden.Place[portItem](limit, limit)
					golden.Fill(rng, portWords(scratch))
					lo := 1 + before
					if portCheck(t, rec, im, fmt.Sprint("n", n), data, scratch, limit, lo-1, lo+n-1) == limit {
						stopped++
					}
				}
			}
		}
		for _, n := range []int{64, 100, 257} {
			for mode := 0; mode < 6; mode++ {
				data := golden.Place[portItem](mode, 1+n)
				portKeys(rng, data, mode)
				scratch := golden.Place[portItem](mode/2, 1+rng.IntN(n))
				golden.Fill(rng, portWords(scratch))
				portCheck(t, rec, im, fmt.Sprint("n", n), data, scratch, len(scratch), 1-1, n)
			}
		}
		if stopped < 100 && !golden.Varied() {
			t.Errorf("only %d calls stopped at the limit", stopped)
		}
	})
}

// TestPortHole uses a part of data next to the scanned range as scratch, as the
// callers of the original do.
func TestPortHole(t *testing.T) {
	rec := golden.Open(t, "hole")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(2)
		for n := 1; n <= 30; n++ {
			for mode := 0; mode < 6; mode++ {
				limit := 1 + rng.IntN(12)
				data := golden.Place[portItem](mode, 1+limit+n)
				portKeys(rng, data, mode)
				portCheck(t, rec, im, fmt.Sprint("n", n), data, data[1:1+limit], limit, limit, limit+n)
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, mode := range []string{"random", "prefix"} {
		for _, n := range []int{16, 128, 1024} {
			data, scratch := golden.Off[portItem](0, n+1), golden.Off[portItem](0, n)
			w := portWords(data)
			golden.Fill(golden.NewRand(1), w)
			copy(w, []uint64{1 << 63, 1 << 63, 1 << 63, 1 << 63}[:portFields])
			if mode == "prefix" {
				for i := 0; i < len(w); i += portFields {
					w[i] = 1 << 63
				}
			}
			fresh := append([]portItem(nil), data...)
			label := fmt.Sprintf("%s/n=%d", mode, n)
			run := func(fn portFn, N int) {
				for i := 0; i < N; i++ {
					if i&63 == 0 { // the scan leaves its own output behind
						copy(data, fresh)
					}
					fn(data, scratch, n, 1-1, n)
				}
			}
			golden.Bench(b, impls, label, n*8*portFields, run)
			golden.Ref(b, "go", label, n*8*portFields, func(N int) { run(refFast, N) })
		}
	}
}
