//go:build ignore

// Generates the discrete Fourier transform of 4096 complex128:
//
//	go run csrc/fft.go csrc/sched.go [-inverse] [-steps n] function
//
// Radix 8, decimation in time. With the input index n0 + 8 n1 + 64 n2 + 512 n3 and
// the output index k0 + 8 k1 + 64 k2 + 512 k3, pass 1 sums over n3 and moves the
// data from src to its place in dst; passes 2, 3 and 4 sum over n2, n1 and n0 in
// place, with distances of 8, 64 and 512 values. One vector holds one value.
//
// A product with a factor w takes FMUL and FCMLA (a rotation by 90 or 270 degrees),
// a product with i is part of FCADD. Every loop iteration computes two neighbouring
// butterflies, so that all loads and stores are pairs, and overlaps with the next
// iteration (software pipelining).
package main

import (
	"flag"
	"fmt"
	"log"
	"math/big"
	"strings"
)

const n = 4096

// factor returns exp(-2 pi i m/4096), both parts correctly rounded.
func factor(m int) (re, im float64) {
	const prec = 200
	num := func(x float64) *big.Float { return new(big.Float).SetPrec(prec).SetFloat64(x) }
	arctan := func(d float64) *big.Float { // arctan(1/d)
		s, t := num(0), num(0).Quo(num(1), num(d))
		for k := 1.0; k < 200; k += 2 {
			s.Add(s, num(0).Quo(t, num(k)))
			t.Quo(t, num(-d*d))
		}
		return s
	}
	pi := num(0).Sub(num(0).Mul(num(16), arctan(5)), num(0).Mul(num(4), arctan(239)))
	series := func(x *big.Float, k float64) float64 { // cos x for k = 0, sin x for k = 1
		s, t := num(0), num(1)
		if k == 1 {
			t.Set(x)
		}
		for ; k < 60; k += 2 {
			s.Add(s, t)
			t.Quo(t.Mul(t, num(0).Mul(x, x)), num(-(k+1)*(k+2)))
		}
		f, _ := s.Float64()
		return f
	}
	turns, r := m/(n/4)%4, m%(n/4)
	x := num(0).Quo(num(0).Mul(pi, num(float64(r))), num(n/2))
	y := num(0).Quo(num(0).Mul(pi, num(float64(n/4-r))), num(n/2))
	if r <= n/8 {
		re, im = series(x, 0), series(x, 1)
	} else { // the smaller argument
		re, im = series(y, 1), series(y, 0)
	}
	if r == n/8 {
		im = re
	}
	for range turns {
		re, im = -im, re
	}
	return re + 0, 0 - im
}

// factors returns exp(-2 pi i j k/size) in the order in which a pass reads them:
// for each pair of butterflies k, k+1 and each j = 1 to 7 both factors, and pad zeros.
func factors(size, pad int) (t []float64) {
	for k := 0; k < size/8; k += 2 {
		for j := 1; j < 8; j++ {
			for i := range 2 {
				re, im := factor(n / size * j * (k + i))
				t = append(t, re, im)
			}
		}
		t = append(t, make([]float64, pad)...)
	}
	return t
}

type kernel struct {
	*program
	inverse bool
	n       int
}

func (k *kernel) name(s string) string {
	k.n++
	return fmt.Sprintf("{%s_%d}", s, k.n)
}

func (k *kernel) bin(op, a, b string) string {
	d := k.name("t")
	k.op(1, false, "%s v%s.2d, v%s.2d, v%s.2d", op, d, a, b)
	return d
}

func (k *kernel) scale(a, lane string) string {
	d := k.name("s")
	k.op(1, false, "fmul v%s.2d, v%s.2d, v%s", d, a, lane)
	return d
}

// turn returns a + i b, or a - i b if minus is set; the other way round for the inverse.
func (k *kernel) turn(a, b string, minus bool) string {
	d := k.name("i")
	k.op(1, false, "fcadd v%s.2d, v%s.2d, v%s.2d, #%d", d, a, b, map[bool]int{false: 90, true: 270}[minus != k.inverse])
	return d
}

// product returns x w; the table holds the factors of the forward transform.
func (k *kernel) product(x, w string) string {
	d := k.scale(x, w+".d[0]")
	k.op(1, true, "fcmla v%s.2d, v%s.2d, v%s.2d, #%d", d, w, x, map[bool]int{false: 90, true: 270}[k.inverse])
	return d
}

// pair appends a load or store of two values.
func (k *kernel) pair(op, a, b, address string) {
	k.op(map[string]int{"ldp": 2, "stp": 0}[op], false, "%s q%s, q%s, %s", op, a, b, address)
}

