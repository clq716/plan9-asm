//go:build ignore

// Generates nttNEON_arm64.s and invNttNEON_arm64.s:
//
//	go run csrc/ntt.go csrc/sched.go nttNEON > nttNEON_arm64.s
//
// Lazy Dilithium transforms whose results are the same representatives as those
// of circl. Every product there is, with R = 2^32 and m = -z*b/q mod R,
//
//	t = (z*b + m*q) / R,   0 <= m < R,
//
// and is not reduced further, so t must be computed exactly although NEON has no
// high half of an unsigned product. The trick is to move the constants of the
// computation out of the loop:
//
//   - A coefficient s is kept as s' = s - o with a constant o that depends only
//     on the position and the layer.
//   - m' = m - R/2 is a signed number. m' = z*b'/-q + C with the constant
//     C = z*o/-q - R/2 is one MLA into a register that has just been loaded.
//   - t = z*b'/R + m'*q/R + c with the constant c = z*o/R + q/2. The two products
//     are computed 2^8 times too large (2^7 at the end of the inverse) by SQDMULH and SQRDMLAH. Their sum has an
//     error of less than 1.5, so a shift by 8 gives exactly u = t - k for a
//     constant integer k, unless c is too close to a rounding boundary. This is
//     checked for every constant below; four variants of the rounding are
//     available, one of them fits each instruction.
//   - k and the 2q (or 256q) which circl adds to keep differences positive become
//     part of the o of the results: a butterfly costs three multiplications, one
//     shift, one addition and one subtraction.
//
// The generator follows all offsets and bounds with exact integers.
package main

import (
	"flag"
	"fmt"
	"log"
	"math/bits"
)

const (
	q     = 8380417
	qinv  = 4236238847 // -1/q mod 2^32
	scale = 8          // products are computed 2^scale times too large
	half  = 1 << 31
	n     = 256
)

func pow(b, e int64) int64 {
	r := int64(1)
	for ; e > 0; e >>= 1 {
		if e&1 != 0 {
			r = r * b % q
		}
		b = b * b % q
	}
	return r
}

// zeta returns entry k of Zetas or InvZetas of circl.
func zeta(inverse bool, k int) int64 {
	const mont = 1 << 32 % q
	if !inverse {
		return pow(1753, int64(bits.Reverse8(uint8(k)))) * mont % q
	}
	return pow(1753, 512-int64(256-int(bits.Reverse8(uint8(255-k))))) * mont % q
}

func low(z int64) uint32  { return uint32(z) * qinv }
func high(z int64) uint32 { return uint32(z << (scale - 1)) }

// variant selects the rounding: SQRDMULH or SQDMULH, then SRSHR or SSHR.
type variant struct{ roundProduct, roundShift bool }

func (v variant) text() (product, shift string) {
	product, shift = "sqdmulh", "sshr"
	if v.roundProduct {
		product = "sqrdmulh"
	}
	if v.roundShift {
		shift = "srshr"
	}
	return
}

func floorDiv(a, b int64) int64 {
	d := a / b
	if a%b < 0 {
		d--
	}
	return d
}

// constant returns k = t - u for a product with z of a number with offset o, and
// whether u is t - k for all possible rounding errors.
func (v variant) constant(z, o int64) (k int64, ok bool) {
	// u = floor(t - c + e/2^scale + (1/2 or 0)), c = (z*o + q*2^31) / 2^32.
	// SQRDMLAH errs by at most 1/2 up or down, the first product by up to 1 down
	// or 1/2 up or down. Everything times 2^32:
	x := -(z*o + q*half)
	if v.roundShift {
		x += half
	}
	const unit = 1 << (32 - scale)
	lo, hi := x-unit*3/2, x+unit/2
	if v.roundProduct {
		lo, hi = x-unit, x+unit
	}
	k = -floorDiv(x, 1<<32)
	return k, -floorDiv(lo, 1<<32) == k && -floorDiv(hi, 1<<32) == k
}

// coefficient describes one position: its value is register + offset, and lies in [0, max].
type coefficient struct{ offset, max int64 }

