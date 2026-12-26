//go:build ignore

// Generates internalNTTNEON_arm64.s: go run csrc/gen.go [-steps n] [output]
//
// Forward ML-DSA NTT (FIPS 204, Algorithm 41). A butterfly multiplies with a
// rounded Barrett product (Becker, Hwang, Kannwischer, Yang, Yang: "Neon NTT",
// 2021), where z' = round(z * 2^31 / q):
//
//	t = z*b - sqrdmulh(b, z')*q,   |t| <= q/2 + |b|*q/2^32
//
// so coefficients grow by little more than q/2 per layer, stay below 6q < 2^26
// in absolute value after all eight layers, and are reduced only once, at the
// end. Layers 0-3 are merged in 16 registers and run on four columns at a time;
// layers 4-7 are merged on blocks of 16 consecutive coefficients.
//
// Both loops are software pipelined: every loop pass finishes iteration i
// (stage 1) while it starts iteration i+1 (stage 0). The order of the
// instructions is found by simulated annealing (some minutes with the default
// settings, always with the same result) against a model of the Kunpeng 920B:
// 4 vector operations per cycle, 2 of them multiplications, 2 loads, 1 store,
// measured latencies and a small reordering window.
package main

import (
	"flag"
	"fmt"
	"log"
	"math"
	"math/bits"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
)

const (
	q      = 8380417
	blocks = 4 // blocks of 16 coefficients per iteration of the second loop
	passes = 4 // iterations of both loops
	name   = "internalNTTNEON"
)

// ---------------------------------------------------------------- tables

func zeta(k int) int64 {
	v := int64(1)
	for range bits.Reverse8(uint8(k)) {
		v = v * 1753 % q
	}
	if v > q/2 {
		v -= q
	}
	return v
}

// companion returns round(z * 2^31 / q).
func companion(z int64) int64 {
	x := z<<31 + q/2
	r := x % q
	if r < 0 {
		r += q
	}
	return (x - r) / q
}

// factors returns the factors with the given numbers followed by their companions.
func factors(ks ...int) (t []int64) {
	for _, k := range ks {
		t = append(t, zeta(k))
	}
	for _, k := range ks {
		t = append(t, companion(zeta(k)))
	}
	return t
}

func tables() (head, tail []int64) {
	head = []int64{q, 0}
	for k := 1; k < 16; k++ {
		head = append(head, factors(k)...)
	}
	for i := 0; i < 16; i++ {
		for _, k := range []int{16 + i, 32 + 2*i, 33 + 2*i} {
			tail = append(tail, factors(k)...)
		}
		tail = append(tail, 0, 0)
		k := 64 + 4*i
		tail = append(append(tail, factors(k, k, k+1, k+1)...), factors(k+2, k+2, k+3, k+3)...)
		k = 128 + 8*i
		tail = append(append(tail, factors(k, k+1, k+2, k+3)...), factors(k+4, k+5, k+6, k+7)...)
	}
	return head, tail
}

// ---------------------------------------------------------------- program

// reg is a value of the loop body, or ^n for the fixed register Vn.
type reg int

type op struct {
	name       string
	d, n, m    reg // m is unused by some, d is also read by mls
	lane       int // of m, -1 if none
	base       int // general register of loads and stores
	off        int
	step       int // advance of the base register per iteration
	block      int
	deps, used []dep
}

type dep struct{ op, latency int }

type program struct {
	ops    []op
	values int
	pool   []int  // available registers
	pair   [2]reg // successive operands of st2, always V30 and V31
}

const none = reg(math.MaxInt)

var (
	unit  = map[string]int{"ldr": 2, "ldp": 2, "str": 3, "stp": 3, "st2": 3, "mul": 1, "sqrdmulh": 1, "mls": 1}
	width = [4]int{4, 2, 2, 1}
)

func (p *program) paired(x reg) bool { return p.pair[1] > 0 && (x == p.pair[0] || x == p.pair[1]) }

