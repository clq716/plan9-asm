package vm

import (
	"encoding/binary"
	"math/rand"
	"testing"
	"unsafe"
)

const jumpdestOp = 0x5b
const push1Op = 0x60 // PUSH1..PUSH32 = 0x60..0x7f

// sse4TabInit: upstream erigon execution/vm/analysis_amd64.go.
func newSse4TabInit() (t [384]byte) {
	const ta, pt, t0, t2 = 0, 48, 96, 144
	for i := 8; i < 40; i++ {
		t[t0+i] = byte(0x78 + i - 8)
		t[t2+i] = byte(0x78 + i - 8)
	}
	for i := 16; i < 40; i++ {
		t[ta+i] = byte(0x80 + i - 16)
	}
	for i := 32; i < 40; i++ {
		t[pt+i] = byte(0x80 + i - 32)
	}
	return t
}

// genericBitmap: upstream erigon analysis.go codeBitmapGeneric (whole-code
// walk, push data skipped across block boundaries).
func genericBitmap(code []byte, bits []uint64) {
	for pc := 0; pc < len(code); {
		i := pc / 64
		end := i*64 + 64
		if end > len(code) {
			end = len(code)
		}
		var w uint64
		for pc < end {
			op := code[pc]
			if int8(op) < int8(push1Op) {
				if op == jumpdestOp {
					w |= 1 << (uint(pc) % 64)
				}
				pc++
				continue
			}
			pc += 1 + int(op-push1Op+1)
		}
		bits[i] = w
	}
}

// markTail: upstream analysis.go markJumpdestsTail.
func markTail(code []byte, bits []uint64, pc int) {
	for ; pc < len(code); pc++ {
		if op := code[pc]; int8(op) >= int8(push1Op) {
			pc += int(op - push1Op + 1)
		} else if op == jumpdestOp {
			bits[pc/64] |= 1 << (uint(pc) % 64)
		}
	}
}

// asmBitmap runs jumpdestBitmapSSE4 and collects one bit per code byte.
func asmBitmap(t *testing.T, code []byte) (bits []uint64, entry int) {
	steps := len(code) / 32
	if steps == 0 {
		t.Fatal("code shorter than one 32-byte step")
	}
	tab := newSse4TabInit()
	out := make([]byte, steps*4) // asm writes a 32-bit LE word per step
	entry = jumpdestBitmapSSE4(&code[0], steps, &tab[0], (*uint64)(unsafe.Pointer(&out[0])))
	if entry < 0 || entry > 32 {
		t.Fatalf("entry out of range: %d", entry)
	}
	bits = make([]uint64, (len(code)+63)/64)
	for step := 0; step < steps; step++ {
		w := binary.LittleEndian.Uint32(out[step*4:])
		for i := 0; i < 32; i++ {
			if w&(1<<uint(i)) != 0 {
				bits[(step*32+i)/64] |= 1 << (uint(step*32+i) % 64)
			}
		}
	}
	return bits, entry
}

func checkCode(t *testing.T, code []byte) {
	t.Helper()
	steps := len(code) / 32
	asmBits, entry := asmBitmap(t, code)
	var want []uint64 = make([]uint64, (len(code)+63)/64)
	genericBitmap(code, want)
	// the asm output must equal the generic bitmap on every byte it covers
	for p := 0; p < steps*32; p++ {
		g := (want[p/64] >> (uint(p) % 64)) & 1
		a := (asmBits[p/64] >> (uint(p) % 64)) & 1
		if a != g {
			t.Fatalf("byte %d (steps=%d entry=%d): asm=%d generic=%d code=%#x", p, steps, entry, a, g, code[p])
		}
	}
	// full pipeline (asm bits + scalar tail) must reproduce the generic
	// bitmap over the whole code. entry is the offset, from steps*32, of the
	// next instruction start carried over the last block boundary (matches
	// erigon's caller: pc = steps*32 + entry).
	tailStart := steps*32 + entry
	markTail(code, asmBits, tailStart)
	for p := 0; p < len(code); p++ {
		g := (want[p/64] >> (uint(p) % 64)) & 1
		a := (asmBits[p/64] >> (uint(p) % 64)) & 1
		if a != g {
			lo := (steps - 2) * 32
			if lo < 0 {
				lo = 0
			}
			t.Fatalf("pipeline byte %d: asm=%d generic=%d steps=%d entry=%d tailStart=%d tail=%x", p, a, g, steps, entry, tailStart, code[lo:])
		}
	}
}

