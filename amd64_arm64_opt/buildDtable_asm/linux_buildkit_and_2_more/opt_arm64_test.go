package zstd

import (
	"fmt"
	"math"
	"math/bits"
	"math/rand/v2"
	"testing"
	"unsafe"

	upstream "plan9asm/amd64_arm64_opt/buildDtable_asm/linux_buildkit_and_2_more/upstream"
	"plan9asm/amd64_arm64_opt/internal/check"
)

type optFn = func(s *fseDecoder, ctx *buildDtableAsmContext) int

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialBuildDtable_asm)},
	{Name: "opt", Fn: buildDtable_asm},
}

const (
	hasExt   = false // the context has the upper parts of the entries
	hasCheck = true  // error 3: a state without bits that leads to itself
)

// ref builds the table as RFC 8878, 4.1.1 describes it; errors leave what was written before them.
func ref(s *fseDecoder, ext []uint64) (code int, err1, err2 uint64) {
	size := 1 << s.actualTableLog
	dt := unsafe.Slice((*uint64)(unsafe.Pointer(&s.dt)), len(s.dt))
	symbol := func(u, i int) { dt[u] = dt[u]&^0xff00 | uint64(i)<<8 }
	high, n := size-1, int(s.symbolLen)
	for i, c := range s.norm[:n] {
		if c == -1 {
			symbol(high, i)
			high--
			c = 1
		}
		s.stateTable[i] = uint16(c)
	}
	u := 0
	for i, c := range s.norm[:n] {
		for ; c > 0; c-- {
			symbol(u, i)
			for u = (u + size>>1 + size>>3 + 3) & (size - 1); u > high; {
				u = (u + size>>1 + size>>3 + 3) & (size - 1)
			}
		}
	}
	if u != 0 {
		return 1, uint64(u), err2
	}
	for u := range size {
		i := uint8(dt[u] >> 8)
		next := s.stateTable[i]
		s.stateTable[i]++
		nb := int(s.actualTableLog) - (bits.Len16(next) - 1)
		state := int64(uint64(next)<<(nb&63)) - int64(size)
		if hasExt {
			dt[u] = ext[i] | uint64(nb) | uint64(state&0xffff)<<16
		} else {
			dt[u] = dt[u]&^0xffff00ff | uint64(nb&255) | uint64(state&0xffff)<<16
		}
		if state > int64(size) {
			return 2, uint64(state), uint64(size)
		}
		if hasCheck && nb == 0 && uint16(state) == uint16(u) {
			return 3, uint64(state), uint64(u)
		}
	}
	return 0, err1, err2
}

func context(ctx *buildDtableAsmContext, s *fseDecoder, ext []uint64) {
	*ctx = buildDtableAsmContext{stateTable: &s.stateTable[0], norm: &s.norm[0], dt: (*uint64)(unsafe.Pointer(&s.dt[0]))}
	if hasExt {
		*(**uint64)(unsafe.Add(unsafe.Pointer(ctx), 24)) = &ext[0]
	}
}

