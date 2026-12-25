//go:build ignore

// Generates the products of polynomials in the NTT domain of ML-KEM:
//
//	go run csrc/basemul.go csrc/sched.go [-steps n] function
//
// 128 products (a0 + a1 X)(b0 + b1 X) mod X^2 - g (FIPS 203, Algorithms 11 and 12),
//
//	r0 = a0 b0 + a1 (b1 g),  r1 = a0 b1 + a1 b0.
//
// b1 g is reduced with a rounded Barrett product (Becker, Hwang, Kannwischer, Yang,
// Yang: "Neon NTT", 2021) with the precomputed g' = round(g 2^15 / q):
//
//	c = b1 g - sqrdmulh(b1, g') q,   |c| <= q/2 + |b1| q/2^16
//
// The sums of two products are exact in 32 bits, -0.6 q^2 < r0, r1 < 2 q^2, and are
// reduced once, by one of
//
//	Montgomery, r / 2^16 mod q:  hi(r) - (sqdmulh(m, q) >> 1), m = lo(r) / q mod 2^16
//	Barrett, r mod q:            lo(r) - sqrdmulh(r, c) q,     c = 2^31 / q rounded up
//
// where TRN1 and TRN2 take the low and the high halves of r0 and r1 and interleave
// them at the same time. UMIN(x, x +- q) adds or subtracts q where necessary. The
// Barrett quotient is rounded to the nearest integer: with SQDMULH, the remainder of a
// negative r could be q + 1, and the sum with acc = q - 1 twice the modulus.
package main

import (
	"flag"
	"fmt"
	"log"
	"math/bits"
)

const (
	q      = 3329
	blocks = 4 // blocks of 16 coefficients per iteration
	passes = 4
)

func pow(b, e int) int {
	r := 1
	for ; e > 0; e-- {
		r = r * b % q
	}
	return r
}

// gammas returns 17^(2 BitRev7(i) + 1) in (-q/2, q/2) and the companions, eight at a time.
func gammas() (t []int) {
	for i := 0; i < 128; i += 8 {
		var g, c []int
		for k := i; k < i+8; k++ {
			x := pow(17, 2*int(bits.Reverse8(uint8(k))>>1)+1)
			if x > q/2 {
				x -= q
			}
			g = append(g, x)
			c = append(c, (x<<16+q+2*q<<16)/(2*q)-1<<16) // floor(x 2^15 / q + 1/2)
		}
		t = append(append(t, g...), c...)
	}
	return t
}

// V0.H: q, 1/q mod 2^16, V0.S[1]: 2^31/q; V1.H8: q
func body(acc, plain bool) *program {
	p := newProgram(passes, 2, 31)
	for b := range blocks {
		p.block = b
		v := func(s string) string { return fmt.Sprintf("{%s_%d}", s, b) }
		vec := func(name, kind, d, n, m string) {
			p.op(1, false, 0, 0, "%s v%s, v%s, v%s", name, v(d)+kind, v(n)+kind, v(m)+kind)
		}
		load := func(x, y string, base int) {
			p.op(2, false, 32*b, 32*blocks, "ldp q%s, q%s, [x%d, #]", v(x), v(y), base)
		}
		load("u", "v", 1)
		load("s", "t", 2)
		load("g", "gc", 3)
		vec("uzp1", ".8h", "a0", "u", "v")
		vec("uzp2", ".8h", "a1", "u", "v")
		vec("uzp1", ".8h", "b0", "s", "t")
		vec("uzp2", ".8h", "b1", "s", "t")
		vec("mul", ".8h", "c", "b1", "g")
		vec("sqrdmulh", ".8h", "h", "b1", "gc")
		p.op(1, true, 0, 0, "mls v%s.8h, v%s.8h, v0.h[0]", v("c"), v("h"))
		for _, f := range [][5]string{{"r0", "a0", "b0", "a1", "c"}, {"r1", "a0", "b1", "a1", "b0"}} {
			p.op(1, false, 0, 0, "smull v%s.4s, v%s.4h, v%s.4h", v(f[0]+"l"), v(f[1]), v(f[2]))
			p.op(1, false, 0, 0, "smull2 v%s.4s, v%s.8h, v%s.8h", v(f[0]+"h"), v(f[1]), v(f[2]))
			p.op(1, true, 0, 0, "smlal v%s.4s, v%s.4h, v%s.4h", v(f[0]+"l"), v(f[3]), v(f[4]))
			p.op(1, true, 0, 0, "smlal2 v%s.4s, v%s.8h, v%s.8h", v(f[0]+"h"), v(f[3]), v(f[4]))
		}
		if acc {
			load("accl", "acch", 0)
		}
		for _, half := range []string{"l", "h"} {
			x, y := "x"+half, "y"+half
			if plain {
				p.op(1, false, 0, 0, "sqrdmulh v%s.4s, v%s.4s, v0.s[1]", v("k0"+half), v("r0"+half))
				p.op(1, false, 0, 0, "sqrdmulh v%s.4s, v%s.4s, v0.s[1]", v("k1"+half), v("r1"+half))
				vec("trn1", ".8h", "k"+half, "k0"+half, "k1"+half)
				vec("trn1", ".8h", x, "r0"+half, "r1"+half)
				p.op(1, true, 0, 0, "mls v%s.8h, v%s.8h, v0.h[0]", v(x), v("k"+half))
				if acc {
					vec("add", ".8h", "z"+half, x, "acc"+half) // -0.51 q < z < 1.51 q
					x = "z" + half
				}
			} else {
				vec("trn1", ".8h", "lo"+half, "r0"+half, "r1"+half)
				vec("trn2", ".8h", "hi"+half, "r0"+half, "r1"+half)
				p.op(1, false, 0, 0, "mul v%s.8h, v%s.8h, v0.h[1]", v("m"+half), v("lo"+half))
				p.op(1, false, 0, 0, "sqdmulh v%s.8h, v%s.8h, v0.h[0]", v("t"+half), v("m"+half))
				p.op(1, false, 0, 0, "sshr v%s.8h, v%s.8h, #1", v("w"+half), v("t"+half))
				hi := "hi" + half
				if acc {
					vec("add", ".8h", "z"+half, hi, "acc"+half)
					hi = "z" + half
				}
				vec("sub", ".8h", x, hi, "w"+half) // -0.6 q < x < 0.7 q or 1.7 q
			}
			p.op(1, false, 0, 0, "add v%s.8h, v%s.8h, v1.8h", v(y), v(x))
			vec("umin", ".8h", "o"+half, x, y)
			if acc {
				p.op(1, false, 0, 0, "sub v%s.8h, v%s.8h, v1.8h", v("e"+half), v("o"+half))
				vec("umin", ".8h", "f"+half, "o"+half, "e"+half)
			}
		}
		out := "o"
		if acc {
			out = "f"
		}
		p.op(0, false, 32*b, 32*blocks, "stp q%s, q%s, [x0, #]", v(out+"l"), v(out+"h"))
	}
	return p
}