// Lanes of V31.
const (
	half  = "31.d[0]" // sqrt(1/2)
	small = "31.d[1]" // 1/4096
)

// butterfly transforms eight values.
func (k *kernel) butterfly(x [8]string) (y [8]string) {
	add, sub := func(a, b string) string { return k.bin("fadd", a, b) }, func(a, b string) string { return k.bin("fsub", a, b) }
	a0, a1, a2, a3 := add(x[0], x[4]), sub(x[0], x[4]), add(x[2], x[6]), sub(x[2], x[6])
	a4, a5, a6, a7 := add(x[1], x[5]), sub(x[1], x[5]), add(x[3], x[7]), sub(x[3], x[7])
	b0, b2, b1, b3 := add(a0, a2), sub(a0, a2), k.turn(a1, a3, true), k.turn(a1, a3, false)
	b4, b6, b5, b7 := add(a4, a6), sub(a4, a6), k.turn(a5, a7, true), k.turn(a5, a7, false)
	y[0], y[4], y[2], y[6] = add(b0, b4), sub(b0, b4), k.turn(b2, b6, true), k.turn(b2, b6, false)
	// Scale before turning: the sum of the two parts of b5 can overflow although
	// the product with sqrt(1/2) is finite.
	c5, c7 := k.scale(b5, half), k.scale(b7, half)
	c5, c7 = k.turn(c5, c5, true), k.turn(c7, c7, false)
	y[1], y[5], y[3], y[7] = add(b1, c5), sub(b1, c5), sub(b3, c7), add(b3, c7)
	return y
}

// first is an iteration of pass 1. X2 to X9 point to the inputs, X10 and X11 to the
// outputs of the two butterflies.
func first(passes int, inverse bool) *kernel {
	k := &kernel{program: newProgram(passes, 0, 30), inverse: inverse}
	var x [2][8]string
	for j := range 8 {
		x[0][j], x[1][j] = k.name("x"), k.name("x")
		k.pair("ldp", x[0][j], x[1][j], fmt.Sprintf("[x%d], #32", 2+j))
	}
	for b := range 2 {
		if inverse {
			for j := range 8 {
				x[b][j] = k.scale(x[b][j], small)
			}
		}
		y := k.butterfly(x[b])
		for j := 0; j < 8; j += 2 {
			k.pair("stp", y[j], y[j+1], fmt.Sprintf("[x%d, #%d]", 10+b, 16*j))
		}
	}
	return k
}

// later is an iteration of the other passes; from and to give the addresses, X15 points to the factors.
func later(passes int, inverse bool, from, to func(j int) string) *kernel {
	k := &kernel{program: newProgram(passes, 0, 30), inverse: inverse}
	var x, y [2][8]string
	for j := range 8 {
		x[0][j], x[1][j] = k.name("x"), k.name("x")
		k.pair("ldp", x[0][j], x[1][j], from(j))
		if j > 0 {
			w := [2]string{k.name("w"), k.name("w")}
			k.pair("ldp", w[0], w[1], fmt.Sprintf("[x15, #%d]", 32*(j-1)))
			for b := range 2 {
				x[b][j] = k.product(x[b][j], w[b])
			}
		}
	}
	for b := range 2 {
		y[b] = k.butterfly(x[b])
	}
	for j := range 8 {
		k.pair("stp", y[0][j], y[1][j], to(j))
	}
	return k
}

