package huff0

import (
	"encoding/binary"
	"fmt"
	"math"
	"math/bits"
	"math/rand/v2"
	"reflect"
	"testing"
	"unsafe"

	upstream "plan9asm/amd64_arm64_opt/decompress4x_4b_main_loop/linux_psiphon_tunnel_core/upstream"
	"plan9asm/amd64_arm64_opt/internal/check"
)

type optFn = func(ctx *decompress4xContext)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialDecompress4x_4b_main_loop_arm64)},
	{Name: "opt", Fn: decompress4x_4b_main_loop_arm64},
}

const (
	nSyms  = 14 // symbols of every stream in one iteration
	maxLog = 4  // longest code
	room   = 16 // an iteration starts only if this many bytes are left before limit
)

// code is a complete prefix code as a huff0 table: the longest codes come first.
type code struct {
	log  int
	tbl  []dEntrySingle
	sym  []byte
	bits []uint16
	len  []int
}

func newCode(k, log int, sym []byte, lens []int) *code {
	c := &code{log: log, tbl: check.Place[dEntrySingle](k, 1<<log)}
	at := 0
	for l := log; l > 0; l-- {
		for i, n := range lens {
			if n != l {
				continue
			}
			c.sym, c.len = append(c.sym, sym[i]), append(c.len, l)
			c.bits = append(c.bits, uint16(at>>(log-l)))
			for j := 0; j < 1<<(log-l); j++ {
				c.tbl[at] = dEntrySingle{entry: uint16(sym[i])<<8 | uint16(l)}
				at++
			}
		}
	}
	if at != 1<<log {
		panic("incomplete code")
	}
	return c
}

// splitCode has n symbols, made by splitting random leaves; skew prefers the newest leaf, which gives long codes.
func splitCode(rng *rand.Rand, k, log, n int, skew bool) *code {
	lens := []int{0}
	for len(lens) < n || lens[0] == 0 {
		i := rng.IntN(len(lens))
		if skew && rng.IntN(4) != 0 {
			i = len(lens) - 1
		}
		for lens[i] == log {
			i = (i + 1) % len(lens)
		}
		lens[i]++
		lens = append(lens, lens[i])
	}
	top := 0
	for _, l := range lens {
		top = max(top, l)
	}
	sym := make([]byte, len(lens))
	for i, p := range rng.Perm(256)[:len(lens)] {
		sym[i] = byte(p)
	}
	return newCode(k, top, sym, lens)
}

// freqCode is a code for symbols with the given frequencies, close to the optimal one.
func freqCode(log int, freq []float64) *code {
	sum := 0.0
	for _, f := range freq {
		sum += f
	}
	lens, sym, left := make([]int, len(freq)), make([]byte, len(freq)), 1<<log
	for i, f := range freq {
		lens[i] = min(log, max(1, int(math.Ceil(math.Log2(sum/f)))))
		sym[i] = byte(i * 167)
		left -= 1 << (log - lens[i])
	}
	for left != 0 {
		best, gain := -1, 0.0
		for i, l := range lens {
			if step := 1 << (log - l); left > 0 && l > 1 && step <= left {
				if g := freq[i] / float64(step); best < 0 || g > gain {
					best, gain = i, g
				}
			} else if left < 0 && l < log {
				if g := float64(step) / freq[i]; best < 0 || g > gain {
					best, gain = i, g
				}
			}
		}
		if left > 0 {
			left -= 1 << (log - lens[best])
			lens[best]--
		} else {
			lens[best]++
			left += 1 << (log - lens[best])
		}
	}
	return newCode(1, log, sym, lens)
}

// encode writes the symbols as huff0 does: backwards, with a marker bit on top.
func (c *code) encode(ids []int) []byte {
	n := 1
	for _, id := range ids {
		n += c.len[id]
	}
	in := make([]byte, (n+7)/8)
	at := n - 1
	in[at/8] |= 1 << (at % 8)
	for _, id := range ids {
		at -= c.len[id]
		v := uint32(c.bits[id]) << (at % 8)
		for i := at / 8; v != 0; i++ {
			in[i] |= byte(v)
			v >>= 8
		}
	}
	return in
}

// draw returns n symbols: wide 0 as often as the lengths suggest, 1 all equally likely, 2 only the longest codes, 3 only the shortest.
func (c *code) draw(rng *rand.Rand, n, wide int) []int {
	ids := make([]int, n)
	for i := range ids {
		switch wide {
		case 0:
			t := rng.IntN(1 << c.log)
			for id := range c.sym {
				if t -= 1 << (c.log - c.len[id]); t < 0 {
					ids[i] = id
					break
				}
			}
		case 1:
			ids[i] = rng.IntN(len(c.sym))
		case 3:
			ids[i] = len(c.sym) - 1
		}
	}
	return ids
}

// job is one call: four streams behind each other in src after gap bytes, as Decompress4X passes them.
type job struct {
	c      *code
	src    []byte
	start  [5]int
	off    [4]int
	used   [4]uint8
	every  int
	limit  int
	outLen int
}

