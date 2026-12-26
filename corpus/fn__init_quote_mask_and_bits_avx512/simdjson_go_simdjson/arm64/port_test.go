//go:build arm64 || plan9_record

package simdjson

import (
	"encoding/binary"
	"fmt"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(buf []byte, oddEnds uint64, prevInside, quoteBits, errorMask *uint64) uint64

// refQuotes walks through the block with a flag.
func refQuotes(buf []byte, oddEnds, prevInside, prevError uint64) (quoteMask, quoteBits, nextInside, errorMask uint64) {
	inside := prevInside != 0
	errorMask = prevError
	for i, b := range buf[:64] {
		if b == '"' && oddEnds>>i&1 == 0 {
			quoteBits |= 1 << i
			inside = !inside
		}
		if inside {
			quoteMask |= 1 << i
			if b < 0x20 {
				errorMask |= 1 << i
			}
		}
	}
	if inside {
		nextInside = ^uint64(0)
	}
	return quoteMask, quoteBits, nextInside, errorMask
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		k := 0
		check := func(group string, x []byte, odd, inside, err uint64) {
			k++
			pi, qb, em := golden.New[uint64](k), golden.New[uint64](k+1), golden.New[uint64](k)
			*pi, *em = inside, err
			mask, bits, next, errs := refQuotes(x, odd, inside, err)
			c := rec.Case(im.Name, group, x, odd, pi, em)
			got := im.Fn(x, odd, pi, qb, em)
			if got != mask || *qb != bits || *pi != next || *em != errs {
				t.Fatalf("%s %s %q odd=%#x inside=%#x: got %#x, %#x, %#x, %#x want %#x, %#x, %#x, %#x",
					im.Name, group, x, odd, inside, got, *qb, *pi, *em, mask, bits, next, errs)
			}
			c.Out(got, pi, qb, em)
		}
		for v := 0; v < 512; v++ { // every byte value at every position, inside and outside
			x := golden.Place[byte](v, 64)
			for j := range x {
				x[j] = byte(v + j)
			}
			check("values", x, 0, -uint64(v>>8), 0)
		}
		for i := 0; i < 64; i++ { // one quote at every position, open and closed before
			for in := uint64(0); in < 2; in++ {
				x := golden.Place[byte](i, 64)
				for j := range x {
					x[j] = 0x20 - byte((i+j)&1)
				}
				x[i] = '"'
				check("one", x, 0, -in, 0)
				check("one escaped", x, 1<<i, -in, 0)
			}
		}
		for i := 0; i < 500; i++ {
			x := golden.Place[byte](i, 64+i%3) // only the first 64 bytes count
			golden.Fill(rng, x)
			for j := range x {
				switch rng.IntN(4 + i%16) {
				case 0:
					x[j] = '"'
				case 1:
					x[j] = byte(rng.IntN(0x24)) // around the limit and around the quote
				}
			}
			odd, err := uint64(0), uint64(0)
			if i%3 > 0 {
				odd = rng.Uint64() & rng.Uint64()
			}
			if i%5 > 2 {
				err = rng.Uint64() & rng.Uint64()
			}
			check(fmt.Sprint("random", i/20), x, odd, -uint64(i>>1&1), err)
		}
	})
}

// swarQuotes handles eight bytes at a time.
func swarQuotes(buf []byte, oddEnds uint64, prevInside, quoteBits, errorMask *uint64) uint64 {
	buf = buf[:64]
	var q, low uint64
	for i := 56; i >= 0; i -= 8 {
		const m = 0x7f7f7f7f7f7f7f7f
		x := binary.LittleEndian.Uint64(buf[i:])
		l := ^((x&0x6060606060606060 + m) | x) & ^uint64(m) >> 7
		x ^= 0x2222222222222222
		x = ^(x&m + m | x | m) >> 7
		q = q<<8 | x*0x0102040810204080>>56
		low = low<<8 | l*0x0102040810204080>>56
	}
	q &^= oddEnds
	*quoteBits = q
	for s := 1; s < 64; s *= 2 {
		q ^= q << s
	}
	q ^= *prevInside
	*prevInside = uint64(int64(q) >> 63)
	*errorMask |= low & q
	return q
}

func TestSwar(t *testing.T) {
	rng := golden.NewRand(2)
	x := make([]byte, 64)
	for i := 0; i < 300; i++ {
		golden.Fill(rng, x)
		for j := range x {
			if rng.IntN(2) == 0 {
				x[j] = byte(rng.IntN(0x24))
			}
		}
		odd, in, e := rng.Uint64(), -uint64(i&1), rng.Uint64()&rng.Uint64()
		mask, bits, next, errs := refQuotes(x, odd, in, e)
		var qb uint64
		if got := swarQuotes(x, odd, &in, &qb, &e); got != mask || qb != bits || in != next || e != errs {
			t.Fatal(i, x)
		}
	}
}

var portSink uint64

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(3)
	x := make([]byte, 64*64)
	for j := range x {
		x[j] = ' ' + byte(rng.IntN(95))
	}
	var in, qb, e uint64
	golden.Bench(b, impls, "block", 64, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			portSink += fn(x[i%64*64:], 1<<13, &in, &qb, &e)
		}
	})
	golden.Ref(b, "go", "block", 64, func(N int) {
		for i := 0; i < N; i++ {
			portSink += swarQuotes(x[i%64*64:], 1<<13, &in, &qb, &e)
		}
	})
}
