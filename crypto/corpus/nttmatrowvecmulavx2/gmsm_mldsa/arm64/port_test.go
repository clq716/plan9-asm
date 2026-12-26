//go:build arm64 || plan9_record

package mldsa

import (
	"fmt"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(dst, vec, matRow *nttElement, len int)

const refQ = 8380417

// refEdges: ends and middle of the range, powers of two (rounding ties) and their neighbours.
var refEdges = func() (e []fieldElement) {
	e = []fieldElement{0, 1, 2, refQ/2 - 1, refQ / 2, refQ/2 + 1, refQ/2 + 2, refQ - 2, refQ - 1}
	for s := 12; s < 23; s++ {
		e = append(e, 1<<s-1, 1<<s, 1<<s+1, 3<<s%refQ, refQ-1<<s)
	}
	return e
}()

// refR is 2^-32 mod q.
const refR = 8265825

func refMul(a, b fieldElement) fieldElement {
	return fieldElement(uint64(a) * uint64(b) % refQ * refR % refQ)
}

func refInv(a uint64) uint64 {
	r := uint64(1)
	for e := refQ - 2; e > 0; e >>= 1 {
		if e&1 != 0 {
			r = r * a % refQ
		}
		a = a * a % refQ
	}
	return r
}

// portPair returns factors whose reduced product is out.
func portPair(a, out fieldElement) (x, y fieldElement) {
	return a, fieldElement((uint64(out) << 32) % refQ * refInv(uint64(a)) % refQ)
}

func TestPortConstant(t *testing.T) {
	if refR*(1<<32%refQ)%refQ != 1 {
		t.Fatal("refR is wrong")
	}
	if x, y := portPair(12345, 678); refMul(x, y) != 678 {
		t.Fatal("portPair is wrong")
	}
}

func portOnce(a uint32) fieldElement {
	x := a - refQ
	return fieldElement(x + (x>>31)*refQ)
}

// portMontMul is the usual portable version (fieldMul in gmsm).
func portMontMul(a, b fieldElement) uint32 {
	p := uint64(a) * uint64(b)
	return uint32(portOnce(uint32((p + uint64(uint32(p)*4236238847)*refQ) >> 32)))
}

// portAVX2Reduces reports whether the AVX2 version returns a reduced result for coefficient i.
// It adds products below q + q*q/2^32 to the sum and subtracts q only once.
func portAVX2Reduces(vec, row []nttElement, i int) bool {
	acc := portMontMul(vec[0][i], row[0][i])
	for j := 1; j < len(vec); j++ {
		p := uint64(vec[j][i]) * uint64(row[j][i])
		acc += uint32((p + uint64(uint32(p)*4236238847)*refQ) >> 32)
		if acc >= 2*refQ {
			return false
		}
		acc = uint32(portOnce(acc))
	}
	return true
}

// refFast is the fastest portable version we know: it sums the products in 64 bits and
// reduces once if there is more than one. 512 products stay below q*2^32. (gmsm reduces every product on its own.)
func refFast(dst *nttElement, vec, row []nttElement) {
	row = row[:len(vec)]
	if len(vec) == 1 {
		for i, x := range vec[0] {
			dst[i] = fieldElement(portMontMul(x, row[0][i]))
		}
		return
	}
	var sum [256]uint64
	for j := range vec {
		if j > 0 && j%512 == 0 {
			for i := range sum {
				sum[i] %= refQ << 32
			}
		}
		x, y := &vec[j], &row[j]
		for i := range sum {
			sum[i] += uint64(x[i]) * uint64(y[i])
		}
	}
	for i, s := range sum {
		if len(vec) > 512 {
			s %= refQ << 32
		}
		dst[i] = portOnce(uint32((s + uint64(uint32(s)*4236238847)*refQ) >> 32))
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, l := range []int{0, -1, -1 << 31} {
			x, y, dst := golden.New[nttElement](0), golden.New[nttElement](0), golden.New[nttElement](0)
			for i := range dst {
				x[i], y[i], dst[i] = refQ-1, refQ-2, fieldElement(rng.Uint32()%refQ)
			}
			want := *dst
			c := rec.Case(im.Name, "no terms", l, dst[:])
			im.Fn(dst, x, y, l)
			if *dst != want {
				t.Fatalf("%s len=%d changes dst", im.Name, l)
			}
			c.Out(dst[:])
		}
		portCases(t, im, rec, func(x, y []nttElement) {
			for i := range x[0] {
				if !portAVX2Reduces(x, y, i) { // tested in TestPortUnreduced
					for j := range y[1:] {
						y[1+j][i] = 0
					}
				}
			}
		})
	})
}

