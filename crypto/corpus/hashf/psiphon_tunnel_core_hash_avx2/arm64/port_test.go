//go:build arm64 || plan9_record

package hash_avx2

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"testing"
	"unsafe"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(input *[8192]byte, length, counter uint64, flags uint32, key *[8]uint32, out *[64]uint32, chain *[8]uint32)

// refHashF is what the amd64 version computes, lane after lane: blocks 0 to
// last of every chunk, whatever length says.
func refHashF(input *[8192]byte, length, counter uint64, flags uint32, key *[8]uint32) (out [64]uint32, chain [8]uint32) {
	end := max(length, 1) - 1 // the last valid byte
	last := 15
	if end < 1024 {
		last = int(end / 64)
	}
	for i := 0; i < 8; i++ {
		cv := *key
		for b := 0; b <= last; b++ {
			if uint64(i) == end/1024 && uint64(b) == end%1024/64 {
				chain = cv
			}
			var block [16]uint32
			for j := range block {
				block[j] = binary.LittleEndian.Uint32(input[1024*i+64*b+4*j:])
			}
			f := flags
			if b == 0 {
				f |= 1
			}
			if b == 15 {
				f |= 2
			}
			h := refCompress(&cv, &block, counter+uint64(i), 64, f)
			copy(cv[:], h[:8])
		}
		for j, x := range cv {
			out[8*j+i] = x
		}
	}
	return
}

// refHashFGo is the plain Go version of zeebo/blake3 (CC0-1.0),
// internal/alg/hash/hash_pure. It stops at length and leaves the lanes of
// incomplete chunks alone or in another state.
func refHashFGo(input *[8192]byte, length, counter uint64, flags uint32, key *[8]uint32, out *[64]uint32, chain *[8]uint32) {
	var tmp [16]uint32
	for i := uint64(0); 1024*i < length && i < 8; i++ {
		bchain := *key
		bflags := flags | 1
		start := 1024 * i
		for n := uint64(0); n < 16; n++ {
			if n == 15 {
				bflags |= 2
			}
			if start+64*n >= length {
				break
			}
			if start+64+64*n >= length {
				*chain = bchain
			}
			blockPtr := (*[16]uint32)(unsafe.Pointer(&input[1024*i+64*n]))
			refUnrolled(&bchain, blockPtr, counter, 64, bflags, &tmp)
			bchain = *(*[8]uint32)(tmp[0:8])
			bflags = flags
		}
		out[i+0] = bchain[0]
		out[i+8] = bchain[1]
		out[i+16] = bchain[2]
		out[i+24] = bchain[3]
		out[i+32] = bchain[4]
		out[i+40] = bchain[5]
		out[i+48] = bchain[6]
		out[i+56] = bchain[7]
		counter++
	}
}