func (p *program) value() reg { p.values++; return reg(p.values - 1) }

func (p *program) emit(o op) reg { p.ops = append(p.ops, o); return o.d }

func (p *program) arith(name string, block int, n, m reg, lane int) reg {
	return p.emit(op{name: name, d: p.value(), n: n, m: m, lane: lane, block: block})
}

// butterfly returns a + z*b and a - z*b.
func (p *program) butterfly(block int, a, b, z, zc reg, lane, laneC int) (reg, reg) {
	t := p.arith("mul", block, b, z, lane)
	h := p.arith("sqrdmulh", block, b, zc, laneC)
	p.emit(op{name: "mls", d: t, n: h, m: ^reg(0), lane: 0, block: block})
	return p.arith("add", block, a, t, -1), p.arith("sub", block, a, t, -1)
}

func headLoop() *program {
	p := &program{}
	for r := 8; r < 32; r++ {
		p.pool = append(p.pool, r)
	}
	var a [16]reg
	for i := range a {
		a[i] = p.emit(op{name: "ldr", d: p.value(), n: none, m: none, off: 64 * i, step: 16})
	}
	for layer := 0; layer < 4; layer++ {
		for i := range a {
			if s := 8 >> layer; i&s == 0 {
				k := 1<<layer + i>>(4-layer)
				a[i], a[i+s] = p.butterfly(0, a[i], a[i+s], ^reg(k/2), ^reg(k/2), k%2*2, k%2*2+1)
			}
		}
	}
	for i := range a {
		p.emit(op{name: "str", d: none, n: a[i], m: none, off: 64 * i, step: 16})
	}
	return p
}

func tailLoop() *program {
	p := &program{}
	for r := 2; r < 30; r++ {
		p.pool = append(p.pool, r)
	}
	p.pair[0], p.pair[1] = p.value(), p.value()
	for b := 0; b < blocks; b++ {
		pair := func(base, off, step int) (reg, reg) {
			x, y := p.value(), p.value()
			p.emit(op{name: "ldp", d: x, n: none, m: y, base: base, off: off, step: step, block: b})
			return x, y
		}
		var a [4]reg
		var z [10]reg
		for i := 0; i < 10; i += 2 {
			z[i], z[i+1] = pair(1, 160*b+16*i, 160*blocks)
		}
		a[0], a[1] = pair(0, 64*b, 64*blocks)
		a[2], a[3] = pair(0, 64*b+32, 64*blocks)
		a[0], a[2] = p.butterfly(b, a[0], a[2], z[0], z[0], 0, 1)
		a[1], a[3] = p.butterfly(b, a[1], a[3], z[0], z[0], 0, 1)
		a[0], a[1] = p.butterfly(b, a[0], a[1], z[0], z[0], 2, 3)
		a[2], a[3] = p.butterfly(b, a[2], a[3], z[1], z[1], 0, 1)
		for layer, kind := range []string{".2d", ".4s"} {
			for i := 0; i < 4; i += 2 {
				x, y := p.arith("trn1"+kind, b, a[i], a[i+1], -1), p.arith("trn2"+kind, b, a[i], a[i+1], -1)
				w := z[2+4*layer+i:]
				a[i], a[i+1] = p.butterfly(b, x, y, w[0], w[1], -1, -1)
			}
		}
		for i := range a { // to [0, q)
			k := p.arith("srshr", b, a[i], none, -1)
			p.emit(op{name: "mls", d: a[i], n: k, m: ^reg(0), lane: 0, block: b})
			c := p.arith("add", b, a[i], ^reg(1), -1)
			p.emit(op{name: "umin", d: p.pair[i%2], n: a[i], m: c, lane: -1, block: b})
			if i%2 == 1 {
				p.emit(op{name: "st2", d: none, n: p.pair[0], m: p.pair[1], block: b})
			}
		}
	}
	return p
}