func main() {
	log.SetFlags(0)
	steps := flag.Int("steps", 300000, "annealing steps per start")
	seeds := flag.Int("seeds", 6, "starts")
	flag.Parse()
	name := flag.Arg(0)
	params, acc, plain := "acc, lhs, rhs *nttElement", true, false
	first := "acc"
	switch name {
	case "internalNTTMulNEON":
		acc = false
	case "internalNTTMulAccNEON":
	case "internalNTTMulAccKeyGenNEON":
		plain = true
	default:
		log.Fatal("unknown function")
	}
	r := optimise(name, body(acc, plain), 9*blocks, *steps, *seeds)
	w := func(format string, a ...any) { fmt.Printf(format, a...) }
	inverse := 1
	for inverse*q&0xffff != 1 {
		inverse += 2
	}
	w("// Code generated by csrc/basemul.go. DO NOT EDIT.\n\n#include \"textflag.h\"\n\n")
	w("// for each block of 16 coefficients: g = 17^(2 BitRev7(i) + 1) mod+- q, then round(g * 2^15 / q)\n%s\n", table("mulGamma", gammas()))
	w("// func %s(%s)\nTEXT ·%s(SB), NOSPLIT, $0-24\n", name, params, name)
	w("\tMOVD %s+0(FP), R0\n\tMOVD lhs+8(FP), R1\n\tMOVD rhs+16(FP), R2\n\tMOVD $mulGamma<>(SB), R3\n", first)
	low, high := inverse<<16|q, 1<<31/q+1
	if plain {
		w("\tMOVD $0x%x, R4 // q and, from bit 32, 2^31/q rounded up\n", high<<32|q)
	} else {
		w("\tMOVD $0x%x, R4 // q and, from bit 16, 1/q mod 2^16\n", low)
	}
	w("\tVMOV R4, V0.D[0]\n\tVDUP V0.H[0], V1.H8\n")
	w("\n\t// start of the first %d coefficients\n%s", 16*blocks, r.code(0))
	regs := []int{0, 1, 2, 3}
	step := ""
	for _, x := range regs {
		step += fmt.Sprintf("\tADD $%d, R%d\n", 32*blocks, x)
	}
	w("%s\tMOVD $%d, R4\n\tPCALIGN $32\nloop:\n%s%s\tSUBS $1, R4\n\tBNE loop\n", step, passes-1, r.code(-1), step)
	w("\n\t// end of the last %d coefficients\n%s\tRET\n", 16*blocks, r.code(1))
}
