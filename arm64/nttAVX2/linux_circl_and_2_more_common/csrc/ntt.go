//go:build ignore

// Generates the number theoretic transforms of circl's Kyber:
//
//	go run csrc/ntt.go csrc/sched.go [-steps n] function
//
// The results are the same representatives modulo q as those of the AVX2 version,
// not only the same residues, for all 2^32 pairs of inputs of a butterfly. AVX2 computes
//
//	mont(b, z) = (b z - m q) / 2^16,   m = b z / q modulo 2^16, signed.
//
// If z is even, this is a Barrett product (Becker, Hwang, Kannwischer, Yang, Yang:
// "Neon NTT", 2021): choose w with w 2^16 = z modulo q; then w 2^16 - z = 2 k q, and
//
//	mont(b, z) = b w + sqrdmulh(b, -k) q,
//
// three multiplications (MUL, SQRDMULH, MLA) and nothing else. -k and MLA instead of k
// and MLS round ties in the direction in which m = -2^15. If z is odd,
//
//	mont(b, z) = (sqdmulh(b, z) - sqdmulh(m, q)) / 2,   MUL, 2 SQDMULH and SHSUB;
//
// the difference is always even. The generator checks both formulas for all b.
//
// The order of the coefficients is "tangled" on the NTT side: in 64 coefficients,
// row r (0-3) of 16 holds the coefficients 4c + r, c = 0-15.
//
// The three layers with distances of 32 coefficients and more are merged in eight
// registers, the other four on blocks of 32 consecutive coefficients. Everything is
// unrolled and scheduled together, so that the two parts overlap.
package main

import (
	"flag"
	"fmt"
	"log"
	"math/bits"
)

const (
	q    = 3329
	qinv = -3327 // 1/q modulo 2^16
)

// zeta returns 17^BitRev7(k) 2^16 mod q, in [0, q), Zetas[k] of circl.
func zeta(k int) int {
	r := 1 << 16 % q
	for range bits.Reverse8(uint8(k)) >> 1 {
		r = r * 17 % q
	}
	return r
}

func mont(b, z int) int { return (b*z - int(int16(b*z*qinv))*q) >> 16 }

// pair returns the two constants for products with z.
func pair(z int, barrett bool) (int, int) {
	c0, c1 := int(int16(z*qinv)), z
	if barrett {
		c0 = z * 169 % q // 169 = 1 / 2^16
		if c0 > q/2 {
			c0 -= q
		}
		c1 = -(c0<<16 - z) / (2 * q)
		if c0<<16+2*q*c1 != z {
			log.Fatal("no Barrett constant for ", z)
		}
	}
	for b := -1 << 15; b < 1<<15; b++ {
		var t int
		if barrett {
			t = int(int16(b*c0 + (2*b*c1+1<<15)>>16*q))
		} else {
			t = ((2*b*c1)>>16 - (2*int(int16(b*c0))*q)>>16) >> 1
		}
		if t != mont(b, z) {
			log.Fatal("wrong product ", b, z)
		}
	}
	return c0, c1
}

type factor struct {
	c0, c1  string
	barrett bool
}

type kernel struct {
	*program
	inverse bool
	n       int
	q       string // lane that holds q
	head    []int  // table for V0 and V1
	lanes   []int  // table for X1
}

func (k *kernel) name(s string) string {
	k.n++
	return fmt.Sprintf("{%s_%d}", s, k.n)
}

func (k *kernel) bin(op, kind, a, b string) string {
	d := k.name("t")
	k.op(1, false, 0, 0, "%s v%s%s, v%s%s, v%s%s", op, d, kind, a, kind, b, kind)
	return d
}

// lane puts the constants for z into the given table, whose elements are lanes of the
// registers reg(0), reg(1), ...
func (k *kernel) lane(t *[]int, reg func(int) string, z int) factor {
	c0, c1 := pair(z, z%2 == 0)
	n := len(*t)
	*t = append(*t, c0, c1)
	at := func(i int) string { return fmt.Sprintf("%s.h[%d]", reg(i/8), i%8) }
	return factor{at(n), at(n + 1), z%2 == 0}
}

// vector appends eight factors, z repeated, to the table and loads them.
func (k *kernel) vector(z ...int) factor {
	even := true
	for _, x := range z {
		even = even && x%2 == 0
	}
	var c [2][8]int
	for i := range 8 {
		c[0][i], c[1][i] = pair(z[i*len(z)/8], even)
	}
	x, y := k.name("f"), k.name("g")
	k.op(2, false, 2*len(k.lanes), 0, "ldp q%s, q%s, [x1, #]", x, y)
	k.lanes = append(append(k.lanes, c[0][:]...), c[1][:]...)
	return factor{x + ".8h", y + ".8h", even}
}