// regs returns the values an instruction writes and reads.
func (o *op) regs() (w, r []reg) {
	switch o.name {
	case "ldp":
		w = []reg{o.d, o.m}
	case "mls":
		w, r = []reg{o.d}, []reg{o.d, o.n, o.m}
	default:
		w, r = []reg{o.d}, []reg{o.n, o.m}
	}
	keep := func(l []reg) (k []reg) {
		for _, x := range l {
			if x >= 0 && x != none && (len(k) == 0 || k[0] != x) {
				k = append(k, x)
			}
		}
		return k
	}
	return keep(w), keep(r)
}

// delay returns the cycles from the start of a to the start of b, which reads x.
func delay(a, b *op, x reg) int {
	if a.name == "ldr" || a.name == "ldp" {
		return 6
	}
	l, from, to := 2, unit[a.name] == 1, unit[b.name] == 1
	if from || a.name == "srshr" {
		l = 3
	}
	switch {
	case from && to:
		if b.name == "mls" && x == b.d {
			l-- // the accumulator is read one cycle later
		}
	case from: // results change between the multipliers and the other units slowly
		l += 2
	case to && a.name == "srshr":
		l += 2
	case to:
		l++
	}
	return l
}

func (p *program) analyse() {
	writer, readers := make([]int, p.values), make([][]int, p.values)
	for i := range writer {
		writer[i] = -1
	}
	add := func(from, to, lat int) {
		p.ops[to].deps = append(p.ops[to].deps, dep{from, lat})
		p.ops[from].used = append(p.ops[from].used, dep{to, lat})
	}
	for i := range p.ops {
		o := &p.ops[i]
		w, r := o.regs()
		for _, x := range r {
			add(writer[x], i, delay(&p.ops[writer[x]], o, x))
		}
		for _, x := range w {
			for _, j := range readers[x] {
				add(j, i, 0)
			}
			writer[x], readers[x] = i, nil
		}
		for _, x := range r {
			if writer[x] != i {
				readers[x] = append(readers[x], i)
			}
		}
	}
}

// ---------------------------------------------------------------- order

// order is a pipelined loop body: a permutation of the instructions, each
// belonging to the current iteration (stage 1) or to the next one (stage 0).
type order struct {
	seq   []int
	pos   []int
	stage []int
}

func (s *order) clone() *order {
	return &order{append([]int(nil), s.seq...), append([]int(nil), s.pos...), append([]int(nil), s.stage...)}
}

func (s *order) time(i int) int { return s.stage[i]*len(s.seq) + s.pos[i] }

type sim struct {
	p     *program
	units []int
	start [passes][]int
	use   [][4]int8
	w, r  [][]reg
	from  []int
	to    []int
	live  []int
}

func newSim(p *program) *sim {
	s := &sim{p: p, use: make([][4]int8, 4000), from: make([]int, p.values), to: make([]int, p.values), live: make([]int, len(p.ops)+1)}
	for i := range s.start {
		s.start[i] = make([]int, len(p.ops))
	}
	for i := range p.ops {
		w, r := p.ops[i].regs()
		s.w, s.r, s.units = append(s.w, w), append(s.r, r), append(s.units, unit[p.ops[i].name])
	}
	return s
}

const (
	window = 12 // modelled reordering; larger values gave slower code on the machine
	fetch  = 6  // instructions per cycle
)

// cycles models one complete run of the loop. wait is the time instructions spend waiting.
func (s *sim) cycles(o *order) (total, wait int) {
	clear(s.use)
	var ring [window]int
	n, floor := 0, 0
	for pass := 0; pass <= passes; pass++ {
		for _, i := range o.seq {
			it := pass - o.stage[i]
			if it < 0 || it >= passes {
				continue
			}
			floor = max(floor, ring[n%window])
			at := max(floor, n/fetch)
			begin := at
			for _, d := range s.p.ops[i].deps {
				at = max(at, s.start[it][d.op]+d.latency)
			}
			u := s.units[i]
			for {
				c := &s.use[at]
				if int(c[u]) < width[u] && (u != 1 || c[0] < 4) {
					c[u]++
					if u == 1 {
						c[0]++
					}
					break
				}
				at++
			}
			s.start[it][i] = at
			wait += at - begin
			ring[n%window] = at
			total = max(total, at)
			n++
		}
	}
	return total, wait
}

