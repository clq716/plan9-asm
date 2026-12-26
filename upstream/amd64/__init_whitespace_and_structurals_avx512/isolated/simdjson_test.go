package simdjson

import (
	"fmt"
	"math/bits"
	"os"
	"strings"
	"testing"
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
			tb.Fatalf("CPU lacks AVX512F; cannot execute AVX512 target")
		}
		return
	}
	tb.Fatalf("no flags line in /proc/cpuinfo")
}

const demo_json = `{"Image":{"Width":800,"Height":600,"Title":"View from 15th Floor","Thumbnail":{"Url":"http://www.example.com/image/481989943","Height":125,"Width":100},"Animated":false,"IDs":[116,943,234,38793]}}`

const demo_ndjson = `{"Image":{"Width":800,"Height":600,"Title":"View from 15th Floor","Thumbnail":{"Url":"http://www.example.com/image/481989943","Height":125,"Width":100},"Animated":false,"IDs":[116,943,234,38793]}}
{"Image":{"Width":801,"Height":601,"Title":"View from 15th Floor","Thumbnail":{"Url":"http://www.example.com/image/481989943","Height":125,"Width":100},"Animated":false,"IDs":[116,943,234,38793]}}
{"Image":{"Width":802,"Height":602,"Title":"View from 15th Floor","Thumbnail":{"Url":"http://www.example.com/image/481989943","Height":125,"Width":100},"Animated":false,"IDs":[116,943,234,38793]}}`

// pad64 copies s into a fresh 64-byte buffer (the SIMD wrappers always load 64 bytes).
func pad64(s string) []byte {
	b := make([]byte, 64)
	copy(b, s)
	return b
}

// padBacking returns msg with backing capacity padded so asm loads of a partial
// final 64-byte block stay inside owned memory.
func padBacking(msg []byte) []byte {
	n := ((len(msg)+63)/64)*64 + 64
	b := make([]byte, n)
	copy(b, msg)
	return b[:len(msg)]
}

func randBytes(state *uint64, n int) []byte {
	b := make([]byte, n)
	for i := range b {
		*state = *state*6364136223846793005 + 1442695040888963407
		b[i] = byte(*state >> 33)
	}
	return b
}

func nextU64(state *uint64) uint64 {
	*state = *state*6364136223846793005 + 1442695040888963407
	return *state
}

// ---- independent Go models ----

func refOdd(block []byte, prevOdd uint64) (odd, newPrev uint64) {
	po := prevOdd
	for i := 0; i < 64; i++ {
		if po == 1 && block[i] != '\\' {
			odd |= 1 << uint(i)
		}
		if block[i] == '\\' {
			po ^= 1
		} else {
			po = 0
		}
	}
	return odd, po
}

func refQuoteBlock(block []byte, oddEnds, prevInside, prevErr uint64) (qmask, qbits, newInside, errMask uint64) {
	for i := 0; i < 64; i++ {
		if block[i] == '"' && oddEnds&(1<<uint(i)) == 0 {
			qbits |= 1 << uint(i)
		}
	}
	inside := prevInside != 0
	var low uint64
	for i := 0; i < 64; i++ {
		if qbits&(1<<uint(i)) != 0 {
			inside = !inside
		}
		if inside {
			qmask |= 1 << uint(i)
		}
		if block[i] < 0x20 {
			low |= 1 << uint(i)
		}
	}
	if inside {
		newInside = ^uint64(0)
	}
	return qmask, qbits, newInside, prevErr | (qmask & low)
}

func refWSBlock(block []byte) (ws, strls uint64) {
	for i := 0; i < 64; i++ {
		switch block[i] {
		case ' ', '\t', '\n', '\r':
			ws |= 1 << uint(i)
		}
		switch block[i] {
		case '{', '}', '[', ']', ',', ':':
			strls |= 1 << uint(i)
		}
	}
	return ws, strls
}

// refFinalize is the bit arithmetic model validated in the pilot finalize_structurals directory.
func refFinalize(strls, ws, qmask, qbits, prev uint64) (uint64, uint64) {
	di := (^qmask & strls) | qbits
	ax := di | ws
	r9 := ax<<1 | prev
	newPrev := ax >> 63
	out := (^qmask & ^ws) & r9
	out |= di
	out &= ^qbits | qmask
	return out, newPrev
}

