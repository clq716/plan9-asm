//go:build ignore

// Generates the number theoretic transforms of ML-KEM:
//
//	go run csrc/ntt.go csrc/sched.go [-steps n] function
//
// (FIPS 203, Algorithms 9 and 10). Factors are applied with a rounded Barrett
// product (Becker, Hwang, Kannwischer, Yang, Yang: "Neon NTT", 2021) with the
// precomputed z' = round(z 2^15 / q):
//
//	t = b z - sqrdmulh(b, z') q,   |t| <= q/2 + |b| q/2^16
//
// Sums are not reduced as long as they fit into 16 bits, that is up to 9.8 q.
//
// Forward: a butterfly (a, b) -> (a + bz, a - bz) lets the coefficients grow by
// little more than q/2, to 5.4 q after all seven layers. One more Barrett step
// with the quotient sqrdmulh(x, 10) gives |x| < 0.6 q, and UMIN(x, x + q) the result.
//
// Inverse: a butterfly (a, b) -> (a + b, (b - a)z) doubles the sums, products
// start again near q/2. The sums of 8 inputs are reduced before the fourth
// layer. Interval arithmetic then gives 9.88 q for the largest sum in columns
// 0-7 of the last layer, so those are reduced once more, and at most 9.74 q
// everywhere else. The last layer multiplies both outputs, by s = 2^9 =
// 2^16 / 128 and by z s, where 2^16 is the factor that the original carries.
// The products are below q in absolute value.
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

const q = 3329

// zeta returns 17^BitRev7(k) mod q, in (-q/2, q/2).
func zeta(k int) int {
	r := 1
	for range bits.Reverse8(uint8(k)) >> 1 {
		r = r * 17 % q
	}
	return center(r)
}

func center(x int) int {
	if x = (x%q + q) % q; x > q/2 {
		x -= q
	}
	return x
}

// companion returns round(z 2^15 / q).
func companion(z int) int { return (z<<16+q+2*q<<16)/(2*q) - 1<<16 }

// pairs returns a factor and its companion for each value.
func pairs(z ...int) (t []int) {
	for _, x := range z {
		t = append(t, x, companion(x))
	}
	return t
}

// vectors returns eight lanes of factors, each repeated, followed by their companions.
func vectors(z ...int) (t []int) {
	for _, f := range []func(int) int{func(x int) int { return x }, companion} {
		for i := range 8 {
			t = append(t, f(z[i*len(z)/8]))
		}
	}
	return t
}

func tables(inverse bool) (head, lanes, tail []int) {
	if inverse {
		head = pairs(512, center(512*zeta(1)))
	} else {
		head = append(pairs(zeta(1)), q, 10)
	}
	for k := 2; k < 8; k++ {
		i := k
		if inverse {
			i = 3<<(bits.Len(uint(k))-1) - 1 - k // the factors of a layer in descending order
		}
		head = append(head, pairs(zeta(i))...)
	}
	for b := range 8 {
		z := func(layer, i int) int { // factor i of block b in the layer with 2^layer factors
			i += b << (layer - 3)
			if inverse {
				return zeta(2<<layer - 1 - i)
			}
			return zeta(1<<layer + i)
		}
		lanes = append(append(lanes, pairs(z(3, 0), z(4, 0), z(4, 1))...), 0, 0)
		tail = append(append(tail, vectors(z(5, 0), z(5, 1))...), vectors(z(5, 2), z(5, 3))...)
		tail = append(append(tail, vectors(z(6, 0), z(6, 1), z(6, 2), z(6, 3))...), vectors(z(6, 4), z(6, 5), z(6, 6), z(6, 7))...)
	}
	return head, lanes, tail
}

