//go:build arm64 || plan9_record

package compress_sse41

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"testing"
	"unsafe"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(chain *[8]uint32, block *[16]uint32, counter uint64, blen uint32, flags uint32, out *[16]uint32)

func portCase(t *testing.T, rec *golden.Recorder, im golden.Impl[portFn], group string, chain *[8]uint32, block *[16]uint32, counter uint64, blen, flags uint32, out *[16]uint32) {
	t.Helper()
	want := refCompress(chain, block, counter, blen, flags)
	var fast [16]uint32
	refUnrolled(chain, block, counter, blen, flags, &fast)
	if fast != want {
		t.Fatalf("%s: the two references disagree", group)
	}
	c := rec.Case(im.Name, group, chain, block, counter, blen, flags)
	im.Fn(chain, block, counter, blen, flags, out)
	if *out != want {
		t.Fatalf("%s %s: got %08x want %08x", im.Name, group, *out, want)
	}
	c.Out(out)
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		// Every pointer is next to an inaccessible page, before or behind.
		args := func(k int) (*[8]uint32, *[16]uint32, *[16]uint32) {
			chain, block, out := golden.New[[8]uint32](k), golden.New[[16]uint32](k/2), golden.New[[16]uint32](k/4)
			golden.Fill(rng, chain[:])
			golden.Fill(rng, block[:])
			return chain, block, out
		}
		for i := 0; i < 400; i++ {
			chain, block, out := args(i)
			portCase(t, rec, im, fmt.Sprint("random", i/20), chain, block, rng.Uint64(), rng.Uint32(), rng.Uint32(), out)
		}
		for i := 0; i < 64; i++ {
			chain, block, out := args(i)
			golden.FillEdge(rng, chain[:])
			golden.FillEdge(rng, block[:])
			counter := [...]uint64{0, 1, 1<<32 - 1, 1 << 32, 1<<63 - 1, 1 << 63, 1<<64 - 1}[i%7]
			portCase(t, rec, im, "extremes", chain, block, counter, uint32(i%65), uint32(1)<<(i%32), out)
		}
		// A single one-bit in every input bit.
		for i := 0; i < 512+256+64+64; i++ {
			chain, block, out := args(i)
			clear(chain[:])
			clear(block[:])
			var counter, params uint64
			switch {
			case i < 512:
				block[i/32] = 1 << (i % 32)
			case i < 768:
				chain[(i-512)/32] = 1 << (i % 32)
			case i < 832:
				counter = 1 << (i - 768)
			default:
				params = 1 << (i - 832)
			}
			portCase(t, rec, im, fmt.Sprint("onebit", i/64), chain, block, counter, uint32(params), uint32(params>>32), out)
		}
		// out over the block, over the chain and up to 15 words away from it.
		for i := 0; i < 40; i++ {
			chain, block, _ := args(i)
			portCase(t, rec, im, "out=block", chain, block, rng.Uint64(), 64, rng.Uint32(), block)
			_, block, _ = args(i)
			mem := golden.Place[uint32](i, 32)
			golden.Fill(rng, mem)
			at := i % 25
			portCase(t, rec, im, "out=chain", (*[8]uint32)(mem[at:]), block, rng.Uint64(), 64, rng.Uint32(), (*[16]uint32)(mem[min(at, 16):]))
		}
		// Addresses that are not a multiple of 16 or 64.
		for i := 0; i < 16; i++ {
			a, b, c := golden.Off[uint32](4*i, 8), golden.Off[uint32](4*((i*5+1)%16), 16), golden.Off[uint32](4*((i*7+3)%16), 16)
			golden.Fill(rng, a)
			golden.Fill(rng, b)
			portCase(t, rec, im, "offset", (*[8]uint32)(a), (*[16]uint32)(b), rng.Uint64(), 64, rng.Uint32(), (*[16]uint32)(c))
		}
	})
}

// TestPortDigest hashes one-block messages, for which the root node is a
// single compression.
func TestPortDigest(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for _, v := range []struct{ msg, want string }{
			{"", "af1349b9f5f9a1a6a0404dea36dcc9499bcb25c9adc112b7cc9a93cae41f3262"}, // official test vector
			{"abc", "6437b3ac38465133ffb63b75273a8db548c558465d79db03fd359c6cd5bd9d85"},
		} {
			var block, out [16]uint32
			copy((*[64]byte)(unsafe.Pointer(&block))[:], v.msg)
			im.Fn(&refIV, &block, 0, uint32(len(v.msg)), 1|2|8, &out) // CHUNK_START, CHUNK_END, ROOT
			var sum []byte
			for _, x := range out[:8] {
				sum = binary.LittleEndian.AppendUint32(sum, x)
			}
			if got := hex.EncodeToString(sum); got != v.want {
				t.Fatalf("%s: BLAKE3(%q) = %s, want %s", im.Name, v.msg, got, v.want)
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	var chain [8]uint32
	var block, out [16]uint32
	golden.Fill(golden.NewRand(1), block[:])
	golden.Bench(b, impls, "one", 64, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&chain, &block, uint64(i), 64, 0, &out)
		}
	})
	golden.Ref(b, "go", "one", 64, func(N int) {
		for i := 0; i < N; i++ {
			refUnrolled(&chain, &block, uint64(i), 64, 0, &out)
		}
	})
	// Each call needs the result of the previous one, as in a chunk.
	golden.Bench(b, impls, "chained", 64, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&chain, &block, uint64(i), 64, 0, &out)
			chain = [8]uint32(out[:8])
		}
	})
	golden.Ref(b, "go", "chained", 64, func(N int) {
		for i := 0; i < N; i++ {
			refUnrolled(&chain, &block, uint64(i), 64, 0, &out)
			chain = [8]uint32(out[:8])
		}
	})
}