// lifetimes fills from and to, and returns the largest number of live values, or a large
// number if a value would overlap with itself in the next iteration, and by how much
// the available registers are exceeded, summed over all instructions.
func (s *sim) lifetimes(o *order) (most, excess int) {
	n := len(o.seq)
	for x := range s.from {
		s.from[x], s.to[x] = math.MaxInt, -1
	}
	for i := range s.p.ops {
		t := o.time(i)
		for _, x := range s.w[i] {
			s.from[x], s.to[x] = min(s.from[x], t), max(s.to[x], t)
		}
		for _, x := range s.r[i] {
			s.to[x] = max(s.to[x], t)
		}
	}
	clear(s.live)
	base := 0
	for x := range s.from {
		f, t := s.from[x], s.to[x] // occupied after instruction f and before t
		if t-f >= n {
			return 1000, 1000 * n
		}
		if s.p.paired(reg(x)) {
			continue
		}
		s.live[f%n]++
		s.live[t%n]--
		if f/n != t/n {
			base++
		}
	}
	for i := 0; i < n; i++ {
		base += s.live[i]
		most = max(most, base)
		excess += max(0, base-len(s.p.pool))
	}
	return most, excess
}

// first builds a plain order: iterations advance by about ii cycles.
func first(p *program, ii int) *order {
	n := len(p.ops)
	at := make([]int, n)
	use := make([][4]int, 4000)
	perBlock := ii / (p.ops[n-1].block + 1)
	for i := range p.ops {
		o := &p.ops[i]
		at[i] = o.block * perBlock
		for _, d := range o.deps {
			at[i] = max(at[i], at[d.op]+min(d.latency, 3))
		}
		u := unit[o.name]
		for use[at[i]][u] >= width[u] || u == 1 && use[at[i]][0] >= 4 {
			at[i]++
		}
		use[at[i]][u]++
		if u == 1 {
			use[at[i]][0]++
		}
	}
	for i := n - 1; i >= 0; i-- { // load late
		if unit[p.ops[i].name] == 2 {
			at[i] = math.MaxInt
			for _, d := range p.ops[i].used {
				at[i] = min(at[i], at[d.op]-d.latency)
			}
			at[i] = max(at[i], 0)
		}
	}
	s := &order{make([]int, n), make([]int, n), make([]int, n)}
	for i := range s.seq {
		s.seq[i] = i
		s.stage[i] = min(at[i]/ii, 1)
	}
	key := func(i int) int { return at[i] - s.stage[i]*ii }
	sort.SliceStable(s.seq, func(a, b int) bool { return key(s.seq[a]) < key(s.seq[b]) })
	for k, i := range s.seq {
		s.pos[i] = k
	}
	return s
}

func (s *order) valid(p *program, i int) bool {
	for _, d := range p.ops[i].deps {
		if s.time(d.op) >= s.time(i) {
			return false
		}
	}
	for _, d := range p.ops[i].used {
		if s.time(d.op) <= s.time(i) {
			return false
		}
	}
	return true
}

// move takes instruction i to position to and stage st.
func (s *order) move(i, to, st int) {
	k := s.pos[i]
	step := 1
	if to < k {
		step = -1
	}
	for ; k != to; k += step {
		s.seq[k] = s.seq[k+step]
		s.pos[s.seq[k]] = k
	}
	s.seq[to], s.pos[i], s.stage[i] = i, to, st
}