func (c coefficient) check(what string) {
	if c.max > 1<<32-1 {
		log.Fatal(what, ": unsigned overflow in the original")
	}
}

// signed checks that a register with values lo-offset .. hi-offset is a signed 32-bit number.
func signed(lo, hi, offset int64) {
	if lo-offset < -half || hi-offset >= half {
		log.Fatal("value out of range ", lo-offset, " ", hi-offset)
	}
}

// fits checks that 2^bits * u is a signed 32-bit number for lo <= u <= hi, with room for roundings.
func fits(lo, hi int64, bits int) {
	if (hi+1)<<bits >= half || (lo-1)<<bits < -half {
		log.Fatal("product too large: ", lo, " ", hi)
	}
}

type pair struct{ a, b, k int } // positions and index of the factor

type kernel struct {
	*program
	inverse bool
	at      [n]coefficient
	count   int
}

func (k *kernel) name(prefix string) string {
	k.count++
	return fmt.Sprint(prefix, k.count)
}

func (k *kernel) arith(op, d, a, b string) {
	k.op(1, false, 0, 0, "%s v{%s}.4s, v{%s}.4s, v{%s}.4s", op, d, a, b)
}

func (k *kernel) permute(op, kind, a, b string) string {
	d := k.name("p")
	k.op(1, false, 0, 0, "%s v{%s}%s, v{%s}%s, v{%s}%s", op, d, kind, a, kind, b, kind)
	return d
}

func (k *kernel) load(base string, off, step int) string {
	x := k.name("c")
	if base == "x2" && step > 0 { // the register is one step behind, LDR has no large negative offsets
		off += step
	}
	k.op(1, false, off, step, "ldr q{%s}, [%s, #]", x, base)
	return x
}

// place is where the constants of a vector instruction live: a register and the offset
// for the first loop iteration, and the distance to those of the next one.
type place struct {
	base      string
	off, step int
	data      *[]uint32
}

func (p place) write(iteration, lane int, v uint32) {
	i := (p.off+iteration*p.step)/4 + lane
	for len(*p.data) <= i || len(*p.data)%4 != 0 {
		*p.data = append(*p.data, 0)
	}
	if old := (*p.data)[i]; p.step == 0 && iteration > 0 && old != v {
		log.Fatal("constants differ between iterations")
	}
	(*p.data)[i] = v
}