type kernel struct {
	*program
	inverse bool
	n       int
	q       string // lane that holds q
	ten     string // lane that holds 10
	qs      string // register that holds q in every lane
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

// product returns b z; z and zc are operands.
func (k *kernel) product(b, z, zc string) string {
	t, h := k.name("t"), k.name("h")
	k.op(1, false, 0, 0, "mul v%s.8h, v%s.8h, v%s", t, b, z)
	k.op(1, false, 0, 0, "sqrdmulh v%s.8h, v%s.8h, v%s", h, b, zc)
	k.op(1, true, 0, 0, "mls v%s.8h, v%s.8h, v%s", t, h, k.q)
	return t
}

func (k *kernel) butterfly(a, b, z, zc string) (string, string) {
	if k.inverse {
		return k.bin("add", ".8h", a, b), k.product(k.bin("sub", ".8h", b, a), z, zc)
	}
	t := k.product(b, z, zc)
	return k.bin("add", ".8h", a, t), k.bin("sub", ".8h", a, t)
}

func (k *kernel) reduce(a string) {
	h := k.name("h")
	k.op(1, false, 0, 0, "sqrdmulh v%s.8h, v%s.8h, v%s", h, a, k.ten)
	k.op(1, true, 0, 0, "mls v%s.8h, v%s.8h, v%s", a, h, k.q)
}

// positive adds q to negative values and puts the result into d.
func (k *kernel) positive(d, a string) {
	c := k.name("c")
	k.op(1, false, 0, 0, "add v%s.8h, v%s.8h, v%s.8h", c, a, k.qs)
	k.op(1, false, 0, 0, "umin v%s.8h, v%s.8h, v%s.8h", d, a, c)
}

// head handles distances 128, 64 and 32, column by column. V0 and V1 hold the table.
func (k *kernel) head(firstBlock int) {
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
				if layer == 0 && col == 0 {
					k.reduce(a[0])
				}
			}
			for i := range a {
				s := 4 >> layer
				if i&s != 0 {
					continue
				}
				l := 2 * (1<<layer + i>>(3-layer)) // 2, 4, 6, 8, ...
				if layer == 0 {
					l = 0
					if k.inverse {
						l = 2
					}
				}
				lane := func(l int) string { return fmt.Sprintf("%d.h[%d]", l/8, l%8) }
				a[i], a[i+s] = k.butterfly(a[i], a[i+s], lane(l), lane(l+1))
			}
		}
		for i := range a {
			if k.inverse {
				if i < 4 {
					a[i] = k.product(a[i], "0.h[0]", "0.h[1]")
				}
				x := k.name("r")
				k.positive(x, a[i])
				a[i] = x
			}
			k.op(0, false, 64*i+16*col, 0, "str q%s, [x0, #]", a[i])
			k.memory(true, 4*i+col)
		}
	}
}

// tail handles distances 16, 8, 4 and 2, block by block. X1 and X2 point to the tables.
func (k *kernel) tail(firstBlock int) {
	var pair []string
	if !k.inverse {
		pair = []string{"{" + k.fix("pair0", 30) + "}", "{" + k.fix("pair1", 31) + "}"}
	}
	for b := range 8 {
		k.block = firstBlock + b
		load := func(base, off int) (string, string) {
			x, y := k.name("a"), k.name("b")
			k.op(2, false, off, 0, "ldp q%s, q%s, [x%d, #]", x, y, base)
			if base == 0 {
				k.memory(false, off/16, off/16+1)
			}
			return x, y
		}
		z := k.name("z")
		var f [8]string
		k.op(1, false, 16*b, 0, "ldr q%s, [x2, #]", z)
		for i := 0; i < 8; i += 2 {
			f[i], f[i+1] = load(1, 128*b+16*i)
		}
		var a [4]string
		lane := func(l int) string { return fmt.Sprintf("%s.h[%d]", z, l) }
		wide := func() {
			for i := range 2 {
				a[i], a[i+2] = k.butterfly(a[i], a[i+2], lane(0), lane(1))
			}
		}
		near := func() {
			a[0], a[1] = k.butterfly(a[0], a[1], lane(2), lane(3))
			a[2], a[3] = k.butterfly(a[2], a[3], lane(4), lane(5))
		}
		swap := func(kind string, i int) {
			a[i], a[i+1] = k.bin("trn1", kind, a[i], a[i+1]), k.bin("trn2", kind, a[i], a[i+1])
		}
		inner := func(i, l int) { a[i], a[i+1] = k.butterfly(a[i], a[i+1], f[l+i]+".8h", f[l+i+1]+".8h") }
		if !k.inverse {
			a[0], a[1] = load(0, 64*b)
			a[2], a[3] = load(0, 64*b+32)
			wide()
			near()
			for i := 0; i < 4; i += 2 {
				swap(".2d", i)
				inner(i, 0)
				swap(".4s", i)
				inner(i, 4)
				for j := range 2 {
					k.reduce(a[i+j])
					k.positive(pair[j], a[i+j])
				}
				k.op(0, false, 0, 0, "st2 {v%s.4s, v%s.4s}, [x3], 32", pair[0], pair[1])
			}
			continue
		}
		for i := 0; i < 4; i += 2 {
			x, y := load(0, 64*b+16*i)
			a[i], a[i+1] = k.bin("uzp1", ".4s", x, y), k.bin("uzp2", ".4s", x, y)
			inner(i, 4)
			swap(".4s", i)
			inner(i, 0)
			swap(".2d", i)
		}
		near()
		k.reduce(a[0])
		k.reduce(a[2])
		wide()
		for i := 0; i < 4; i += 2 {
			k.op(0, false, 64*b+16*i, 0, "stp q%s, q%s, [x0, #]", a[i], a[i+1])
			k.memory(true, 4*b+i, 4*b+i+1)
		}
	}
}

