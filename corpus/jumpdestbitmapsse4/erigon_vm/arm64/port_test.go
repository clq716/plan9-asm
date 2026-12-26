//go:build arm64 || plan9_record

package vm

import (
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

type portFn = func(code *byte, steps int, tab *byte, out *uint64) (entry int)

// portTab returns the scratch table that the amd64 version expects. Its four sub-tables
// map an offset to 0x78 or 0x80 plus an offset; the function writes the first
// entries in each step, the constant ones behind them are set here.
func portTab() *[384]byte {
	t := new([384]byte)
	for _, s := range []struct{ base, first, bias int }{{0, 16, 0x80}, {48, 32, 0x80}, {96, 8, 0x78}, {144, 8, 0x78}} {
		for i := s.first; i < 40; i++ {
			t[s.base+i] = byte(s.bias + i - s.first)
		}
	}
	return t
}

// refJumpdest walks the instructions one by one.
func refJumpdest(code []byte, out []uint32) int {
	clear(out)
	pc := 0
	for pc < len(code) {
		op := code[pc]
		if op == 0x5b {
			out[pc/32] |= 1 << (pc % 32)
		}
		pc++
		if op >= 0x60 && op <= 0x7f {
			pc += int(op) - 0x5f
		}
	}
	return pc - len(code)
}

// portCode fills code with a mix of bytes selected by k.
func portCode(rng *rand.Rand, k int, code []byte) {
	golden.Fill(rng, code)
	for i, v := range code {
		u := rng.Uint32()
		switch k % 6 {
		case 1: // the bytes next to each limit
			code[i] = [...]byte{0x5a, 0x5b, 0x5c, 0x5f, 0x60, 0x7f, 0x80, 0xff}[u%8]
		case 2: // short pushes, long chains of instructions
			code[i] = [...]byte{0x5b, 0x5b, 0x5b, 0x60, 0x61, 0x62, 0x00, 0x5b}[u%8]
		case 3: // few pushes of any length
			if code[i] = 0x5b; u%16 == 0 {
				code[i] = 0x60 + v&31
			}
		case 4: // like real contracts
			if u%4 != 0 {
				code[i] = [...]byte{0x5b, 0x60, 0x60, 0x61, 0x73, 0x80, 0x57, 0x01}[v&7]
			}
		case 5: // no push at all
			if code[i] = v; v >= 0x60 && v < 0x80 {
				code[i] = 0x5b
			}
		}
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		tab := portTab()
		run := func(group string, k int, code []byte) {
			steps := len(code) / 32
			out, want := golden.Place[uint32](k, steps), make([]uint32, steps)
			next := refJumpdest(code, want)
			p, q := &code[0], (*uint64)(unsafe.Pointer(&out[0]))
			c := rec.Case(im.Name, group, code)
			got := im.Fn(p, steps, &tab[0], q)
			if d := golden.Diff(out, want); d != "" || got != next {
				t.Fatalf("%s %s: next %d want %d, %s\n%x", im.Name, group, got, next, d, code)
			}
			c.Out(out, got)
		}
		for steps := 1; steps <= 12; steps++ {
			for k := 0; k < 24; k++ {
				code := golden.Place[byte](k/6, 32*steps)
				portCode(rng, k, code)
				run(fmt.Sprint("steps", steps), k, code)
			}
		}
		// Every push at every position, among JUMPDESTs.
		for n := 1; n <= 32; n++ {
			for pos := 0; pos < 32; pos++ {
				code := golden.Place[byte](pos, 96)
				for i := range code {
					code[i] = 0x5b
				}
				code[pos] = byte(0x5f + n)
				run(fmt.Sprint("push", n), pos, code)
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(2)
	tab := portTab()
	for _, steps := range []int{1, 8, 768} { // 768 steps are the largest contract, 24 KB
		label, bytes := fmt.Sprint("bytes=", 32*steps), 32*steps
		const variants = 16
		code, out := make([]byte, variants*bytes), make([]uint32, steps+1)
		portCode(rng, 4, code)
		q := (*uint64)(unsafe.Pointer(&out[0]))
		golden.Bench(b, impls, label, bytes, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(&code[i%variants*bytes], steps, &tab[0], q)
			}
		})
		golden.Ref(b, "go", label, bytes, func(N int) {
			bits := make([]uint64, (steps+1)/2)
			for i := 0; i < N; i++ {
				goJumpdest(code[i%variants*bytes:][:bytes], bits)
			}
		})
		golden.Ref(b, "go-nopush", label, bytes, func(N int) {
			bits, plain := make([]uint64, (steps+1)/2), make([]byte, bytes)
			for i := 0; i < N; i++ {
				goJumpdest(plain, bits)
			}
		})
	}
}

// goJumpdest is the best plain Go version found: it looks for bytes 0x5b and 0x60..0x7f
// eight at a time and visits only those.
func goJumpdest(code []byte, bits []uint64) {
	const ones = 0x0101010101010101
	clear(bits)
	for pc := 0; pc < len(code); {
		if len(code)-pc >= 8 {
			v := binary.LittleEndian.Uint64(code[pc:])
			x := v ^ 0x5b*ones
			if (x-ones)&^x&(0x80*ones) == 0 && ^v>>7&(v>>6)&(v>>5)&ones == 0 {
				pc += 8
				continue
			}
		}
		op := code[pc]
		if op == 0x5b {
			bits[pc/64] |= 1 << (pc % 64)
		}
		pc++
		if op-0x60 < 32 {
			pc += int(op) - 0x5f
		}
	}
}