// butterfly transforms a and b. pairs lists the positions for every loop iteration and
// lane. fz and fl are operands with the factors, c receives the constants C.
// With last (two places), the results are the final values.
func (k *kernel) butterfly(a, b string, pairs [][4]pair, fz, fl string, c place, last ...place) (string, string) {
	var use variant
	found := false
	// SSHR is faster than SRSHR
	for _, v := range []variant{{false, false}, {true, false}, {false, true}, {true, true}} {
		found = true
		for _, ps := range pairs {
			for _, p := range ps {
				_, ok := v.constant(zeta(k.inverse, p.k), k.factorOffset(p))
				found = found && ok
			}
		}
		if found {
			use = v
			break
		}
	}
	if !found && last == nil {
		log.Fatal("no suitable rounding")
	}
	for it, ps := range pairs {
		for lane, p := range ps {
			x, y, z, o := k.at[p.a], k.at[p.b], zeta(k.inverse, p.k), k.factorOffset(p)
			c.write(it, lane, low(z)*uint32(o)-half)
			s, _ := use.constant(z, o)
			if !k.inverse {
				if last != nil {
					// t = u + q, so that x + o + q is the same for both results; the constant
					// 2^scale * (c - q) enters the product as its accumulator
					last[0].write(it, lane, uint32(floorDiv((z*o+q*half-q<<32)>>(32-scale-1)+1, 2)))
					last[1].write(it, lane, uint32(x.offset+q))
				}
				signed(0, y.max, o)
				t := q + z*y.max>>32 + 1
				if last != nil {
					fits(-q, t-q, scale)
				} else {
					fits(-z*o>>32-q/2, z*(y.max-o)>>32+q/2, scale)
				}
				k.at[p.a] = coefficient{x.offset + s, x.max + t}
				k.at[p.b] = coefficient{x.offset + 2*q - s, x.max + 2*q}
			} else {
				signed(256*q-y.max, 256*q+x.max, o)
				k.at[p.a] = coefficient{x.offset + y.offset, x.max + y.max}
				t := q + z*(256*q+x.max)>>32 + 1
				fits(z*(256*q-y.max-o)>>32-q/2, z*(256*q+x.max-o)>>32+q/2, scale)
				k.at[p.b] = coefficient{s, t}
			}
			k.at[p.a].check("sum")
			k.at[p.b].check("difference")
		}
	}
	d, s, h := b, k.name("s"), k.name("h")
	if k.inverse {
		d = k.name("d")
		k.arith("add", s, a, b)
		k.arith("sub", d, a, b)
	}
	m := k.load(c.base, c.off, c.step)
	k.op(1, true, 0, 0, "mla v{%s}.4s, v{%s}.4s, v%s", m, d, fl)
	product, shift := use.text()
	if last != nil {
		h = k.load(last[0].base, last[0].off, last[0].step)
		k.op(1, true, 0, 0, "sqrdmlah v{%s}.4s, v{%s}.4s, v%s", h, d, fz)
		shift = "srshr"
	} else {
		k.op(1, false, 0, 0, "%s v{%s}.4s, v{%s}.4s, v%s", product, h, d, fz)
	}
	k.op(1, true, 0, 0, "sqrdmlah v{%s}.4s, v{%s}.4s, v0.s[0]", h, m)
	u := k.name("u")
	k.op(1, false, 0, 0, "%s v{%s}.4s, v{%s}.4s, #%d", shift, u, h, scale)
	if k.inverse {
		return s, u
	}
	if last != nil {
		o := k.load(last[1].base, last[1].off, last[1].step)
		x := k.name("a")
		k.arith("add", x, a, o)
		a = x
		k.arith("add", k.fix("pair0", 30), a, u)
		k.arith("sub", k.fix("pair1", 31), a, u)
		return "pair0", "pair1"
	}
	e := k.name("e")
	k.arith("add", s, a, u)
	k.arith("sub", e, a, u)
	return s, e
}

// factorOffset returns the offset of the number that is multiplied.
func (k *kernel) factorOffset(p pair) int64 {
	if k.inverse {
		return k.at[p.a].offset - k.at[p.b].offset + 256*q
	}
	return k.at[p.b].offset
}

// tables of constants, each with its own base register
type tables struct{ fixed, head, factors, tail []uint32 }

