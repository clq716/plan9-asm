//go:build ignore

// Scheduler for straight-line and software-pipelined NEON loops, after
// corpus/internalnttavx2/gmsm/arm64/gmsm_mldsa/csrc/gen.go (copy of
// corpus/internalnttavx2/gmsm/arm64/gmsm_mlkem/csrc/sched.go for 32-bit values).
//
// A loop body is written with named values instead of registers. In a pipelined
// loop every pass finishes iteration i (stage 1) while it starts iteration i+1
// (stage 0). Simulated annealing (always with the same result) orders the
// instructions against a model of the Kunpeng 920B: 4 vector operations per
// cycle, 2 of them multiplications, 2 loads, 1 store, measured latencies and a
// small reordering window. Then registers are assigned. clang encodes the result.
package main

import (
	"debug/elf"
	"encoding/binary"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"
)

const (
	unitV, unitM, unitL, unitS = 0, 1, 2, 3 // simple, multiplication, load, store

	window = 24 // modelled reordering
	fetch  = 6  // instructions per cycle
)

var width = [4]int{4, 2, 2, 1}

type op struct {
	text       string // {x} stands for the register number of x, #] for the offset
	w, r       []int
	acc        int // the value that is updated, or -1
	unit       int
	off, step  int // offset and its change per iteration
	block      int
	deps, used []dep
}

type dep struct{ op, latency int }

type program struct {
	ops    []op
	names  map[string]int
	pool   []int       // available registers
	fixed  map[int]int // values with a given register
	low    map[int]bool
	passes int // iterations; 1 means no pipelining
	block  int
}

func newProgram(passes, firstReg, lastReg int) *program {
	p := &program{names: map[string]int{}, fixed: map[int]int{}, low: map[int]bool{}, passes: passes}
	for r := firstReg; r <= lastReg; r++ {
		p.pool = append(p.pool, r)
	}
	return p
}

func (p *program) value(name string) int {
	if _, ok := p.names[name]; !ok {
		p.names[name] = len(p.names)
	}
	return p.names[name]
}

// fix gives a value a register outside the pool.
func (p *program) fix(name string, reg int) string { p.fixed[p.value(name)] = reg; return name }

var operand = regexp.MustCompile(`\{(\w+)\}`)

// op appends an instruction. The first dst operands are written, acc says that
// the first one is read, too. An operand v{x}.h[n] restricts x to V0-V15.
func (p *program) op(dst int, acc bool, off, step int, text string, a ...any) {
	o := op{text: fmt.Sprintf(text, a...), acc: -1, off: off, step: step, block: p.block}
	for i, m := range operand.FindAllStringSubmatch(o.text, -1) {
		x := p.value(m[1])
		if i < dst {
			o.w = append(o.w, x)
		}
		if i >= dst || acc {
			if !slices.Contains(o.r, x) {
				o.r = append(o.r, x)
			}
		}
		if i == 0 && acc {
			o.acc = x
		}
		if strings.Contains(o.text, m[0]+".h[") {
			p.low[x] = true
		}
	}
	switch name, _, _ := strings.Cut(o.text, " "); name {
	case "ldr", "ldp":
		o.unit = unitL
	case "str", "stp", "st2":
		o.unit = unitS
	case "mul", "mla", "mls", "sqrdmulh", "sqdmulh", "sqrdmlah":
		o.unit = unitM
	}
	p.ops = append(p.ops, o)
}

// memory makes the last instruction write or read the given 16-byte blocks of memory,
// so that loads follow the stores they depend on.
func (p *program) memory(write bool, blocks ...int) {
	o := &p.ops[len(p.ops)-1]
	for _, b := range blocks {
		x := p.value(fmt.Sprint("memory", b))
		p.fixed[x] = -1
		if write {
			o.w = append(o.w, x)
		} else {
			o.r = append(o.r, x)
		}
	}
}

// delay returns the cycles from the start of a to the start of b, which reads x.
func delay(a, b *op, x int) int {
	if a.unit == unitL || a.unit == unitS {
		return 6
	}
	l, from, to := 2, a.unit == unitM, b.unit == unitM
	if from || strings.HasPrefix(a.text, "srshr") {
		l = 3
	}
	switch {
	case from && to:
		if x == b.acc {
			l-- // the accumulator is read one cycle later
		}
	case from: // results change between the multipliers and the other units slowly
		l += 2
	case to && strings.Contains(a.text, "shr"):
		l += 2
	case to:
		l++
	}
	return l
}

func (p *program) analyse() {
	writer, readers := make([]int, len(p.names)), make([][]int, len(p.names))
	for i := range writer {
		writer[i] = -1
	}
	add := func(from, to, lat int) {
		p.ops[to].deps = append(p.ops[to].deps, dep{from, lat})
		p.ops[from].used = append(p.ops[from].used, dep{to, lat})
	}
	for i := range p.ops {
		o := &p.ops[i]
		for _, x := range o.r {
			if writer[x] >= 0 {
				add(writer[x], i, delay(&p.ops[writer[x]], o, x))
			}
		}
		for _, x := range o.w {
			for _, j := range readers[x] {
				add(j, i, 0)
			}
			writer[x], readers[x] = i, nil
		}
		for _, x := range o.r {
			if writer[x] != i {
				readers[x] = append(readers[x], i)
			}
		}
	}
}