func refFlatten(out uint64, carried *uint64, position *uint64, deltas *[]uint32) {
	shifts := uint64(0)
	first := true
	m := out
	for m != 0 {
		z := uint64(bits.TrailingZeros64(m))
		d := z + 1
		if first {
			d += *carried
			*carried = 0
			first = false
		}
		*position += d
		*deltas = append(*deltas, uint32(d))
		shifts += z + 1
		m >>= z + 1
	}
	*carried += 64 - shifts
}

type refState struct {
	prevOdd, prevInside, prevPseudo, errorMask, carried, position uint64
}

func refStage1Block(block []byte, st *refState, ndjson bool, deltas *[]uint32) {
	odd, newOdd := refOdd(block, st.prevOdd)
	qmask, qbits, newInside, newErr := refQuoteBlock(block, odd, st.prevInside, st.errorMask)
	ws, strls := refWSBlock(block)
	out, newPseudo := refFinalize(strls, ws, qmask, qbits, st.prevPseudo)
	if ndjson {
		var nl uint64
		for i := 0; i < 64; i++ {
			if block[i] == '\n' && qmask&(1<<uint(i)) == 0 {
				nl |= 1 << uint(i)
			}
		}
		out |= nl
	}
	refFlatten(out, &st.carried, &st.position, deltas)
	st.prevOdd, st.prevInside, st.prevPseudo, st.errorMask = newOdd, newInside, newPseudo, newErr
}

func refStage1(buf []byte, st *refState, ndjson bool) (deltas []uint32, processed uint64) {
	n := len(buf)
	for off := 0; off+64 <= n; off += 64 {
		refStage1Block(buf[off:off+64], st, ndjson, &deltas)
		processed += 64
	}
	if rem := n - int(processed); rem > 0 {
		var blk [64]byte
		copy(blk[:], buf[processed:])
		for i := rem; i < 64; i++ {
			blk[i] = ' '
		}
		refStage1Block(blk[:], st, ndjson, &deltas)
		processed += uint64(rem)
	}
	return deltas, processed
}

func refNewlineMask(block []byte) uint64 {
	var m uint64
	for i := 0; i < 64; i++ {
		if block[i] == '\n' {
			m |= 1 << uint(i)
		}
	}
	return m
}

// ---- upstream caller-chain test ----

type stage1Fn func([]byte, *uint64, *uint64, *uint64, *uint64, *[indexSize]uint32, *int, *uint64, *uint64, uint64) uint64

func runStage1Call(fn stage1Fn, padded []byte, prevOdd, prevInside, errorMask, prevPseudo *uint64, indexes *[indexSize]uint32, length *int, carried, position *uint64, ndjson uint64) uint64 {
	return fn(padded, prevOdd, prevInside, errorMask, prevPseudo, indexes, length, carried, position, ndjson)
}

func runStage1Model(t *testing.T, name string, fn stage1Fn, msg []byte, ndjson uint64) {
	t.Helper()
	padded := padBacking(msg)
	prevOdd, prevInside, prevPseudo, errorMask := uint64(0), uint64(0), uint64(1), uint64(0)
	carried, position := uint64(0), ^uint64(0)
	var indexes [indexSize]uint32
	length := 0
	processed := fn(padded, &prevOdd, &prevInside, &errorMask, &prevPseudo, &indexes, &length, &carried, &position, ndjson)
	st := refState{prevOdd: 0, prevInside: 0, prevPseudo: 1, errorMask: 0, carried: 0, position: ^uint64(0)}
	wantDeltas, wantProcessed := refStage1(msg, &st, ndjson != 0)
	if processed != wantProcessed || processed != uint64(len(msg)) {
		t.Fatalf("%s len=%d ndjson=%d: processed=%d want=%d", name, len(msg), ndjson, processed, wantProcessed)
	}
	if length != len(wantDeltas) {
		t.Fatalf("%s len=%d ndjson=%d: index length=%d want=%d (got=%v want=%v)", name, len(msg), ndjson, length, len(wantDeltas), indexes[:length], wantDeltas)
	}
	for i := range wantDeltas {
		if indexes[i] != wantDeltas[i] {
			t.Fatalf("%s len=%d ndjson=%d: delta[%d]=%d want %d (got=%v want=%v)", name, len(msg), ndjson, i, indexes[i], wantDeltas[i], indexes[:length], wantDeltas)
		}
	}
	if prevOdd != st.prevOdd || prevInside != st.prevInside || prevPseudo != st.prevPseudo || errorMask != st.errorMask || carried != st.carried || position != st.position {
		t.Fatalf("%s len=%d ndjson=%d: state odd=%d/%d inside=%#x/%#x pseudo=%d/%d err=%#x/%#x carried=%d/%d pos=%d/%d",
			name, len(msg), ndjson, prevOdd, st.prevOdd, prevInside, st.prevInside, prevPseudo, st.prevPseudo, errorMask, st.errorMask, carried, st.carried, position, st.position)
	}
}