func main() {
	log.SetFlags(0)
	steps := flag.Int("steps", 1200000, "annealing steps per start")
	seeds := flag.Int("seeds", 4, "starts")
	flag.Parse()
	name := flag.Arg(0)
	inverse := name == "internalInverseNTTNEON"
	if !inverse && name != "internalNTTNEON" {
		log.Fatal("unknown function")
	}
	w := func(format string, a ...any) { fmt.Printf(format, a...) }
	head, lanes, tail := tables(inverse)
	param := map[bool]string{false: "f *ringElement", true: "f *nttElement"}[inverse]
	comment := "// q, 10 and for k = 1..7 the factor 17^BitRev7(k) mod+- q and round(factor * 2^15 / q)"
	if inverse {
		comment = "// factors 2^9, 2^9 * 17^64 and 17^BitRev7(k) for k = 3, 2, 7, 6, 5, 4 mod+- q, each with round(factor * 2^15 / q)"
	}
	w("// Code generated by csrc/ntt.go. DO NOT EDIT.\n\n#include \"textflag.h\"\n\n%s\n%s\n", comment, table("nttHead", head))
	w("// per block of 32 coefficients three factors for distances 16 and 8, each with its companion\n%s\n", table("nttLanes", lanes))
	w("// per block of 32 coefficients 8 factors and their 8 companions for each pair of vectors,\n// for distances 4 and 2\n%s\n", table("nttTail", tail))
	w("// func %s(%s)\nTEXT ·%s(SB), NOSPLIT, $0-8\n\tMOVD f+0(FP), R0\n", name, param, name)
	k := &kernel{program: newProgram(1, 3, 29), inverse: inverse, q: "0.h[2]", ten: "0.h[3]", qs: "2"}
	w("\tMOVD $nttHead<>(SB), R1\n\tVLD1 (R1), [V0.H8, V1.H8]\n")
	w("\tMOVD $nttTail<>(SB), R1\n\tMOVD $nttLanes<>(SB), R2\n")
	if inverse {
		k = &kernel{program: newProgram(1, 4, 31), inverse: inverse, q: "2.h[0]", ten: "2.h[1]", qs: "3"}
		w("\tMOVD $%#x, R3 // q and 10\n\tVMOV R3, V2.D[0]\n\tVDUP V2.H[0], V3.H8\n", 10<<16|q)
		k.tail(0)
		k.head(8)
	} else {
		w("\tMOVD R0, R3\n\tVDUP V0.H[2], V2.H8\n")
		k.head(0)
		k.tail(4)
	}
	w("%s\tRET\n", optimise(name, k.program, 260, *steps, *seeds).code(-1))
}