func (k *kernel) product(b string, f factor) string {
	t, h := k.name("t"), k.name("h")
	k.op(1, false, 0, 0, "mul v%s.8h, v%s.8h, v%s", t, b, f.c0)
	if f.barrett {
		k.op(1, false, 0, 0, "sqrdmulh v%s.8h, v%s.8h, v%s", h, b, f.c1)
		k.op(1, true, 0, 0, "mla v%s.8h, v%s.8h, v%s", t, h, k.q)
		return t
	}
	k.op(1, false, 0, 0, "sqdmulh v%s.8h, v%s.8h, v%s", h, b, f.c1)
	v := k.name("v")
	k.op(1, false, 0, 0, "sqdmulh v%s.8h, v%s.8h, v%s", v, t, k.q)
	return k.bin("shsub", ".8h", h, v)
}

func (k *kernel) butterfly(a, b *string, f factor) {
	if k.inverse {
		*a, *b = k.bin("add", ".8h", *a, *b), k.product(k.bin("sub", ".8h", *b, *a), f)
		return
	}
	t := k.product(*b, f)
	*a, *b = k.bin("add", ".8h", *a, t), k.bin("sub", ".8h", *a, t)
}

// reduce subtracts floor(20159 a / 2^26) q; c holds 20159, or 0 where nothing is to be done.
func (k *kernel) reduce(a, c string) {
	h, s := k.name("h"), k.name("s")
	k.op(1, false, 0, 0, "sqdmulh v%s.8h, v%s.8h, v%s", h, a, c)
	k.op(1, false, 0, 0, "sshr v%s.8h, v%s.8h, 11", s, h)
	k.op(1, true, 0, 0, "mls v%s.8h, v%s.8h, v%s", a, s, k.q)
}

// wide handles distances 128, 64 and 32, column by column. V0 and V1 hold the factors.
func (k *kernel) wide(firstBlock int) {
	reg := func(i int) string { return fmt.Sprint(i) }
	var scale factor
	var f [8]factor
	if k.inverse {
		scale = k.lane(&k.head, reg, 1441) // 2^32 / 128
	}
	f[1] = k.lane(&k.head, reg, zeta(1))
	if !k.inverse {
		k.head = append(k.head, q, 0)
	}
	for i := 2; i < 8; i++ {
		f[i] = k.lane(&k.head, reg, zeta(i))
	}
	for col := range 4 {
		k.block = firstBlock + col
		var a [8]string
		for i := range a {
			a[i] = k.name("a")
			k.op(1, false, 64*i+16*col, 0, "ldr q%s, [x0, #]", a[i])
			k.memory(false, 4*i+col)
		}
		for n := range 3 {
			layer := n
			if k.inverse {
				layer = 2 - n
			}
			s := 4 >> layer
			for i := range a {
				if i&s == 0 {
					z := 1<<layer + i>>(3-layer)
					if k.inverse {
						z = 3<<layer - 1 - z
					}
					k.butterfly(&a[i], &a[i+s], f[z])
				}
			}
			if k.inverse && layer == 2 && col < 2 {
				for i := 0; i < 8; i += 2 {
					k.reduce(a[i], "2.h[0]")
				}
			}
		}
		for i := range a {
			if k.inverse {
				a[i] = k.product(a[i], scale)
			}
			k.op(0, false, 64*i+16*col, 0, "str q%s, [x0, #]", a[i])
			k.memory(true, 4*i+col)
		}
	}
}