func anneal(p *program, seed uint64, ii, steps int) (*order, float64, int) {
	rng, m := rand.New(rand.NewPCG(seed, 1)), newSim(p)
	n := len(p.ops)
	score := func(o *order) float64 {
		most, excess := m.lifetimes(o)
		c, wait := m.cycles(o)
		return float64(c) + float64(wait)/float64(16*n) + 2*float64(max(most-len(p.pool), 0)) + 0.3*float64(excess)
	}
	cur := first(p, ii)
	val := score(cur)
	best, bestVal := cur.clone(), val
	for k := 0; k < steps; k++ {
		temp := 4 * math.Pow(0.02, float64(k)/float64(steps))
		i := rng.IntN(n)
		span := []int{4, 16, 64, n}[rng.IntN(4)]
		t := cur.time(i) + rng.IntN(2*span+1) - span
		if t < 0 || t >= 2*n {
			continue
		}
		to, st := t%n, t/n
		oldPos, oldStage := cur.pos[i], cur.stage[i]
		cur.move(i, to, st)
		if cur.valid(p, i) {
			if v := score(cur); v <= val || rng.Float64() < math.Exp((val-v)/temp) {
				val = v
				if v < bestVal {
					best, bestVal = cur.clone(), v
				}
				continue
			}
		}
		cur.move(i, oldPos, oldStage)
	}
	live, _ := m.lifetimes(best)
	return best, bestVal, live
}

// allocate assigns registers to the circular lifetimes, or returns nil. It cuts the circle at a
// place with few live values, gives those a register, and sweeps over the others, preferring the
// register that is needed again soonest.
func allocate(p *program, o *order) []int {
	m, n, colours := newSim(p), len(o.seq), len(p.pool)
	if most, _ := m.lifetimes(o); most > colours {
		return nil
	}
	cuts, live := make([]int, n), make([]int, n)
	for c := range cuts {
		cuts[c] = c
		for x := range m.from {
			if !p.paired(reg(x)) && (m.to[x]-c+2*n)%n < (m.from[x]-c+2*n)%n {
				live[c]++
			}
		}
	}
	sort.SliceStable(cuts, func(a, b int) bool { return live[cuts[a]] < live[cuts[b]] })
	rng := rand.New(rand.NewPCG(1, 1))
	out, until, reserved := make([]int, p.values), make([]int, colours), make([]int, colours)
search:
	for try := 0; try < 60000; try++ {
		cut := cuts[min(rng.IntN(n), rng.IntN(n))]
		span := func(x int) (int, int) { return (m.from[x] - cut + 2*n) % n, (m.to[x] - cut + 2*n) % n }
		for c := range reserved {
			until[c], reserved[c] = -1, 2*n
		}
		var rest []int
		c := 0
		for x := range out {
			if p.paired(reg(x)) {
				continue
			}
			if f, t := span(x); t < f {
				out[x], until[c], reserved[c] = c, t, f
				c++
			} else {
				rest = append(rest, x)
			}
		}
		sort.Slice(rest, func(a, b int) bool {
			f, _ := span(rest[a])
			g, _ := span(rest[b])
			return f < g
		})
		for _, x := range rest {
			f, t := span(x)
			pick := -1
			for c := range colours {
				if until[c] <= f && reserved[c] >= t && (pick < 0 || reserved[c] < reserved[pick] && rng.IntN(8) > 0) {
					pick = c
				}
			}
			if pick < 0 {
				continue search
			}
			out[x], until[pick] = pick, t
		}
		for x := range out {
			if p.paired(reg(x)) {
				out[x] = 30 + x - int(p.pair[0])
			} else {
				out[x] = p.pool[out[x]]
			}
		}
		return out
	}
	return nil
}