// rows handles distances 128 to 16, four columns per iteration. X1 points to the constants.
// The factors are in V0-V7 (V0.S[0] is q).
func (k *kernel) rows(t *tables) {
	var a [16]string
	for i := range a {
		a[i] = k.name("a")
		k.op(1, false, 64*i, 16, "ldr q{%s}, [x0, #]", a[i])
	}
	next := func() place {
		if !k.inverse { // all columns have the same constants
			return place{"x1", 4 * len(t.head), 0, &t.head}
		}
		// the constants for the iterations lie next to each other
		p := place{"x1", 4 * len(t.head), 16, &t.head}
		t.head = append(t.head, make([]uint32, 16)...)
		return p
	}
	t.fixed = append(t.fixed, q<<(scale-1), q<<(scale-2))
	slot := map[int]int{}
	for step := range 4 {
		dist := 8 >> step // in rows
		if k.inverse {
			dist = 1 << step
		}
		for i := range a {
			if i&dist != 0 {
				continue
			}
			f := 8/dist + i/(2*dist)
			if k.inverse {
				f = n - 16/dist + i/(2*dist)
			}
			var fz, fl string
			if f == 240 { // does not fit into the registers
				w := k.load("x2", 0, 0)
				fz, fl = "{"+w+"}.s[0]", "{"+w+"}.s[1]"
			} else {
				if slot[f] == 0 {
					slot[f] = len(t.fixed)
					t.fixed = append(t.fixed, high(zeta(k.inverse, f)), low(zeta(k.inverse, f)))
				}
				l := slot[f]
				fz, fl = fmt.Sprintf("%d.s[%d]", l/4, l%4), fmt.Sprintf("%d.s[%d]", l/4, l%4+1)
			}
			var pairs [][4]pair
			for it := range 4 {
				var ps [4]pair
				for lane := range ps {
					c := 4*it + lane
					ps[lane] = pair{16*i + c, 16*(i+dist) + c, f}
				}
				pairs = append(pairs, ps)
			}
			a[i], a[i+dist] = k.butterfly(a[i], a[i+dist], pairs, fz, fl, next())
		}
	}
	if k.inverse {
		const f = 41978 // 2^64 / 256
		l := len(t.fixed)
		t.fixed = append(t.fixed, high(f)/2, low(f)) // t can exceed 2^23 here, so everything is halved
		// position 0 has never been multiplied, its value needs all 32 bits
		add := next()
		for it := range 4 {
			for lane := range 4 {
				add.write(it, lane, 0)
			}
		}
		x := k.at[0]
		if x.offset != 0 {
			log.Fatal("unexpected offset")
		}
		k.at[0].offset = 256 * q
		add.write(0, 0, uint32(-k.at[0].offset&0xffffffff))
		o := k.load(add.base, add.off, add.step)
		y := k.name("a")
		k.arith("add", y, a[0], o)
		a[0] = y
		for i := range a {
			cm, ch := next(), next()
			for it := range 4 {
				for lane := range 4 {
					x := k.at[16*i+4*it+lane]
					signed(0, x.max, x.offset)
					fits(0, q+f*x.max>>32, scale-1)
					cm.write(it, lane, low(f)*uint32(x.offset)-half)
					ch.write(it, lane, uint32(floorDiv((f*x.offset+q*half)>>(32-scale)+1, 2)))
				}
			}
			m, h := k.load(cm.base, cm.off, cm.step), k.load(ch.base, ch.off, ch.step)
			k.op(1, true, 0, 0, "mla v{%s}.4s, v{%s}.4s, v%d.s[%d]", m, a[i], l/4, l%4+1)
			k.op(1, true, 0, 0, "sqrdmlah v{%s}.4s, v{%s}.4s, v%d.s[%d]", h, a[i], l/4, l%4)
			k.op(1, true, 0, 0, "sqrdmlah v{%s}.4s, v{%s}.4s, v0.s[1]", h, m)
			a[i] = k.name("r")
			k.op(1, false, 0, 0, "srshr v{%s}.4s, v{%s}.4s, #%d", a[i], h, scale-1)
		}
		t.factors = append(t.factors, high(zeta(true, 240)), low(zeta(true, 240)), 0, 0)
	}
	for len(t.fixed) < 32 {
		t.fixed = append(t.fixed, 0)
	}
	if len(t.fixed) > 32 {
		log.Fatal("too many factors")
	}
	for i := range a {
		k.op(0, false, 64*i, 16, "str q{%s}, [x0, #]", a[i])
	}
}