func TestJumpdestBitmapSSE4Fixed(t *testing.T) {
	// block 1: JUMPDEST at 0, PUSH1 at 1 swallowing the JUMPDEST at 2;
	// block 2 starts fresh: JUMPDEST at 32 is a destination.
	code := make([]byte, 64)
	code[0] = jumpdestOp
	code[1] = 0x60 // PUSH1
	code[2] = jumpdestOp
	code[32] = jumpdestOp
	checkCode(t, code)
	asmBits, entry := asmBitmap(t, code)
	if asmBits[0]&(1<<0) == 0 || asmBits[0]&(1<<2) != 0 {
		t.Fatalf("block 1 bits wrong: %#x", asmBits[0])
	}
	if asmBits[0]&(1<<32) == 0 {
		t.Fatalf("block 2 bit 32 not set: %#x", asmBits[0])
	}
	_ = entry

	// block 1 opens with PUSH1 over bytes 0-1 so byte 1 is push data; the
	// entry into block 2 is 2, masking the JUMPDEST at byte 34.
	code2 := make([]byte, 64)
	code2[0] = 0x60
	code2[1] = jumpdestOp
	code2[32] = 0x60
	code2[33] = 0x02 // pushes over bytes 34-35
	code2[34] = jumpdestOp
	code2[35] = jumpdestOp
	code2[36] = jumpdestOp
	checkCode(t, code2)
	asmBits2, _ := asmBitmap(t, code2)
	// byte 33 is the push data of PUSH1 at 32; bytes 34-36 are instructions
	if asmBits2[0]&(1<<33) != 0 {
		t.Fatalf("byte 33 (push data) wrongly marked: %#x", asmBits2[0])
	}
	if asmBits2[0]&(1<<34) == 0 || asmBits2[0]&(1<<35) == 0 || asmBits2[0]&(1<<36) == 0 {
		t.Fatalf("bytes 34-36 not marked: %#x", asmBits2[0])
	}
}

func TestJumpdestBitmapSSE4Random(t *testing.T) {
	rng := rand.New(rand.NewSource(20261228))
	pool := []byte{0x00, 0x01, 0x5b, 0x5f, 0x60, 0x7f, 0x80, 0xff}
	for iter := 0; iter < 300; iter++ {
		n := 32 + 32*(iter%9) // 32..288 bytes, always whole steps
		code := make([]byte, n)
		for i := range code {
			code[i] = pool[rng.Intn(len(pool))]
		}
		// plant pushes crossing block boundaries deterministically
		for b := 32; b < n; b += 32 {
			if rng.Intn(2) == 0 {
				code[b-1] = 0x60 + byte(rng.Intn(4)) // PUSH1..PUSH4 crossing the boundary
			}
		}
		checkCode(t, code)
	}
}

func BenchmarkJumpdestBitmapSSE4(b *testing.B) {
	code := make([]byte, 1024)
	pattern := []byte{0x5b, 0x60, 0x01, 0x5b, 0x61, 0xff, 0x00, 0x01}
	for i := range code {
		code[i] = pattern[i%len(pattern)]
	}
	tab := newSse4TabInit()
	out := make([]byte, 4*(len(code)/32))
	ptr := (*uint64)(unsafe.Pointer(&out[0]))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		jumpdestBitmapSSE4(&code[0], 32, &tab[0], ptr)
	}
}
