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

func testQuoteVectors(t *testing.T, label string, f func([]byte, uint64, *uint64, *uint64, *uint64) uint64) {
	t.Helper()
	testCases := []struct {
		inputOE      uint64 // odd_ends
		input        string
		expected     uint64
		expectedQB   uint64 // quote_bits
		expectedPIIQ uint64 // prev_iter_inside_quote
		expectedEM   uint64 // error_mask
	}{
		{0x0, `  ""                                                            `, 0x4, 0xc, 0, 0},
		{0x0, `  "-"                                                           `, 0xc, 0x14, 0, 0},
		{0x0, `  "--"                                                          `, 0x1c, 0x24, 0, 0},
		{0x0, `  "---"                                                         `, 0x3c, 0x44, 0, 0},
		{0x0, `  "-------------"                                               `, 0xfffc, 0x10004, 0, 0},
		{0x0, `  "---------------------------------------"                     `, 0x3fffffffffc, 0x40000000004, 0, 0},
		{0x0, `"--------------------------------------------------------------"`, 0x7fffffffffffffff, 0x8000000000000001, 0, 0},

		// quote is not closed --> prev_iter_inside_quote should be set
		{0x0, `                                                            "---`, 0xf000000000000000, 0x1000000000000000, ^uint64(0), 0},
		{0x0, `                                                            "", `, 0x1000000000000000, 0x3000000000000000, 0, 0},
		{0x0, `                                                            "-",`, 0x3000000000000000, 0x5000000000000000, 0, 0},
		{0x0, `                                                            "--"`, 0x7000000000000000, 0x9000000000000000, 0, 0},
		{0x0, `                                                            "---`, 0xf000000000000000, 0x1000000000000000, ^uint64(0), 0},

		// test previous mask ending in backslash
		{0x1, `"                                                               `, 0x0, 0x0, 0x0, 0x0},
		{0x1, `"""                                                             `, 0x2, 0x6, 0x0, 0x0},
		{0x0, `"                                                               `, 0xffffffffffffffff, 0x1, ^uint64(0), 0x0},
		{0x0, `"""                                                             `, 0xfffffffffffffffd, 0x7, ^uint64(0), 0x0},

		// test invalid chars (< 0x20) that are enclosed in quotes
		{0x0, `"` + string([]byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31}) + ` "                             `, 0x3ffffffff, 0x400000001, 0, 0x1fffffffe},
		{0x0, `"` + string([]byte{0, 32, 1, 32, 2, 32, 3, 32, 4, 32, 5, 32, 6, 32, 7, 32, 8, 32, 9, 32, 10, 32, 11, 32, 12, 32, 13, 32, 14, 32, 15, 32, 16, 32, 17, 32, 18, 32, 19, 32, 20, 32, 21, 32, 22, 32, 23, 32, 24, 32, 25, 32, 26, 32, 27, 32, 28, 32, 29, 32, 31}) + ` "`, 0x7fffffffffffffff, 0x8000000000000001, 0, 0x2aaaaaaaaaaaaaaa},
		{0x0, `" ` + string([]byte{0, 32, 1, 32, 2, 32, 3, 32, 4, 32, 5, 32, 6, 32, 7, 32, 8, 32, 9, 32, 10, 32, 11, 32, 12, 32, 13, 32, 14, 32, 15, 32, 16, 32, 17, 32, 18, 32, 19, 32, 20, 32, 21, 32, 22, 32, 23, 32, 24, 32, 25, 32, 26, 32, 27, 32, 28, 32, 29, 32, 31}) + `"`, 0x7fffffffffffffff, 0x8000000000000001, 0, 0x5555555555555554},
	}
	for i, tc := range testCases {
		prev, qb, em := uint64(0), uint64(0), uint64(0)
		mask := f(pad64(tc.input), tc.inputOE, &prev, &qb, &em)
		if mask != tc.expected || qb != tc.expectedQB || prev != tc.expectedPIIQ || em != tc.expectedEM {
			t.Fatalf("%s case %d: got mask=%#x qb=%#x piq=%#x em=%#x want %#x %#x %#x %#x", label, i, mask, qb, prev, em, tc.expected, tc.expectedQB, tc.expectedPIIQ, tc.expectedEM)
		}
	}
testCasesPIIQ := []struct {
		inputPIIQ    uint64
		input        string
		expectedPIIQ uint64
	}{
		// prev_iter_inside_quote state remains unchanged
		{uint64(0), `----------------------------------------------------------------`, uint64(0)},
		{^uint64(0), `----------------------------------------------------------------`, ^uint64(0)},

		// prev_iter_inside_quote state remains flips
		{uint64(0), `---------------------------"------------------------------------`, ^uint64(0)},
		{^uint64(0), `---------------------------"------------------------------------`, uint64(0)},

		// prev_iter_inside_quote state remains flips twice (thus unchanged)
		{uint64(0), `----------------"------------------------"----------------------`, uint64(0)},
		{^uint64(0), `----------------"------------------------"----------------------`, ^uint64(0)},
	}
	for i, tc := range testCasesPIIQ {
		prev, qb, em := tc.inputPIIQ, uint64(0), uint64(0)
		f(pad64(tc.input), 0, &prev, &qb, &em)
		if prev != tc.expectedPIIQ {
			t.Fatalf("%s PIIQ case %d: got %#x want %#x", label, i, prev, tc.expectedPIIQ)
		}
	}
	state := uint64(0x9e3779b97f4a7c15)
	for i := 0; i < 300; i++ {
		buf := randBytes(&state, 64)
		for j := 0; j < 64; j++ {
			if buf[j]&3 == 0 {
				buf[j] = '"'
			} else if buf[j]&7 == 0 {
				buf[j] = '\\'
			} else if buf[j]&15 == 0 {
				buf[j] = 0x05
			}
		}
		oddEnds := nextU64(&state)
		if i%2 == 0 {
			odd, _ := refOdd(buf, 0)
			oddEnds = odd
		}
		prevInside := uint64(0)
		if i%3 == 0 {
			prevInside = ^uint64(0)
		}
		prev, qb, em := prevInside, uint64(0), uint64(0)
		mask := f(buf, oddEnds, &prev, &qb, &em)
		wantMask, wantQB, wantInside, wantEM := refQuoteBlock(buf, oddEnds, prevInside, 0)
		if mask != wantMask || qb != wantQB || prev != wantInside || em != wantEM {
			t.Fatalf("%s random %d: got mask=%#x qb=%#x inside=%#x em=%#x want %#x %#x %#x %#x", label, i, mask, qb, prev, em, wantMask, wantQB, wantInside, wantEM)
		}
	}
}

func TestFindQuoteMaskAndBits(t *testing.T) {
	testQuoteVectors(t, "default", find_quote_mask_and_bits)
}

func TestFindQuoteMaskAndBitsAVX512(t *testing.T) {
	needAVX512(t)
	testQuoteVectors(t, "avx512", find_quote_mask_and_bits_avx512)
}

func TestInitQuoteMaskAndBitsAVX512(t *testing.T) {
	needAVX512(t)
	testQuoteVectors(t, "avx512", find_quote_mask_and_bits_avx512)
	for si, s := range stage1Samples() {
		for _, nd := range []uint64{0, 1} {
			runStage1Model(t, fmt.Sprintf("init_quote/sample%d-nd%d", si, nd), find_structural_bits_in_slice_avx512, s, nd)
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