// blocks handles distances 8 to 1, several blocks of 16 coefficients per iteration.
// X1 points to the factors, X2 to the other constants.
func (k *kernel) blocks(t *tables, perPass int) {
	passes := k.passes
	type table struct {
		base    string
		size    int // bytes per block
		used    int
		data    *[]uint32
		current int
	}
	t1 := &table{base: "x1", data: &t.factors}
	t2 := &table{base: "x2", data: &t.tail}
	t1.size, t2.size = 10*16, 12*16
	if k.inverse {
		t2.size = 8 * 16
	}
	next := func(t *table) place {
		p := place{t.base, t.current*t.size + t.used, perPass * t.size, t.data}
		t.used += 16
		if t.used > t.size {
			log.Fatal("table size")
		}
		return p
	}
	for b := range perPass {
		k.block = b
		t1.current, t1.used, t2.current, t2.used = b, 0, b, 0
		// two values per LDP
		couple := func(p place, second place) (string, string) {
			x, y := k.name("f"), k.name("f")
			k.op(2, false, p.off, p.step, "ldp q{%s}, q{%s}, [%s, #]", x, y, p.base)
			return x, y
		}
		factor := func(p place, lane int, index func(block int) int, f func(int64) uint32) {
			for it := range passes {
				p.write(it, lane, f(zeta(k.inverse, index(it*perPass+b))))
			}
		}
		first := func(l int) int { // index of the first factor for distance l
			if k.inverse {
				return n - n/l
			}
			return n / 2 / l
		}
		// factors for distances 8 and 4
		w0, w1 := next(t1), next(t1)
		v0, v1 := couple(w0, w1)
		for i, l := range []int{8, 4, 4} {
			w := w0
			if i == 2 {
				w = w1
			}
			index := func(block int) int { return first(l) + block*8/l + i/2 }
			factor(w, 2*i%4, index, high)
			factor(w, 2*i%4+1, index, low)
		}
		lanes := []string{"{" + v0 + "}", "{" + v1 + "}"}
		positions := func(f func(lane int) (a, b, k int)) (ps [][4]pair) {
			for it := range passes {
				var p [4]pair
				for lane := range p {
					block := it*perPass + b
					x, y, z := f(lane)
					l := y - x
					p[lane] = pair{16*block + x, 16*block + y, first(l) + block*8/l + z}
				}
				ps = append(ps, p)
			}
			return ps
		}
		var a [4]string
		wide := func() { // distance 8
			for i := range 2 {
				a[i], a[i+2] = k.butterfly(a[i], a[i+2], positions(func(l int) (int, int, int) { return 4*i + l, 4*i + l + 8, 0 }), lanes[0]+".s[0]", lanes[0]+".s[1]", next(t2))
			}
		}
		four := func(i int) { // distance 4
			f := lanes[i/2] + ".s[" + []string{"2", "", "0"}[i] + "]"
			g := lanes[i/2] + ".s[" + []string{"3", "", "1"}[i] + "]"
			a[i], a[i+1] = k.butterfly(a[i], a[i+1], positions(func(l int) (int, int, int) { return 4*i + l, 4*i + l + 4, i / 2 }), f, g, next(t2))
		}
		inner := func(i, dist int, last ...place) { // distances 2 and 1
			wz := next(t1)
			wl := next(t1)
			ps := positions(func(l int) (int, int, int) {
				x := 4*i + 2*l // distance 1: 0 2 4 6
				if dist == 2 {
					x = 4*i + l&1 + l&2*2 // 0 1 4 5
				}
				return x, x + dist, x / (2 * dist)
			})
			for it := range passes {
				for lane, p := range ps[it] {
					wz.write(it, lane, high(zeta(k.inverse, p.k)))
					wl.write(it, lane, low(zeta(k.inverse, p.k)))
				}
			}
			z, l := couple(wz, wl)
			a[i], a[i+1] = k.butterfly(a[i], a[i+1], ps, "{"+z+"}.4s", "{"+l+"}.4s", next(t2), last...)
		}
		swap := func(op, kind string, i int) {
			a[i], a[i+1] = k.permute(op+"1", kind, a[i], a[i+1]), k.permute(op+"2", kind, a[i], a[i+1])
		}
		for i := 0; i < 4; i += 2 {
			a[i], a[i+1] = couple(place{"x0", 64*b + 16*i, 64 * perPass, nil}, place{})
		}
		if !k.inverse {
			wide()
			for i := 0; i < 4; i += 2 {
				four(i)
				swap("trn", ".2d", i)
				inner(i, 2)
				swap("trn", ".4s", i)
				inner(i, 1, next(t2), next(t2))
				k.op(0, false, 0, 0, "st2 {v{pair0}.4s, v{pair1}.4s}, [x3], 32")
			}
			continue
		}
		for i := 0; i < 4; i += 2 {
			swap("uzp", ".4s", i)
			inner(i, 1)
			swap("trn", ".4s", i)
			inner(i, 2)
			swap("trn", ".2d", i)
			four(i)
		}
		wide()
		for i := 0; i < 4; i += 2 {
			k.op(0, false, 64*b+16*i, 64*perPass, "stp q{%s}, q{%s}, [x0, #]", a[i], a[i+1])
		}
	}
}