func optimise(what string, p *program, ii, steps, seeds int) (*order, []int) {
	p.analyse()
	type result struct {
		o    *order
		v    float64
		live int
	}
	res := make([]result, seeds)
	var wg sync.WaitGroup
	slots := make(chan bool, max(1, runtime.NumCPU()/2))
	for i := range res {
		wg.Go(func() {
			slots <- true
			o, v, live := anneal(p, uint64(i+1), ii+i%6, steps)
			res[i] = result{o, v, live}
			<-slots
		})
	}
	wg.Wait()
	sort.SliceStable(res, func(a, b int) bool { return res[a].v < res[b].v })
	for _, r := range res {
		if regs := allocate(p, r.o); regs != nil {
			c, _ := newSim(p).cycles(r.o)
			fmt.Fprintf(os.Stderr, "%s: %d instructions, %d modelled cycles for %d iterations, %d live values\n", what, len(p.ops), c, passes, r.live)
			return r.o, regs
		}
	}
	for _, r := range res {
		fmt.Fprintln(os.Stderr, r.v, r.live)
	}
	log.Fatal(what, ": no allocation found")
	return nil, nil
}

// ---------------------------------------------------------------- output

func encode(o *op, regs []int, shift int) string {
	num := func(r reg) uint32 {
		if r < 0 {
			return uint32(^r)
		}
		return uint32(regs[r])
	}
	var w uint32
	var text string
	off := o.off + shift*o.step
	switch o.name {
	case "ldr", "str":
		v := o.d
		w = 0x3dc00000
		if o.name == "str" {
			v, w = o.n, 0x3d800000
		}
		if off < 0 {
			w = w&^0x01000000 | uint32(off&0x1ff)<<12
		} else {
			w |= uint32(off/16) << 10
		}
		w |= uint32(o.base)<<5 | num(v)
		text = fmt.Sprintf("%s q%d, [x%d, #%d]", o.name, num(v), o.base, off)
	case "ldp", "stp":
		v := o.d
		w = 0xad400000
		if o.name == "stp" {
			v, w = o.n, 0xad000000
		}
		if off < -1024 || off > 1008 {
			log.Fatal("offset out of range")
		}
		w |= uint32(off/16&0x7f)<<15 | num(o.m)<<10 | uint32(o.base)<<5 | num(v)
		text = fmt.Sprintf("%s q%d, q%d, [x%d, #%d]", o.name, num(v), num(o.m), o.base, off)
	case "st2":
		w = 0x4c9f8800 | 3<<5 | num(o.n)
		if num(o.m) != num(o.n)+1 {
			log.Fatal("st2 needs successive registers")
		}
		text = fmt.Sprintf("st2 {v%d.4s, v%d.4s}, [x3], #32", num(o.n), num(o.m))
	case "srshr":
		w = 0x4f002400 | (64-23)<<16 | num(o.n)<<5 | num(o.d)
		text = fmt.Sprintf("srshr v%d.4s, v%d.4s, #23", num(o.d), num(o.n))
	default:
		kind := ".4s"
		code := map[string]uint32{"mul": 0x4ea09c00, "sqrdmulh": 0x6ea0b400, "add": 0x4ea08400, "sub": 0x6ea08400, "umin": 0x6ea06c00,
			"zip1": 0x4e803800, "zip2": 0x4e807800, "trn1.4s": 0x4e802800, "trn2.4s": 0x4e806800, "trn1.2d": 0x4ec02800, "trn2.2d": 0x4ec06800}[o.name]
		second := fmt.Sprintf("v%d.4s", num(o.m))
		if o.lane >= 0 {
			code = map[string]uint32{"mul": 0x4f808000, "sqrdmulh": 0x4f80d000, "mls": 0x6f804000}[o.name] | uint32(o.lane&1)<<21 | uint32(o.lane>>1)<<11
			second = fmt.Sprintf("v%d.s[%d]", num(o.m), o.lane)
		}
		if strings.HasSuffix(o.name, ".2d") {
			kind, second = ".2d", fmt.Sprintf("v%d.2d", num(o.m))
		}
		if code == 0 {
			log.Fatal("no encoding for ", o.name)
		}
		w = code | num(o.m)<<16 | num(o.n)<<5 | num(o.d)
		text = fmt.Sprintf("%s v%d%s, v%d%s, %s", strings.TrimSuffix(strings.TrimSuffix(o.name, ".4s"), ".2d"), num(o.d), kind, num(o.n), kind, second)
	}
	return fmt.Sprintf("\tWORD $0x%08x // %s\n", w, text)
}