func stage1Samples() [][]byte {
	var out [][]byte
	out = append(out, []byte(demo_json))
	out = append(out, []byte(demo_ndjson))
	out = append(out, []byte("{\"a\":\"b\",\"c\":[1,2,3],\"d\":{\"e\":true}}"))
	out = append(out, []byte("{\"esc\":\"a\\\"b\\\\c\",\"ctl\":\"\x01\x1f\",\"tl\":\"end\"}"))
	out = append(out, []byte("{\"s\":\""+strings.Repeat("x", 55)+"\\\""+strings.Repeat("y", 80)+"\"}"))
	out = append(out, []byte(strings.Repeat(" ", 30)+"{\"k\":\"v\"}"+strings.Repeat("\t", 40)))
	out = append(out, []byte("["+strings.Repeat("\"a\",", 40)+"\"b\"]"))
	out = append(out, []byte(strings.Repeat("\\", 63)+"\""+strings.Repeat("z", 70)+"\""))
	out = append(out, []byte("{"+strings.Repeat(" ", 62)+"\n"+"\"q\":\""+strings.Repeat("\n", 3)+"\"}"))
	out = append(out, []byte("{\"a\":1}"+"\n"+"{\"b\":2}"+"\n"+"{\"c\":\""+strings.Repeat("w", 80)+"\"}"))
	out = append(out, []byte("x"))
	return out
}

func runCallerChain(t *testing.T, label string, fn stage1Fn) {
	for si, s := range stage1Samples() {
		for _, nd := range []uint64{0, 1} {
			runStage1Model(t, fmt.Sprintf("%s/sample%d-nd%d", label, si, nd), fn, s, nd)
		}
	}
	base := []byte(strings.Repeat(" ", 70) + "{\"a\":\"" + strings.Repeat("b", 60) + "\"}")
	for _, l := range []int{1, 2, 31, 32, 33, 63, 64, 65, 127, 128, 129, len(base)} {
		if l > len(base) {
			continue
		}
		for _, nd := range []uint64{0, 1} {
			runStage1Model(t, fmt.Sprintf("%s/prefix%d-nd%d", label, l, nd), fn, base[:l], nd)
		}
	}
}

func TestStage1CallerChain(t *testing.T) {
	runCallerChain(t, "default", find_structural_bits_in_slice)
}

func TestStage1CallerChainAVX512(t *testing.T) {
	needAVX512(t)
	runCallerChain(t, "avx512", find_structural_bits_in_slice_avx512)
}