func portCase(t *testing.T, rec *golden.Recorder, im golden.Impl[portFn], group string, input *[8192]byte, length, counter uint64, flags uint32, key *[8]uint32, out *[64]uint32, chain *[8]uint32) {
	t.Helper()
	want, wantChain := refHashF(input, length, counter, flags, key)
	if length > 0 { // the plain Go version agrees where its result has a meaning
		var g [64]uint32
		var gc [8]uint32
		refHashFGo(input, length, counter, flags, key, &g, &gc)
		for i := range g {
			if uint64(i%8) < length/1024 && g[i] != want[i] {
				t.Fatalf("%s: the two references disagree", group)
			}
		}
		if gc != wantChain {
			t.Fatalf("%s: the two references disagree about chain", group)
		}
	}
	c := rec.Case(im.Name, group, input, length, counter, flags, key)
	im.Fn(input, length, counter, flags, key, out, chain)
	if d := golden.Diff(out[:], want[:]); d != "" {
		t.Fatalf("%s %s length=%d: %s", im.Name, group, length, d)
	}
	if *chain != wantChain {
		t.Fatalf("%s %s length=%d: chain %08x want %08x", im.Name, group, length, *chain, wantChain)
	}
	c.Out(out, chain)
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		// Every pointer is next to an inaccessible page, before or behind.
		args := func(k int) (input *[8192]byte, key *[8]uint32, out *[64]uint32, chain *[8]uint32) {
			input, key = golden.New[[8192]byte](k), golden.New[[8]uint32](k/2)
			out, chain = golden.New[[64]uint32](k/4), golden.New[[8]uint32](k/8)
			golden.Fill(rng, input[:])
			golden.Fill(rng, key[:])
			return
		}
		for i := 0; i < 4; i++ {
			input, key, out, chain := args(i)
			portCase(t, rec, im, "full", input, 8192, rng.Uint64(), rng.Uint32(), key, out, chain)
		}
		// Every block of the first chunk, then lengths around the ends of
		// blocks and chunks and at random.
		k := 0
		do := func(group string, n uint64) {
			input, key, out, chain := args(k)
			portCase(t, rec, im, group, input, n, rng.Uint64(), uint32(k)<<4, key, out, chain)
			k++
		}
		for _, n := range []uint64{0, 1, 63, 64, 65, 128, 129, 1023, 1024, 1025, 1088, 1089, 2047, 2048, 2049, 7168, 7169, 8128, 8129, 8191} {
			do(fmt.Sprint("length", n), n)
		}
		for b := uint64(0); b < 16; b++ {
			do(fmt.Sprint("block", b), 64*b+1+rng.Uint64N(64))
		}
		for i := uint64(1); i < 8; i++ {
			do(fmt.Sprint("chunk", i), 1024*i+1+rng.Uint64N(1024))
		}
		// The chunk number carries from the low into the high word in every
		// lane, and wraps around at 2^64.
		for i := uint64(0); i < 9; i++ {
			input, key, out, chain := args(int(i))
			portCase(t, rec, im, "counter", input, 60, uint64(rng.Uint32())<<32-i, 0, key, out, chain)
			input, key, out, chain = args(int(i))
			portCase(t, rec, im, "wrap", input, 60, -i, 0, key, out, chain)
		}
		for i := 0; i < 32; i++ {
			input, key, out, chain := args(i)
			portCase(t, rec, im, "flags", input, 64, 1<<(2*i), 1<<i, key, out, chain)
			input, key, out, chain = args(i)
			golden.FillEdge(rng, (*[2048]uint32)(unsafe.Pointer(input))[:])
			golden.FillEdge(rng, key[:])
			portCase(t, rec, im, "extremes", input, 128, 0, 0, key, out, chain)
		}
		// One word in one lane, all others zero.
		for i := 0; i < 128; i += 3 {
			input, key, out, chain := args(i)
			clear(input[:])
			input[1024*(i/16)+4*(i%16)+i%4] = 1 << (i % 8)
			portCase(t, rec, im, "oneword", input, 1, 0, 0, key, out, chain)
		}
		// out over an input, chain over key, unaligned addresses.
		for i := 0; i < 8; i++ {
			input, key, out, chain := args(i)
			portCase(t, rec, im, "out=input", input, 256, 7, 0, key, (*[64]uint32)(unsafe.Pointer(&input[1016*i])), chain)
			input, key, out, chain = args(i)
			portCase(t, rec, im, "chain=key", input, 192, 7, 0, key, out, key)
			mem := golden.Place[uint32](i, 80)
			golden.Fill(rng, mem)
			portCase(t, rec, im, "out=key", input, 192, 7, 0, (*[8]uint32)(mem[9*i:]), (*[64]uint32)(mem[2*i:]), chain)
			_, key, _, _ = args(i)
			portCase(t, rec, im, "offset", (*[8192]byte)(golden.Off[byte](2*i+1, 8192)), 100, 7, 0, key, (*[64]uint32)(golden.Off[uint32](4*i, 64)), chain)
		}
	})
}

// TestPortDigest hashes an 8 KiB message: eight chunks and a tree of parents.
func TestPortDigest(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		var input [8192]byte
		for i := range input {
			input[i] = byte(i % 251)
		}
		var out [64]uint32
		var chain [8]uint32
		im.Fn(&input, 8192, 0, 0, &refIV, &out, &chain)
		var nodes [8][8]uint32
		for i, x := range out {
			nodes[i%8][i/8] = x
		}
		for n := 8; n > 1; n /= 2 {
			flags := uint32(4) // PARENT
			if n == 2 {
				flags |= 8 // ROOT
			}
			for i := 0; i < n/2; i++ {
				var block [16]uint32
				copy(block[:8], nodes[2*i][:])
				copy(block[8:], nodes[2*i+1][:])
				h := refCompress(&refIV, &block, 0, 64, flags)
				copy(nodes[i][:], h[:8])
			}
		}
		var sum []byte
		for _, x := range nodes[0] {
			sum = binary.LittleEndian.AppendUint32(sum, x)
		}
		// test_vectors.json of the BLAKE3 repository, input_len 8192
		if got, want := hex.EncodeToString(sum), "aae792484c8efe4f19e2ca7d371d8c467ffb10748d8a5a1ae579948f718a2a63"; got != want {
			t.Fatalf("%s: BLAKE3 of 8192 bytes = %s, want %s", im.Name, got, want)
		}
	})
}

func BenchmarkPort(b *testing.B) {
	var input [8192]byte
	var out [64]uint32
	var chain [8]uint32
	golden.Fill(golden.NewRand(1), input[:])
	for _, n := range []uint64{8192, 4096, 1024, 64} {
		label := fmt.Sprint("length=", n)
		golden.Bench(b, impls, label, int(n), func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(&input, n, 0, 0, &refIV, &out, &chain)
			}
		})
		golden.Ref(b, "go", label, int(n), func(N int) {
			for i := 0; i < N; i++ {
				refHashFGo(&input, n, 0, 0, &refIV, &out, &chain)
			}
		})
	}
}