// order is a loop body: a permutation of the instructions, each belonging to
// the current iteration (stage 1) or to the next one (stage 0).
type order struct{ seq, pos, stage []int }

func (s *order) clone() *order {
	return &order{slices.Clone(s.seq), slices.Clone(s.pos), slices.Clone(s.stage)}
}

func (s *order) time(i int) int { return s.stage[i]*len(s.seq) + s.pos[i] }

type sim struct {
	p     *program
	start [][]int
	use   [][4]int8
	from  []int
	to    []int
	live  []int
}

func newSim(p *program) *sim {
	s := &sim{p: p, use: make([][4]int8, 4000), from: make([]int, len(p.names)), to: make([]int, len(p.names)), live: make([]int, len(p.ops)+1)}
	for range p.passes {
		s.start = append(s.start, make([]int, len(p.ops)))
	}
	return s
}

// cycles models one complete run of the loop. wait is the time instructions spend waiting.
func (s *sim) cycles(o *order) (total, wait int) {
	clear(s.use)
	var ring [window]int
	n, floor := 0, 0
	for pass := 0; pass <= s.p.passes; pass++ {
		for _, i := range o.seq {
			it := pass - o.stage[i]
			if it < 0 || it >= s.p.passes {
				continue
			}
			floor = max(floor, ring[n%window])
			at := max(floor, n/fetch)
			begin := at
			for _, d := range s.p.ops[i].deps {
				at = max(at, s.start[it][d.op]+d.latency)
			}
			u := s.p.ops[i].unit
			for {
				c := &s.use[at]
				if int(c[u]) < width[u] && (u != unitM || c[unitV] < 4) {
					c[u]++
					if u == unitM {
						c[unitV]++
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
// the available registers but one are exceeded, summed over all instructions.
func (s *sim) lifetimes(o *order) (most, excess int) {
	n := len(o.seq)
	for x := range s.from {
		s.from[x], s.to[x] = math.MaxInt, -1
	}
	for i := range s.p.ops {
		t := o.time(i)
		for _, x := range s.p.ops[i].w {
			s.from[x], s.to[x] = min(s.from[x], t), max(s.to[x], t)
		}
		for _, x := range s.p.ops[i].r {
			s.to[x] = max(s.to[x], t)
		}
	}
	clear(s.live)
	base := 0
	for x := range s.from {
		if s.p.fixed[x] < 0 {
			continue
		}
		f, t := s.from[x], s.to[x] // occupied after instruction f and before t
		if t-f >= n {
			return 1000, 1000 * n
		}
		if _, ok := s.p.fixed[x]; ok {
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
		excess += max(0, base-len(s.p.pool)+1)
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
		for use[at[i]][o.unit] >= width[o.unit] || o.unit == unitM && use[at[i]][unitV] >= 4 {
			at[i]++
		}
		use[at[i]][o.unit]++
		if o.unit == unitM {
			use[at[i]][unitV]++
		}
	}
	for i := n - 1; i >= 0; i-- { // load late
		if p.ops[i].unit == unitL {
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
		if p.passes > 1 {
			s.stage[i] = min(at[i]/ii, 1)
		}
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
	stages := min(p.passes, 2)
	score := func(o *order) float64 {
		most, excess := m.lifetimes(o)
		c, wait := m.cycles(o)
		return float64(c) + float64(wait)/float64(4*p.passes*n) + 2*float64(max(most-len(p.pool)+1, 0)) + 0.3*float64(excess)
	}
	cur := first(p, ii)
	val := score(cur)
	best, bestVal := cur.clone(), val
	for k := 0; k < steps; k++ {
		temp := 4 * math.Pow(0.02, float64(k)/float64(steps))
		i := rng.IntN(n)
		span := []int{4, 16, 64, n}[rng.IntN(4)]
		t := cur.time(i) + rng.IntN(2*span+1) - span
		if t < 0 || t >= stages*n {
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
	isFixed := func(x int) bool { _, ok := p.fixed[x]; return ok }
	cuts, live := make([]int, n), make([]int, n)
	for c := range cuts {
		cuts[c] = c
		for x := range m.from {
			if !isFixed(x) && (m.to[x]-c+2*n)%n < (m.from[x]-c+2*n)%n {
				live[c]++
			}
		}
	}
	sort.SliceStable(cuts, func(a, b int) bool { return live[cuts[a]] < live[cuts[b]] })
	rng := rand.New(rand.NewPCG(1, 1))
	out, until, reserved := make([]int, len(m.from)), make([]int, colours), make([]int, colours)
search:
	for try := 0; try < 60000; try++ {
		cut := cuts[min(rng.IntN(n), rng.IntN(n))]
		span := func(x int) (int, int) { return (m.from[x] - cut + 2*n) % n, (m.to[x] - cut + 2*n) % n }
		for c := range reserved {
			until[c], reserved[c] = -1, 2*n
		}
		var rest []int
		perm := rng.Perm(colours)
		for x := range out {
			if isFixed(x) {
				continue
			}
			if f, t := span(x); t < f {
				k := 0
				for k < len(perm) && p.low[x] && p.pool[perm[k]] > 15 {
					k++
				}
				if k == len(perm) {
					continue search
				}
				c := perm[k]
				perm = slices.Delete(perm, k, k+1)
				out[x], until[c], reserved[c] = c, t, f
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
				if p.low[x] && p.pool[c] > 15 {
					continue
				}
				if until[c] <= f && reserved[c] >= t && (pick < 0 || reserved[c] < reserved[pick] && rng.IntN(8) > 0 || !p.low[x] && p.pool[pick] < 16 && p.pool[c] > 15 && rng.IntN(2) > 0) {
					pick = c
				}
			}
			if pick < 0 {
				continue search
			}
			out[x], until[pick] = pick, t
		}
		for x := range out {
			if r, ok := p.fixed[x]; ok {
				out[x] = r
			} else {
				out[x] = p.pool[out[x]]
			}
		}
		return out
	}
	return nil
}

type result struct {
	p    *program
	o    *order
	regs []int
	v    float64
	live int
}

func optimise(what string, p *program, ii, steps, seeds int) *result {
	p.analyse()
	res := make([]result, seeds)
	var wg sync.WaitGroup
	slots := make(chan bool, max(1, runtime.NumCPU()/2))
	for i := range res {
		wg.Go(func() {
			slots <- true
			o, v, live := anneal(p, uint64(i+1), ii+i%6, steps)
			res[i] = result{p, o, nil, v, live}
			<-slots
		})
	}
	wg.Wait()
	sort.SliceStable(res, func(a, b int) bool { return res[a].v < res[b].v })
	for _, r := range res {
		if r.regs = allocate(p, r.o); r.regs != nil {
			c, _ := newSim(p).cycles(r.o)
			fmt.Fprintf(os.Stderr, "%s: %d instructions, %d modelled cycles for %d iterations, %d live values\n", what, len(p.ops), c, p.passes, r.live)
			return &r
		}
	}
	for _, r := range res {
		fmt.Fprintln(os.Stderr, r.v, r.live)
	}
	log.Fatal(what, ": no allocation found")
	return nil
}

// code returns the instructions of one stage, or of both for stage -1. The base registers
// already point to the next iteration.
func (r *result) code(stage int) string {
	var lines []string
	for _, i := range r.o.seq {
		if stage < 0 || r.o.stage[i] == stage {
			o := &r.p.ops[i]
			t := operand.ReplaceAllStringFunc(o.text, func(s string) string { return fmt.Sprint(r.regs[r.p.names[s[1:len(s)-1]]]) })
			lines = append(lines, strings.Replace(t, "#]", fmt.Sprintf("#%d]", o.off-r.o.stage[i]*o.step), 1))
		}
	}
	return encode(lines)
}

// encode turns GNU syntax into WORD directives.
func encode(lines []string) string {
	dir, err := os.MkdirTemp("", "gen")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)
	src, obj := filepath.Join(dir, "x.s"), filepath.Join(dir, "x.o")
	if err := os.WriteFile(src, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		log.Fatal(err)
	}
	if out, err := exec.Command("clang", "--target=aarch64-linux-gnu", "-march=armv8.1-a", "-c", "-o", obj, src).CombinedOutput(); err != nil {
		log.Fatal(string(out), err)
	}
	f, err := elf.Open(obj)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	b, err := f.Section(".text").Data()
	if err != nil || len(b) != 4*len(lines) {
		log.Fatal("unexpected object file ", err)
	}
	var s strings.Builder
	for i, l := range lines {
		fmt.Fprintf(&s, "\tWORD $0x%08x // %s\n", binary.LittleEndian.Uint32(b[4*i:]), l)
	}
	return s.String()
}

// table returns DATA directives for 32-bit values.
func table(name string, v []uint32) string {
	var b strings.Builder
	for i := 0; i < len(v); i += 2 {
		fmt.Fprintf(&b, "DATA %s<>+%d(SB)/8, $0x%016x\n", name, 4*i, uint64(v[i])|uint64(v[i+1])<<32)
	}
	fmt.Fprintf(&b, "GLOBL %s<>(SB), RODATA|NOPTR, $%d\n", name, 4*len(v))
	return b.String()
}

// pipelined writes a loop of r.p.passes iterations; the registers in step advance by
// the given number of bytes per iteration, counter is free.
func (r *result) pipelined(label, counter string, step ...any) string {
	var adv, b strings.Builder
	for i := 0; i < len(step); i += 2 {
		fmt.Fprintf(&adv, "\tADD $%d, %s\n", step[i+1], step[i])
	}
	fmt.Fprintf(&b, "\t// start of the first iteration\n%s%s\tMOVD $%d, %s\n\tPCALIGN $32\n%s:\n", r.code(0), adv.String(), r.p.passes-1, counter, label)
	fmt.Fprintf(&b, "%s%s\tSUBS $1, %s\n\tBNE %s\n\t// end of the last iteration\n%s", r.code(-1), adv.String(), counter, label, r.code(1))
	return b.String()
}