func main() {
	log.SetFlags(0)
	steps := flag.Int("steps", 1500000, "annealing steps per start")
	seeds := flag.Int("seeds", 3, "starts")
	flag.Parse()
	name := flag.Arg(0)
	inverse := name == "invNttNEON"
	if !inverse && name != "nttNEON" {
		log.Fatal("unknown function")
	}
	const perPass = 4
	k := &kernel{inverse: inverse}
	for i := range k.at {
		k.at[i].max = 2 * q
	}
	var t tables
	var rows, blocks *program
	doRows := func() {
		k.program = newProgram(4, 8, 31)
		k.rows(&t)
		rows = k.program
	}
	doBlocks := func() {
		last := 31
		if !inverse {
			last = 29
		}
		k.program = newProgram(16/perPass, 1, last)
		k.blocks(&t, perPass)
		blocks = k.program
	}
	var special []uint32 // factor 240 of the inverse transform
	if inverse {
		doBlocks()
		keep := t.factors
		t.factors = nil
		doRows()
		special, t.factors = t.factors, keep
	} else {
		doRows()
		doBlocks()
	}
	w := func(format string, a ...any) { fmt.Printf(format, a...) }
	w("// Code generated by csrc/ntt.go. DO NOT EDIT.\n\n#include \"textflag.h\"\n\n")
	w("// q*2^7, q*2^6, and the factors z of the distances 128 to 16 as pairs z*2^7, -z/q mod 2^32\n%s\n", table("nttFixed", t.fixed))
	if inverse {
		w("// one more pair\n%s\n", table("nttExtra", special))
	}
	columns := 4
	if inverse {
		columns = 16
	}
	w("// constants for the distances 128 to 16, for %d columns each\n%s\n", columns, table("nttHead", t.head))
	w("// factors for the distances 8 to 1, per block of 16 coefficients\n%s\n", table("nttFactors", t.factors))
	w("// constants for the distances 8 to 1, per block of 16 coefficients\n%s\n", table("nttTail", t.tail))
	w("// func %s(p *[256]uint32)\nTEXT ·%s(SB), NOSPLIT, $0-8\n", name, name)
	w("\tMOVD p+0(FP), R0\n\tMOVD $nttFixed<>(SB), R1\n")
	size := 64 * perPass
	writeBlocks := func() {
		w("\n\t// distances 8 to 1\n\tMOVD $nttFactors<>(SB), R1\n\tMOVD $nttTail<>(SB), R2\n\tSUB $%d, R2\n", len(t.tail)*4*perPass/16)
		w("%s", optimise("blocks", blocks, 18*perPass, *steps, *seeds).pipelined("blocks", "R4", "R0", size, "R1", perPass*160, "R2", len(t.tail)*4*perPass/16))
	}
	writeRows := func() {
		w("\n\t// distances 128 to 16, by columns\n\tMOVD $nttHead<>(SB), R1\n")
		if inverse {
			w("\tMOVD $nttExtra<>(SB), R2\n")
		}
		ii := 52
		if inverse {
			ii = 72
		}
		step := []any{"R0", 16}
		if inverse {
			step = append(step, "R1", 16)
		}
		w("%s", optimise("rows", rows, ii, *steps, *seeds).pipelined("rows", "R4", step...))
	}
	if inverse {
		w("\tFMOVS (R1), F0\n")
		writeBlocks()
		w("\n\tSUB $%d, R0\n\tMOVD $nttFixed<>(SB), R1\n\tVLD1.P 64(R1), [V0.S4, V1.S4, V2.S4, V3.S4]\n\tVLD1 (R1), [V4.S4, V5.S4, V6.S4, V7.S4]\n", 4*n)
		writeRows()
	} else {
		w("\tMOVD R0, R3\n\tVLD1.P 64(R1), [V0.S4, V1.S4, V2.S4, V3.S4]\n\tVLD1 (R1), [V4.S4, V5.S4, V6.S4, V7.S4]\n")
		writeRows()
		w("\n\tSUB $64, R0\n")
		writeBlocks()
	}
	w("\tRET\n")
}
