package simdjson

import (
	"os"
	"strings"
	"testing"
	"unsafe"
)

func needAVX512(tb testing.TB) {
	tb.Helper()
	b, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		tb.Fatalf("read /proc/cpuinfo: %v", err)
	}
	for _, line := range strings.Split(string(b), "\n") {
		if !strings.HasPrefix(line, "flags") {
			continue
		}
		has := map[string]bool{}
		for _, f := range strings.Fields(line) {
			has[f] = true
		}
		if !has["avx512f"] {
			tb.Fatalf("CPU lacks AVX512F; cannot execute __finalize_structurals_avx512")
		}
		return
	}
	tb.Fatalf("no flags line in /proc/cpuinfo")
}

// refFinalize is an independent Go model of the finalize_structurals bit
// arithmetic (upstream behavior: add quote bits, fold whitespace/structural
// mask into pseudo-predicate carry at bit 63, mask out bits inside quotes).
func refFinalize(structurals, whitespace, quoteMask, quoteBits, prev uint64) (uint64, uint64) {
	di := (^quoteMask & structurals) | quoteBits
	ax := di | whitespace
	r9 := ax<<1 | prev
	newPrev := ax >> 63
	si := ^whitespace
	out := (^quoteMask & si) & r9
	out |= di
	cx := ^quoteBits | quoteMask
	out &= cx
	return out, newPrev
}

type finCase struct {
	structurals, whitespace, quoteMask, quoteBits uint64
}

var upstreamCases = []struct {
	c      finCase
	want   uint64
	wantPP uint64
}{
	{finCase{0x0, 0x0, 0x0, 0x0}, 0x0, 0x0},
	{finCase{0x1, 0x0, 0x0, 0x0}, 0x3, 0x0},
	{finCase{0x2, 0x0, 0x0, 0x0}, 0x6, 0x0},
	{finCase{0x2, 0x0, 0xf, 0x0}, 0x0, 0x0},
	{finCase{0x8, 0x0, 0x0, 0x10}, 0x28, 0x0},
	{finCase{0x0, 0x8000000000000000, 0x0, 0x0}, 0x0, 0x1},
	{finCase{0x8000000000000000, 0x0, 0x0, 0x0}, 0x8000000000000000, 0x1},
	{finCase{0xf, 0xf0, 0xf00, 0xf000}, 0x1000f, 0x0},
}

type finalizeFn func(uint64, uint64, uint64, uint64, unsafe.Pointer) uint64

func runFinalizeCases(t *testing.T, tag string, fn finalizeFn) {
	t.Helper()
	for i, tc := range upstreamCases {
		pp := uint64(0)
		got := fn(tc.c.structurals, tc.c.whitespace, tc.c.quoteMask, tc.c.quoteBits, unsafe.Pointer(&pp))
		if got != tc.want || pp != tc.wantPP {
			t.Fatalf("%s upstream case %d: got (0x%x, prev 0x%x), want (0x%x, 0x%x)", tag, i, got, pp, tc.want, tc.wantPP)
		}
	}
	// Deterministic pseudo-random cases cross-checked against the Go model.
	state := uint64(0x9E3779B97F4A7C15)
	next := func() uint64 {
		state = state*6364136223846793005 + 1442695040888963407
		return state
	}
	for i := 0; i < 2000; i++ {
		c := finCase{next(), next(), next(), next()}
		prev0 := next()
		if i%3 == 0 {
			prev0 = 0
		}
		want, wantPP := refFinalize(c.structurals, c.whitespace, c.quoteMask, c.quoteBits, prev0)
		pp := prev0
		got := fn(c.structurals, c.whitespace, c.quoteMask, c.quoteBits, unsafe.Pointer(&pp))
		if got != want || pp != wantPP {
			t.Fatalf("%s random %d: got (0x%x, prev 0x%x), want (0x%x, 0x%x)", tag, i, got, pp, want, wantPP)
		}
	}
	// Stateful carry across repeated calls: each call consumes and updates prev.
	pp := uint64(0)
	for _, c := range []finCase{
		{0x8000000000000000, 0, 0, 0},
		{0, 0x8000000000000000, 0, 0},
		{0x8000000000000000, 0, 0, 0},
		{0x1, 0x2, 0x4, 0x8},
		{0x1, 0x2, 0x4, 0x8},
	} {
		prevBefore := pp
		want, wantPP := refFinalize(c.structurals, c.whitespace, c.quoteMask, c.quoteBits, prevBefore)
		got := fn(c.structurals, c.whitespace, c.quoteMask, c.quoteBits, unsafe.Pointer(&pp))
		if got != want || pp != wantPP {
			t.Fatalf("%s carry call: prevBefore=0x%x got (0x%x,0x%x) want (0x%x,0x%x)", tag, prevBefore, got, pp, want, wantPP)
		}
	}
}

func TestFinalizeStructuralsViaCaller(t *testing.T) {
	runFinalizeCases(t, "default", _finalize_structurals)
}

func TestFinalizeStructuralsAVX512ViaCaller(t *testing.T) {
	needAVX512(t)
	runFinalizeCases(t, "avx512", _finalize_structurals_avx512)
	// Both variants must agree on identical inputs/state.
	for i, tc := range upstreamCases {
		pp1, pp2 := uint64(0), uint64(0)
		a := _finalize_structurals(tc.c.structurals, tc.c.whitespace, tc.c.quoteMask, tc.c.quoteBits, unsafe.Pointer(&pp1))
		b := _finalize_structurals_avx512(tc.c.structurals, tc.c.whitespace, tc.c.quoteMask, tc.c.quoteBits, unsafe.Pointer(&pp2))
		if a != b || pp1 != pp2 {
			t.Fatalf("case %d: default (0x%x,0x%x) != avx512 (0x%x,0x%x)", i, a, pp1, b, pp2)
		}
	}
}

var sinkFinalize uint64

func BenchmarkFinalizeStructuralsViaCaller(b *testing.B) {
	var prev uint64
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sinkFinalize = _finalize_structurals(0xf0f0, 0x0f0f, 0x1234, 0x5678, unsafe.Pointer(&prev))
	}
}

func BenchmarkFinalizeStructuralsAVX512ViaCaller(b *testing.B) {
	needAVX512(b)
	var prev uint64
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sinkFinalize = _finalize_structurals_avx512(0xf0f0, 0x0f0f, 0x1234, 0x5678, unsafe.Pointer(&prev))
	}
}