// near handles distances 16, 8, 4 and 2, block by block. X1 points to the factors.
func (k *kernel) near(firstBlock int) {
	var in [2][4]string
	for b := range 8 {
		k.block = firstBlock + b
		z := func(layer, i int) int { // factor i of block b in the layer with 2^layer factors
			i += b << (layer - 3)
			if k.inverse {
				return zeta(2<<layer - 1 - i)
			}
			return zeta(1<<layer + i)
		}
		tangled := func(b, i int) int { return b/2*128 + i*32 + b%2*16 }
		plain := func(b, i int) int { return 64*b + 16*i }
		from, to := plain, tangled
		if k.inverse {
			from, to = tangled, plain
		}
		if b%2 == 0 { // the results of two blocks replace the inputs of both
			for i := range 8 {
				off := from(b+i/4, i%4)
				in[i/4][i%4] = k.name("a")
				k.op(1, false, off, 0, "ldr q%s, [x0, #]", in[i/4][i%4])
				k.memory(false, off/16)
			}
		}
		a := in[b%2]
		store := func() {
			for i := range a {
				k.op(0, false, to(b, i), 0, "str q%s, [x0, #]", a[i])
				k.memory(true, to(b, i)/16)
			}
		}
		cross := func(op1, op2, kind string, i, j int) {
			a[i], a[j] = k.bin(op1, kind, a[i], a[j]), k.bin(op2, kind, a[i], a[j])
		}
		l := k.name("z")
		var own []int
		k.op(1, false, 2*len(k.lanes), 0, "ldr q%s, [x1, #]", l)
		at := len(k.lanes)
		k.lanes = append(k.lanes, make([]int, 8)...)
		reg := func(int) string { return l }
		f4 := k.lane(&own, reg, z(3, 0))
		f5 := [2]factor{k.lane(&own, reg, z(4, 0)), k.lane(&own, reg, z(4, 1))}
		copy(k.lanes[at:], own)
		f6 := [2]factor{k.vector(z(5, 0), z(5, 1)), k.vector(z(5, 2), z(5, 3))}
		f7 := k.vector(z(6, 0), z(6, 1), z(6, 2), z(6, 3), z(6, 4), z(6, 5), z(6, 6), z(6, 7))
		if k.inverse {
			k.butterfly(&a[0], &a[2], f7)
			k.butterfly(&a[1], &a[3], f7)
			cross("zip1", "zip2", ".8h", 0, 1)
			cross("zip1", "zip2", ".8h", 2, 3)
			a[1], a[2] = a[2], a[1]
			for i := 0; i < 4; i += 2 {
				cross("trn1", "trn2", ".4s", i, i+1)
				k.butterfly(&a[i], &a[i+1], f6[i/2])
				cross("trn1", "trn2", ".2d", i, i+1)
				k.butterfly(&a[i], &a[i+1], f5[i/2])
				k.reduce(a[i], "2.8h") // the lower half
			}
			k.butterfly(&a[0], &a[2], f4)
			k.butterfly(&a[1], &a[3], f4)
			store()
			continue
		}
		k.butterfly(&a[0], &a[2], f4)
		k.butterfly(&a[1], &a[3], f4)
		for i := 0; i < 4; i += 2 {
			k.butterfly(&a[i], &a[i+1], f5[i/2])
			cross("trn1", "trn2", ".2d", i, i+1)
			k.butterfly(&a[i], &a[i+1], f6[i/2])
			cross("trn1", "trn2", ".4s", i, i+1)
		}
		a[1], a[2] = a[2], a[1]
		cross("uzp1", "uzp2", ".8h", 0, 1)
		cross("uzp1", "uzp2", ".8h", 2, 3)
		k.butterfly(&a[0], &a[2], f7)
		k.butterfly(&a[1], &a[3], f7)
		store()
	}
}

func main() {
	log.SetFlags(0)
	steps := flag.Int("steps", 1200000, "annealing steps per start")
	seeds := flag.Int("seeds", 4, "starts")
	flag.Parse()
	name := flag.Arg(0)
	inverse := name == "invNttNEON"
	if !inverse && name != "nttNEON" {
		log.Fatal("unknown function")
	}
	w := func(format string, a ...any) { fmt.Printf(format, a...) }
	k := &kernel{program: newProgram(1, 2, 31), q: "0.h[2]"}
	comment := "// constants for the products with Zetas[1..7]; q in the second pair"
	if inverse {
		k = &kernel{program: newProgram(1, 4, 31), q: "3.h[0]", inverse: true}
		comment = "// constants for the products with 2^32/128 and Zetas[1..7], then 20159 for the lower half, then q"
		k.near(0)
		k.wide(8)
		k.head = append(k.head, 20159, 20159, 20159, 20159, 0, 0, 0, 0, q, 0, 0, 0, 0, 0, 0, 0)
	} else {
		k.wide(0)
		k.near(4)
	}
	w("// Code generated by csrc/ntt.go. DO NOT EDIT.\n\n#include \"textflag.h\"\n\n%s\n%s\n", comment, table("nttHead", k.head))
	w("// per block of 32 coefficients constants for the distances 16 and 8, then for 4 and 2\n%s\n", table("nttBlocks", k.lanes))
	w("// func %s(p *[256]int16)\nTEXT ·%s(SB), NOSPLIT, $0-8\n\tMOVD p+0(FP), R0\n\tMOVD $nttHead<>(SB), R1\n", name, name)
	if inverse {
		w("\tVLD1 (R1), [V0.H8, V1.H8, V2.H8, V3.H8]\n")
	} else {
		w("\tVLD1 (R1), [V0.H8, V1.H8]\n")
	}
	w("\tMOVD $nttBlocks<>(SB), R1\n%s\tRET\n", optimise(name, k.program, 240, *steps, *seeds).code(-1))
}