func testWSVectors(t *testing.T, label string, f func([]byte, *uint64, *uint64)) {
	t.Helper()
	testCases := []struct {
		input          string
		expected_ws    uint64
		expected_strls uint64
	}{
		{`aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa`, 0x0, 0x0},
		{` aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa`, 0x1, 0x0},
		{`:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa`, 0x0, 0x1},
		{` :aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa`, 0x1, 0x2},
		{`: aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa`, 0x2, 0x1},
		{`aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa `, 0x8000000000000000, 0x0},
		{`aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa:`, 0x0, 0x8000000000000000},
		{`a a a a a a a a a a a a a a a a a a a a a a a a a a a a a a a a `, 0xaaaaaaaaaaaaaaaa, 0x0},
		{` a a a a a a a a a a a a a a a a a a a a a a a a a a a a a a a a`, 0x5555555555555555, 0x0},
		{`a:a:a:a:a:a:a:a:a:a:a:a:a:a:a:a:a:a:a:a:a:a:a:a:a:a:a:a:a:a:a:a:`, 0x0, 0xaaaaaaaaaaaaaaaa},
		{`:a:a:a:a:a:a:a:a:a:a:a:a:a:a:a:a:a:a:a:a:a:a:a:a:a:a:a:a:a:a:a:a`, 0x0, 0x5555555555555555},
		{`                                                                `, 0xffffffffffffffff, 0x0},
		{`{                                                               `, 0xfffffffffffffffe, 0x1},
		{`}                                                               `, 0xfffffffffffffffe, 0x1},
		{`"                                                               `, 0xfffffffffffffffe, 0x0},
		{`::::::::::::::::::::::::::::::::::::::::::::::::::::::::::::::::`, 0x0, 0xffffffffffffffff},
		{`{{{{{{{{{{{{{{{{{{{{{{{{{{{{{{{{{{{{{{{{{{{{{{{{{{{{{{{{{{{{{{{{`, 0x0, 0xffffffffffffffff},
		{`}}}}}}}}}}}}}}}}}}}}}}}}}}}}}}}}}}}}}}}}}}}}}}}}}}}}}}}}}}}}}}}}`, 0x0, 0xffffffffffffffff},
		{`  :                                                             `, 0xfffffffffffffffb, 0x4},
		{`    :                                                           `, 0xffffffffffffffef, 0x10},
		{`      :     :      :          :             :                  :`, 0x7fffefffbff7efbf, 0x8000100040081040},
		{demo_json, 0x421000000000000, 0x40440220301},
	}
	for i, tc := range testCases {
		wp := pad64(tc.input)
		ws, strls := uint64(0), uint64(0)
		f(wp, &ws, &strls)
		if ws != tc.expected_ws || strls != tc.expected_strls {
			t.Fatalf("%s case %d: got ws=%#x strls=%#x want %#x %#x", label, i, ws, strls, tc.expected_ws, tc.expected_strls)
		}
		wantWS, wantStrls := refWSBlock(wp)
		if ws != wantWS || strls != wantStrls {
			t.Fatalf("%s case %d: model mismatch ws=%#x/%#x strls=%#x/%#x", label, i, ws, wantWS, strls, wantStrls)
		}
	}
	state := uint64(0x2545f4914f6cdd1d)
	for i := 0; i < 300; i++ {
		buf := randBytes(&state, 64)
		for j := 0; j < 64; j++ {
			switch buf[j] & 7 {
			case 0:
				buf[j] = ' '
			case 1:
				buf[j] = '\t'
			case 2:
				buf[j] = '\n'
			case 3:
				buf[j] = '\r'
			case 4:
				buf[j] = "{}[],:"[buf[j]%6]
			}
		}
		ws, strls := uint64(0), uint64(0)
		f(buf, &ws, &strls)
		wantWS, wantStrls := refWSBlock(buf)
		if ws != wantWS || strls != wantStrls {
			t.Fatalf("%s random %d: got ws=%#x strls=%#x want %#x %#x", label, i, ws, strls, wantWS, wantStrls)
		}
	}
}

func TestFindWhitespaceAndStructurals(t *testing.T) {
	testWSVectors(t, "default", find_whitespace_and_structurals)
}

func TestFindWhitespaceAndStructuralsAVX512(t *testing.T) {
	needAVX512(t)
	testWSVectors(t, "avx512", find_whitespace_and_structurals_avx512)
}

func TestInitWhitespaceAndStructuralsAVX512(t *testing.T) {
	needAVX512(t)
	testWSVectors(t, "avx512", find_whitespace_and_structurals_avx512)
	for si, s := range stage1Samples() {
		for _, nd := range []uint64{0, 1} {
			runStage1Model(t, fmt.Sprintf("init_ws/sample%d-nd%d", si, nd), find_structural_bits_in_slice_avx512, s, nd)
		}
	}
}

var sinkU64 uint64

// Shared upper-level measurement: find_structural_bits_in_slice_avx512 calls all
// four __init_*_avx512 entries at the start of every call (upstream call order),
// then runs the whole AVX512 structural scan. Recorded once, not per init entry.
func BenchmarkFindStructuralBitsAVX512ViaCaller(b *testing.B) {
	needAVX512(b)
	msg := padBacking([]byte(demo_ndjson))
	b.SetBytes(int64(len(demo_ndjson)))
	var processed uint64
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		prevOdd, prevInside, prevPseudo, errorMask := uint64(0), uint64(0), uint64(1), uint64(0)
		carried, position := uint64(0), ^uint64(0)
		var indexes [indexSize]uint32
		length := 0
		processed = find_structural_bits_in_slice_avx512(msg, &prevOdd, &prevInside, &errorMask, &prevPseudo, &indexes, &length, &carried, &position, 1)
	}
	sinkU64 = processed
}