func main() {
	log.SetFlags(0)
	steps := flag.Int("steps", 100000, "annealing steps per start")
	seeds := flag.Int("seeds", 6, "starts")
	inverse := flag.Bool("inverse", false, "")
	flag.Parse()
	name := flag.Arg(0)
	w := func(format string, a ...any) { fmt.Printf(format, a...) }
	w("// Code generated by csrc/fft.go. DO NOT EDIT.\n\n#include \"textflag.h\"\n\n")
	w("// Factors exp(-2 pi i j k/n): for two neighbouring k and each j = 1 to 7 both factors.\n")
	w("// n = 64, padded to 256 bytes for each pair of k\n%s\n", table("fftPass2", factors(64, 4)))
	w("// n = 512\n%s\n// n = 4096\n%s\n", table("fftPass3", factors(512, 0)), table("fftPass4", factors(4096, 0)))
	w("// func %s(dst, src []complex128)\nTEXT ·%s(SB), NOSPLIT, $0-48\n", name, name)
	w("\tMOVD dst_base+0(FP), R0\n\tMOVD src_base+24(FP), R1\n")
	w("\tMOVD $0x3fe6a09e667f3bcd, R2 // sqrt(1/2)\n\tVMOV R2, V31.D[0]\n")
	if *inverse {
		w("\tMOVD $0x3f30000000000000, R2 // 1/4096\n\tVMOV R2, V31.D[1]\n")
	}
	loop := func(what string, k *kernel, ii int, prepare, advance, end string) {
		r := optimise(what, k.program, ii, *steps, *seeds)
		w("\n\t// %s\n%s%s\n%s:\n%s%s\tBNE %s\n%s%s", what, prepare, r.code(0), what, advance, r.code(-1), what, end, r.code(1))
	}
	lines := func(format string, from, to int, args func(i int) []any) string {
		var b strings.Builder
		for i := from; i < to; i++ {
			fmt.Fprintf(&b, "\t"+format+"\n", args(i)...)
		}
		return b.String()
	}

	// The byte offset in src (R12) counts pairs of n0 in bits 5 and 6, n1 in bits 7 to 9
	// and n2 in bits 10 to 12; the outputs go to 16 (8 n2 + 64 n1 + 512 n0).
	store := "\tAND $0x1c00, R12, R13\n\tAND $0x380, R12, R14\n\tAND $0x60, R12, R15\n" +
		"\tADD R13>>3, R0, R10\n\tADD R14<<3, R10, R10\n\tADD R15<<9, R10, R10\n\tADD $8192, R10, R11\n"
	loop("pass1", first(32, *inverse), 16,
		"\tMOVD R1, R2\n"+lines("ADD $8192, R%d, R%d", 3, 10, func(i int) []any { return []any{i - 1, i} })+"\tMOVD $0, R12\n",
		store+"\tADD $32, R12, R12\n\tCMP $8160, R12\n",
		store)

	// R2 loads, R3 stores. The offset in dst (R12) counts pairs of k0 in bits 5 and 6 and skips bits 7 to 9.
	loop("pass2", later(32, *inverse,
		func(j int) string { return fmt.Sprintf("[x2, #%d]", 128*j) },
		func(j int) string { return fmt.Sprintf("[x3, #%d]", 128*j) }), 22,
		"\tMOVD $fftPass2<>(SB), R14\n\tMOVD R14, R15\n\tMOVD R0, R2\n\tMOVD $0, R12\n\tMOVD $0, R13\n\tMOVD $255, R16\n",
		"\tMOVD R2, R3\n\tORR $0x380, R12, R12\n\tADD $256, R13, R13\n\tADD $32, R12, R12\n\tAND $0x300, R13, R13\n"+
			"\tAND $~0x380, R12, R12\n\tADD R13, R14, R15\n\tADD R12, R0, R2\n\tSUBS $1, R16, R16\n",
		"\tMOVD R2, R3\n")

	// Four pointers in the middle between inputs j and j+1.
	at := func(shift int) func(j int) string {
		return func(j int) string { return fmt.Sprintf("[x%d, #%d]", 2+j/2, 1024*(j%2)-512+shift) }
	}
	w("\n\tMOVD $8, R17\n\tADD $512, R0, R2\nblock:")
	loop("pass3", later(32, *inverse, at(0), at(-32)), 22,
		lines("ADD $2048, R%d, R%d", 3, 6, func(i int) []any { return []any{i - 1, i} })+"\tMOVD $fftPass3<>(SB), R15\n\tMOVD $31, R16\n",
		lines("ADD $32, R%d, R%d", 2, 6, func(i int) []any { return []any{i, i} })+"\tADD $224, R15, R15\n\tSUBS $1, R16, R16\n",
		lines("ADD $32, R%d, R%d", 2, 6, func(i int) []any { return []any{i, i} }))
	w("\tADD $%d, R2, R2\n\tSUBS $1, R17, R17\n\tBNE block\n", 8192-1024)

	loop("pass4", later(32, *inverse,
		func(j int) string { return fmt.Sprintf("[x%d]", 2+j) },
		func(j int) string { return fmt.Sprintf("[x%d, #-32]", 2+j) }), 22,
		"\tMOVD R0, R2\n"+lines("ADD $8192, R%d, R%d", 3, 10, func(i int) []any { return []any{i - 1, i} })+"\tMOVD $fftPass4<>(SB), R15\n\tMOVD $255, R16\n",
		lines("ADD $32, R%d, R%d", 2, 10, func(i int) []any { return []any{i, i} })+"\tADD $224, R15, R15\n\tSUBS $1, R16, R16\n",
		lines("ADD $32, R%d, R%d", 2, 10, func(i int) []any { return []any{i, i} }))
	w("\tRET\n")
}