// code returns the instructions of one stage, or of both for stage -1. The base registers
// already point to the next iteration.
func code(p *program, o *order, regs []int, stage int) string {
	var b strings.Builder
	for _, i := range o.seq {
		if stage < 0 || o.stage[i] == stage {
			b.WriteString(encode(&p.ops[i], regs, -o.stage[i]))
		}
	}
	return b.String()
}

func table(name string, v []int64) string {
	var b strings.Builder
	for i := 0; i < len(v); i += 2 {
		fmt.Fprintf(&b, "DATA %s<>+%d(SB)/8, $0x%016x\n", name, 4*i, uint64(uint32(v[i]))|uint64(v[i+1])<<32)
	}
	fmt.Fprintf(&b, "GLOBL %s<>(SB), RODATA|NOPTR, $%d\n", name, 4*len(v))
	return b.String()
}

func main() {
	log.SetFlags(0)
	steps := flag.Int("steps", 1500000, "annealing steps per start")
	seeds := flag.Int("seeds", 6, "starts")
	flag.Parse()
	out := name + "_arm64.s"
	if flag.NArg() > 0 {
		out = flag.Arg(0)
	}
	head, tail := headLoop(), tailLoop()
	ho, hr := optimise("layers 0-3", head, 48, *steps, *seeds)
	to, tr := optimise("layers 4-7", tail, 17*blocks, *steps, *seeds)
	th, tt := tables()
	var b strings.Builder
	w := func(format string, a ...any) { fmt.Fprintf(&b, format, a...) }
	w("// Code generated by csrc/gen.go. DO NOT EDIT.\n\n#include \"textflag.h\"\n\n")
	w("// q, then for k = 1..15 the factor 1753^BitRev8(k) mod+- q and round(factor * 2^31 / q)\n%s\n", table("nttHead", th))
	w("// per block of 16 coefficients: factors of layers 4 and 5 as above, then 4 factors\n// and their 4 companions for each pair of vectors in layers 6 and 7\n%s\n", table("nttTail", tt))
	w("// func %s(f *ringElement)\nTEXT ·%s(SB), NOSPLIT, $0-8\n", name, name)
	w("\tMOVD f+0(FP), R0\n\tMOVD $nttHead<>(SB), R1\n\tVLD1.P 64(R1), [V0.S4, V1.S4, V2.S4, V3.S4]\n\tVLD1 (R1), [V4.S4, V5.S4, V6.S4, V7.S4]\n")
	w("\n\t// layers 0-3, start of the first four columns\n%s\tADD $16, R0\n\tMOVD $%d, R2\n\tPCALIGN $32\nhead:\n", code(head, ho, hr, 0), passes-1)
	w("%s\tADD $16, R0\n\tSUBS $1, R2\n\tBNE head\n", code(head, ho, hr, -1))
	w("\n\t// end of the last four columns\n%s", code(head, ho, hr, 1))
	w("\n\t// layers 4-7, start of the first %d coefficients\n\tSUB $64, R0\n\tMOVD $nttTail<>(SB), R1\n\tMOVD R0, R3\n\tVDUP V0.S[0], V1.S4\n%s", 16*blocks, code(tail, to, tr, 0))
	step := fmt.Sprintf("\tADD $%d, R0\n\tADD $%d, R1\n", 64*blocks, 160*blocks)
	w("%s\tMOVD $%d, R2\n\tPCALIGN $32\ntail:\n", step, passes-1)
	w("%s%s\tSUBS $1, R2\n\tBNE tail\n", code(tail, to, tr, -1), step)
	w("\n\t// end of the last %d coefficients\n%s\tRET\n", 16*blocks, code(tail, to, tr, 1))
	if err := os.WriteFile(filepath.Clean(out), []byte(b.String()), 0o644); err != nil {
		log.Fatal(err)
	}
}