func (j *job) pack(k, gap int, streams [4][]byte) {
	n := gap
	for s, in := range streams {
		j.start[s] = n
		n += len(in)
	}
	j.start[4] = n
	j.src = check.Place[byte](k, n)
	for s, in := range streams {
		copy(j.src[j.start[s]:], in)
		last := bits.Len8(in[len(in)-1])
		j.off[s], j.used[s] = len(in)-8, uint8(9-last)
		if j.used[s] == 8 { // prepareForAsm
			j.off[s], j.used[s] = j.off[s]-1, 0
		}
	}
}

// size sets the output arguments for n symbols in total.
func (j *job) size(n int) {
	j.every = (n + 3) / 4
	j.limit = j.every - nSyms - 2
	j.outLen = n
}

func (j *job) streams(rng *rand.Rand, k, n, wide int) {
	var in [4][]byte
	j.size(n)
	for s := range in {
		m := min(j.every, n-s*j.every)
		for in[s] = j.c.encode(j.c.draw(rng, m, wide)); len(in[s]) < 9; m += 10 {
			in[s] = j.c.encode(j.c.draw(rng, m, wide))
		}
	}
	j.pack(k, 6, in)
}

type result struct {
	decoded int
	ip      [4]int
	bits    [4]uint64
	used    [4]uint8
}

// ref is the loop on slices: an iteration needs room bytes before limit and, for every stream,
// eight unread bytes in src.
func (j *job) ref(out []byte) (r result) {
	for s := range r.ip {
		r.ip[s] = j.start[s] + j.off[s]
		r.used[s] = j.used[s]
		r.bits[s] = binary.LittleEndian.Uint64(j.src[r.ip[s]:])<<j.used[s] | 1<<j.used[s]
	}
	for n := 0; j.limit-n >= room && min(r.ip[0], r.ip[1], r.ip[2], r.ip[3]) >= 8; n += nSyms {
		for s := range r.ip {
			w := binary.LittleEndian.Uint64(j.src[r.ip[s]:]) << r.used[s]
			for i := range nSyms {
				e := j.c.tbl[w>>(64-j.c.log)].entry
				out[s*j.every+n+i] = byte(e >> 8)
				w <<= e & 63
				r.used[s] += uint8(e)
			}
			r.ip[s] -= int(r.used[s] / 8)
			r.used[s] %= 8
			r.bits[s] = (binary.LittleEndian.Uint64(j.src[r.ip[s]:]) | 1) << r.used[s]
		}
		r.decoded = 4 * (n + nSyms)
	}
	return r
}

func (j *job) context(br *[4]bitReaderShifted, out []byte) decompress4xContext {
	ctx := decompress4xContext{pbr: br, peekBits: uint8(64 - j.c.log), out: &out[0], dstEvery: j.every, tbl: &j.c.tbl[0], decoded: -5, ilowest: &j.src[0]}
	ctx.limit = (*byte)(unsafe.Add(unsafe.Pointer(&out[0]), j.limit))
	for s := range br {
		in := j.src[j.start[s]:j.start[s+1]]
		br[s] = bitReaderShifted{in: in, off: uint(j.off[s]), value: binary.LittleEndian.Uint64(in[j.off[s]:]) << j.used[s], bitsRead: j.used[s]}
		ctx.ip[s] = &in[j.off[s]]
	}
	return ctx
}

func (j *job) run(t *testing.T, rec *check.Recorder, im check.Impl[optFn], group string, k int) {
	t.Helper()
	want := check.Buf[byte](j.outLen)
	out := check.Place[byte](k, j.outLen)
	r := j.ref(want)
	br := check.New[[4]bitReaderShifted](k)
	ctx := check.New[decompress4xContext](k + 1)
	*ctx = j.context(br, out)
	was, old := *ctx, *br
	c := rec.Case(im.Name, group, j.c.tbl, j.src, j.start[:], j.off[:], j.used[:], j.every, j.limit, j.outLen)
	im.Fn(ctx)
	if ctx.decoded != r.decoded {
		t.Fatalf("%s %s %d: decoded %d, want %d", im.Name, group, k, ctx.decoded, r.decoded)
	}
	if d := check.Diff(out, want); d != "" {
		t.Fatalf("%s %s %d: output %s", im.Name, group, k, d)
	}
	for s := range br {
		if got, want := int(br[s].off)+j.start[s], r.ip[s]; got != want || br[s].value != r.bits[s] {
			t.Fatalf("%s %s %d: reader %d is at %d with %#x, want %d with %#x", im.Name, group, k, s, got, br[s].value, want, r.bits[s])
		}
		if &br[s].in[0] != &old[s].in[0] || len(br[s].in) != len(old[s].in) || br[s].bitsRead != old[s].bitsRead {
			t.Fatalf("%s %s %d: another field of reader %d changed", im.Name, group, k, s)
		}
	}
	var state []int64
	for s := range br {
		state = append(state, int64(br[s].off), int64(br[s].value))
	}
	c.Out(ctx.decoded, out, state, j.pointers(ctx, out))
	was.decoded = ctx.decoded
	if f := reflect.ValueOf(ctx).Elem().FieldByName("inner"); f.IsValid() { // this version uses the context as working space
		was = *ctx
		was.pbr, was.peekBits, was.out, was.dstEvery, was.tbl, was.limit, was.ilowest = br, uint8(64-j.c.log), &out[0], j.every, &j.c.tbl[0], ctx.limit, &j.src[0]
	}
	if *ctx != was {
		t.Fatalf("%s %s %d: the context changed", im.Name, group, k)
	}
}