// portCases compares im with the reference, and records the results unless rec is nil.
func portCases(t *testing.T, im golden.Impl[portFn], rec *golden.Recorder, adjust func(x, y []nttElement)) {
	rng := golden.NewRand(2)
	random := func() fieldElement { return fieldElement(rng.Uint32() % refQ) }
	edge := func() fieldElement { return refEdges[rng.Uint32()%uint32(len(refEdges))] }
	place := 0
	run := func(l, alias int, group string, gen func(j, i int) (x, y fieldElement)) {
		t.Helper()
		x, y := golden.Place[nttElement](place, l), golden.Place[nttElement](place/2, l)
		dst := golden.New[nttElement](place / 4)
		place++
		for j := range x {
			for i := range x[j] {
				x[j][i], y[j][i] = gen(j, i)
			}
		}
		adjust(x, y)
		var sum [256]uint64
		for j := range x {
			for i := range sum {
				sum[i] = (sum[i] + uint64(x[j][i])*uint64(y[j][i])) % refQ
			}
		}
		var want, fast nttElement
		for i := range want {
			want[i] = fieldElement(sum[i] * refR % refQ)
		}
		if refFast(&fast, x, y); fast != want {
			t.Fatal("the benchmark reference is wrong")
		}
		switch alias {
		case 1:
			dst = &x[l-1]
		case 2:
			dst = &y[0]
		}
		px, py := &x[0], &y[0] // no bounds check after Case: it would leave l in a register
		var c *golden.Case
		if rec != nil {
			var in []any
			for j := range x {
				in = append(in, x[j][:], y[j][:])
			}
			c = rec.Case(im.Name, group, in...)
		}
		im.Fn(dst, px, py, l)
		if d := golden.Diff(dst[:], want[:]); d != "" {
			t.Fatalf("%s %s len=%d: %s", im.Name, group, l, d)
		}
		if rec != nil {
			c.Out(dst[:])
		}
	}
	for l := 1; l <= 9; l++ {
		for k := 0; k < 6; k++ {
			run(l, k%3, fmt.Sprint("random ", l), func(j, i int) (x, y fieldElement) { return random(), random() })
			run(l, 0, fmt.Sprint("edges ", l), func(j, i int) (x, y fieldElement) { return edge(), edge() })
		}
		run(l, 0, fmt.Sprint("largest ", l), func(j, i int) (x, y fieldElement) { return refQ - 1, refQ - 1 })
	}
	for k := 0; k < 48; k++ { // results next to the limits of the reduction
		run(1+k%2, 0, "edge results", func(j, i int) (x, y fieldElement) {
			if j > 0 {
				return refQ - 1, 0
			}
			return portPair(1+random()%(refQ-1), edge())
		})
	}
	// From 513 terms on the sum is reduced on the way; repeated for every kind of junk in the registers.
	for _, l := range []int{511, 512, 513, 513, 513, 513, 1025} {
		run(l, 0, "long", func(j, i int) (x, y fieldElement) {
			if i%4 == j%5 {
				return refQ - 1 - fieldElement(i), refQ - 1 - fieldElement(j)
			}
			return refQ - 1, refQ - 1
		})
	}
}

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(3)
	x, y, dst := make([]nttElement, 16), make([]nttElement, 16), new(nttElement)
	for j := range x {
		for i := range x[j] {
			x[j][i], y[j][i] = fieldElement(rng.Uint32()%refQ), fieldElement(rng.Uint32()%refQ)
		}
	}
	for _, l := range []int{1, 4, 5, 7, 16} { // ML-DSA-44, -65 and -87 use 4, 5 and 7
		label := fmt.Sprint("len=", l)
		golden.Bench(b, impls, label, 1024*l, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(dst, &x[0], &y[0], l)
			}
		})
		golden.Ref(b, "go", label, 1024*l, func(N int) {
			for i := 0; i < N; i++ {
				refFast(dst, x[:l], y[:l])
			}
		})
	}
}