// distribution sets n counts with the sum 1<<log: weights fall by the factor exp(-slope), low of the small ones are -1, zeros are left out.
func distribution(rng *rand.Rand, s *fseDecoder, log, n int, slope float64, low, zeros int) {
	size := 1 << log
	n = min(n, size)
	s.symbolLen, s.actualTableLog = uint16(n), uint8(log)
	weight, sum := make([]float64, n), 0.0
	for i := range weight {
		weight[i] = math.Exp(-slope*float64(i)) * (0.2 + rng.Float64())
		if zeros > 0 && i < n-1 && rng.IntN(100) < zeros {
			weight[i] = 0
		}
		sum += weight[i]
	}
	left, top := size, 0
	for i, w := range weight {
		c := int(w / sum * float64(size))
		if w > 0 {
			c = max(c, 1)
		}
		left -= c
		if c == 1 && rng.IntN(100) < low {
			c = -1
		}
		s.norm[i] = int16(c)
		if c > int(s.norm[top]) {
			top = i
		}
	}
	for ; left < 0; left++ { // too many counts were rounded up
		for i := range n {
			if s.norm[i] > s.norm[top] {
				top = i
			}
		}
		if s.norm[top] == 1 {
			panic("no room")
		}
		s.norm[top]--
	}
	if left > 0 {
		s.norm[top] = max(s.norm[top], -s.norm[top]) + int16(left) // -1 stands for one entry, too
	}
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		run := func(group string, k int, set func(s *fseDecoder)) {
			t.Helper()
			s, ctx, ext := check.New[fseDecoder](k), check.New[buildDtableAsmContext](k+1), check.Place[uint64](k, 256)
			raw := unsafe.Slice((*uint64)(unsafe.Pointer(s)), unsafe.Sizeof(*s)/8)
			check.Fill(rng, raw)
			s.preDefined = false
			for i := range ext {
				if ext[i] = rng.Uint64(); k%8 != 7 { // the official code ORs the parts of an entry
					ext[i] &^= 0xffff00ff
				}
			}
			set(s)
			context(ctx, s, ext)
			ctx.errParam1, ctx.errParam2 = 7, 9
			want := *s
			code, err1, err2 := ref(&want, ext)
			if code == 0 {
				err1 = 7
			}
			if code < 2 {
				err2 = 9
			}
			was := *ctx
			c := rec.Case(im.Name, group, s.norm[:s.symbolLen], int(s.actualTableLog), ext)
			got := im.Fn(s, ctx)
			c.Out(got, ctx.errParam1, ctx.errParam2, raw)
			if got != code || ctx.errParam1 != err1 || ctx.errParam2 != err2 {
				t.Fatalf("%s %s %d: %d %d %d, want %d %d %d", im.Name, group, k, got, ctx.errParam1, ctx.errParam2, code, err1, err2)
			}
			if *s != want {
				for i := range s.dt {
					if s.dt[i] != want.dt[i] {
						t.Fatalf("%s %s %d: entry %d is %#x, want %#x", im.Name, group, k, i, s.dt[i], want.dt[i])
					}
				}
				t.Fatalf("%s %s %d: the state table differs", im.Name, group, k)
			}
			was.errParam1, was.errParam2 = err1, err2
			if *ctx != was {
				t.Fatalf("%s %s %d: the context changed", im.Name, group, k)
			}
		}
		for k := 0; k < 120; k++ {
			run("valid", k, func(s *fseDecoder) {
				distribution(rng, s, 4+k%6, 1+rng.IntN([]int{8, 30, 53, 256}[k/6%4]), []float64{0, 0.05, 0.2, 1}[k/3%4], []int{0, 100, 50}[k%3], k%4*20)
			})
		}
		for k := 0; k < 24; k++ {
			run("one", k, func(s *fseDecoder) { // one symbol with nearly everything, or only symbols with -1
				size := 1 << (4 + k%6)
				distribution(rng, s, 4+k%6, 1+k/6*3, 6, k%2*100, 0)
				if k >= 18 {
					n := min(size, 256)
					s.symbolLen = uint16(n)
					for i := range n {
						s.norm[i] = -int16(size / 256)
					}
					if size > 256 {
						for i := range n {
							s.norm[i] = 2
						}
					}
				}
			})
		}
		// Sums that do not fit and counts that cannot be
		for k := 0; k < 96; k++ {
			run("corrupt", k, func(s *fseDecoder) {
				log := 5 + k%5
				distribution(rng, s, log, 2+rng.IntN(30), 0.1, k%2*50, 0)
				i := rng.IntN(int(s.symbolLen))
				switch k / 5 % 8 {
				case 0:
					s.norm[i] = int16(rng.IntN(1 << log))
				case 1:
					s.norm[i] = -2 - int16(rng.IntN(100))
				case 2:
					s.symbolLen -= uint16(rng.IntN(int(s.symbolLen)))
				case 3, 4: // the position is right again after two or three turns
					for i := range s.norm[:s.symbolLen] {
						s.norm[i] = 0
					}
					s.norm[i] = int16((k/5%8 - 1) << log)
				case 5:
					s.symbolLen = 0
				case 6:
					s.norm[i] += int16(1 + rng.IntN(3))
				case 7:
					s.actualTableLog = uint8(k % 4) // smaller than the format allows
					if s.norm[0] = 1 << s.actualTableLog; s.actualTableLog == 3 {
						s.norm[0] = 1
					}
					s.symbolLen = 1
				}
			})
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	for _, bm := range []struct {
		name     string
		log, n   int
		slope    float64
		low, zer int
	}{{"64 states", 6, 18, 0.15, 30, 10}, {"256 states", 8, 24, 0.12, 50, 10}, {"512 states", 9, 36, 0.1, 0, 5}, {"512 states -1", 9, 52, 0.1, 60, 10}, {"512 states skewed", 9, 30, 0.45, 60, 10}} {
		rng := check.NewRand(3)
		var ss [16]fseDecoder
		ext := make([]uint64, 256)
		for i := range ext {
			ext[i] = rng.Uint64() &^ 0xffff00ff
		}
		for i := range ss {
			distribution(rng, &ss[i], bm.log, bm.n, bm.slope, bm.low, bm.zer)
			if code, _, _ := ref(&ss[i], ext); code != 0 {
				b.Fatal(fmt.Sprint(bm.name, ": error ", code))
			}
		}
		check.Bench(b, impls, bm.name, 8<<bm.log, func(fn optFn, N int) {
			var ctx buildDtableAsmContext
			for i := 0; i < N; i++ {
				s := &ss[i%len(ss)]
				context(&ctx, s, ext)
				fn(s, &ctx)
			}
		})
	}
}