// pointers lists the pointers of the context relative to what they point into.
func (j *job) pointers(ctx *decompress4xContext, out []byte) (p []int64) {
	src, dst := uintptr(unsafe.Pointer(&j.src[0])), uintptr(unsafe.Pointer(&out[0]))
	for s := range ctx.ip {
		p = append(p, int64(uintptr(unsafe.Pointer(ctx.ip[s]))-src))
	}
	p = append(p, int64(uintptr(unsafe.Pointer(ctx.limit))-dst))
	if f := reflect.ValueOf(ctx).Elem().FieldByName("inner"); f.IsValid() && !f.IsNil() {
		p = append(p, int64(f.Pointer()-dst))
	}
	return p
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		random := func(k int) *code {
			log := 1 + k%maxLog
			return splitCode(rng, k, log, 2+rng.IntN(min(255, 1<<log-1)), k%3 == 0)
		}
		for k := 0; k < 66; k++ {
			j := &job{c: random(k)}
			j.streams(rng, k, 60+rng.IntN(1300), k/4%4)
			j.run(t, rec, im, "short", k)
		}
		for k := 0; k < 36; k++ {
			j := &job{c: random(maxLog - 1 - k%4)}
			j.streams(rng, k, 1000+rng.IntN(3000), k/8%4)
			j.run(t, rec, im, "long", k)
		}
		// The output limit ends the loop, wherever it is.
		for k := 0; k < 40; k++ {
			j := &job{c: random(maxLog - 1 - k%3)}
			j.streams(rng, k, 1000+k%4*600, 0)
			j.limit = k
			if k%2 == 1 {
				j.limit = rng.IntN(j.every)
			}
			j.run(t, rec, im, "limit", k)
		}
		// Corrupt data: streams that end at different places, in front of a random gap.
		for k := 0; k < 90; k++ {
			j := &job{c: random([]int{maxLog - 1, k, maxLog - 1}[k%3])}
			n := []int{260, 500, 1200}[k/3%3]
			j.size(4 * n)
			var in [4][]byte
			for s := range in {
				in[s] = make([]byte, 9+rng.IntN([]int{12, n, 100, n / 2}[(k/2+s)%4]))
				check.Fill(rng, in[s])
				if k%5 == 4 {
					for i := range in[s] { // only the first or the last code
						in[s][i] = byte(-(k / 5 % 2))
					}
				}
				in[s][len(in[s])-1] |= 1 << rng.IntN(8)
			}
			j.pack(k, k%11, in)
			j.run(t, rec, im, "corrupt", k)
		}
	})
}

// frequencies like those of literals: text has 69 symbols with 5 bits on average, binary code 250 with 7.
func frequencies(kind string) []float64 {
	n, slope := 69, 1.35
	if kind == "code" {
		n, slope = 250, 0.62
	}
	f := make([]float64, min(n, 5<<maxLog/8))
	for i := range f {
		f[i] = 1 / math.Pow(float64(i+4), slope)
	}
	return f
}

func BenchmarkOpt(b *testing.B) {
	for _, bm := range []struct {
		kind string
		size int
	}{{"text", 1200}, {"text", 4096}, {"text", 16384}, {"text", 65536}, {"code", 4096}, {"code", 32768}} {
		rng := check.NewRand(2)
		freq := frequencies(bm.kind)
		c := freqCode(min(maxLog, bits.Len(uint(bm.size-1))-2), freq) // the table size that encoders choose
		var js [8]*job
		for i := range js {
			j := &job{c: c}
			j.size(bm.size)
			var in [4][]byte
			for s := range in { // the streams differ a little, as parts of real data do
				cum, sum := make([]float64, len(c.sym)), 0.0
				for id, l := range c.len {
					sum += math.Exp2(-float64(l) * (0.93 + 0.14*rng.Float64()))
					cum[id] = sum
				}
				ids := make([]int, j.every)
				for i := range ids {
					for x := rng.Float64() * sum; cum[ids[i]] < x; {
						ids[i]++
					}
				}
				in[s] = c.encode(ids)
			}
			j.pack(0, 6, in)
			j.src = append([]byte(nil), j.src...)
			js[i] = j
		}
		tbl := make([]dEntrySingle, 2048)
		copy(tbl, c.tbl)
		c.tbl = tbl
		out := make([]byte, bm.size)
		check.Bench(b, impls, fmt.Sprint(bm.kind, " ", bm.size), bm.size, func(fn optFn, N int) {
			var br [4]bitReaderShifted
			for i := 0; i < N; i++ {
				ctx := js[i%len(js)].context(&br, out)
				fn(&ctx)
			}
		})
	}
}
