package huff0

import (
	"encoding/binary"
	"fmt"
	"math"
	"math/bits"
	"math/rand/v2"
	"testing"
	"unsafe"

	upstream "plan9asm/amd64_arm64_opt/decompress1x_4b_main_loop/linux_buildkit_and_2_more/upstream"
	"plan9asm/amd64_arm64_opt/internal/check"
)

type optFn = func(ctx *decompress1xContext)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialDecompress1x_4b_main_loop_arm64)},
	{Name: "opt", Fn: decompress1x_4b_main_loop_arm64},
}

const (
	nSyms  = 14 // symbols in one iteration
	maxLog = 4  // longest code
	room   = 16 // an iteration starts only if this many bytes of the output are left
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

// job is one call: a stream and the size of the output, as Decompress1X passes them.
type job struct {
	c    *code
	in   []byte
	off  int
	used uint8
	cap  int
}

func newJob(c *code, k int, in []byte, size int) *job {
	j := &job{c: c, in: check.Place[byte](k, len(in)), cap: size}
	copy(j.in, in)
	j.off, j.used = len(in)-8, uint8(9-bits.Len8(in[len(in)-1]))
	if j.used == 8 { // prepareForAsm
		j.off, j.used = j.off-1, 0
	}
	return j
}

func (j *job) context(br *bitReaderShifted, out []byte) decompress1xContext {
	*br = bitReaderShifted{in: j.in, off: uint(j.off), value: binary.LittleEndian.Uint64(j.in[j.off:]) << j.used, bitsRead: j.used}
	return decompress1xContext{pbr: br, peekBits: uint8(64 - j.c.log), out: &out[0], outCap: j.cap, tbl: &j.c.tbl[0], decoded: -5, ilowest: &j.in[0], ip: &j.in[j.off]}
}

// ref is the loop on slices: an iteration needs room bytes of output and eight unread bytes.
func (j *job) ref(out []byte) (n, ip int, used uint8, value uint64) {
	ip, used = j.off, j.used
	for ; j.cap-n >= room && ip >= 8; n += nSyms {
		w := binary.LittleEndian.Uint64(j.in[ip:]) << used
		for i := range nSyms {
			e := j.c.tbl[w>>(64-j.c.log)].entry
			out[n+i] = byte(e >> 8)
			w <<= e & 63
			used += uint8(e)
		}
		ip -= int(used / 8)
		used %= 8
	}
	return n, ip, used, binary.LittleEndian.Uint64(j.in[ip:]) << used
}

func (j *job) run(t *testing.T, rec *check.Recorder, im check.Impl[optFn], group string, k int) {
	t.Helper()
	want, out := check.Buf[byte](j.cap), check.Place[byte](k, j.cap)
	n, ip, used, value := j.ref(want)
	br, ctx := check.New[bitReaderShifted](k), check.New[decompress1xContext](k+1)
	*ctx = j.context(br, out)
	was, old := *ctx, *br
	c := rec.Case(im.Name, group, j.c.tbl, j.in, j.off, j.used, j.cap)
	im.Fn(ctx)
	if ctx.decoded != n {
		t.Fatalf("%s %s %d: decoded %d, want %d", im.Name, group, k, ctx.decoded, n)
	}
	if d := check.Diff(out, want); d != "" {
		t.Fatalf("%s %s %d: output %s", im.Name, group, k, d)
	}
	if int(br.off) != ip || br.bitsRead != used || br.value != value {
		t.Fatalf("%s %s %d: reader %d %d %#x, want %d %d %#x", im.Name, group, k, br.off, br.bitsRead, br.value, ip, used, value)
	}
	c.Out(ctx.decoded, out, int64(br.off), br.bitsRead, br.value)
	was.decoded = ctx.decoded
	if *ctx != was || unsafe.SliceData(br.in) != unsafe.SliceData(old.in) || len(br.in) != len(old.in) || cap(br.in) != cap(old.in) {
		t.Fatalf("%s %s %d: another field changed", im.Name, group, k)
	}
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		random := func(k int) *code {
			log := 1 + k%maxLog
			return splitCode(rng, k, log, 2+rng.IntN(min(255, 1<<log-1)), k%3 == 0)
		}
		stream := func(c *code, n, wide int) []byte {
			in := c.encode(c.draw(rng, n, wide))
			for len(in) < 9 {
				n += 10
				in = c.encode(c.draw(rng, n, wide))
			}
			return in
		}
		for k := 0; k < 88; k++ {
			c, n := random(k), 16+rng.IntN(500)
			newJob(c, k, stream(c, n, k/4%4), n).run(t, rec, im, "short", k)
		}
		for k := 0; k < 60; k++ {
			c, n := random(maxLog-1-k%4), 250+rng.IntN(1500)
			newJob(c, k, stream(c, n, k/8%4), n+k%3).run(t, rec, im, "long", k)
		}
		// The output limit ends the loop, wherever it is.
		for k := 0; k < 80; k++ {
			c := random(maxLog - 1 - k%3)
			newJob(c, k, stream(c, 1000, 0), 1+k*(1+k%2*7)).run(t, rec, im, "limit", k)
		}
		// Corrupt data
		for k := 0; k < 90; k++ {
			c := random([]int{maxLog - 1, k, maxLog - 1}[k%3])
			in := make([]byte, 9+rng.IntN([]int{12, 100, 700}[k/3%3]))
			check.Fill(rng, in)
			if k%5 == 4 {
				for i := range in { // only the first or the last code
					in[i] = byte(-(k / 5 % 2))
				}
			}
			in[len(in)-1] |= 1 << rng.IntN(8)
			newJob(c, k, in, 16+rng.IntN(3000)).run(t, rec, im, "corrupt", k)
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
	}{{"text", 256}, {"text", 512}, {"text", 1000}, {"text", 4096}, {"text", 32768}, {"code", 512}, {"code", 4096}} {
		rng := check.NewRand(2)
		freq := frequencies(bm.kind)
		// the table size that encoders choose
		c := freqCode(min(maxLog, max(bits.Len(uint(bm.size-1))-2, bits.Len(uint(len(freq)-1))+1)), freq)
		tbl := make([]dEntrySingle, 2048)
		copy(tbl, c.tbl)
		c.tbl = tbl
		var js [16]*job
		for i := range js {
			j := newJob(c, 0, c.encode(c.draw(rng, bm.size, 0)), bm.size)
			j.in = append([]byte(nil), j.in...)
			js[i] = j
		}
		out := make([]byte, bm.size)
		check.Bench(b, impls, fmt.Sprint(bm.kind, " ", bm.size), bm.size, func(fn optFn, N int) {
			var br bitReaderShifted
			for i := 0; i < N; i++ {
				ctx := js[i%len(js)].context(&br, out)
				fn(&ctx)
			}
		})
	}
}
