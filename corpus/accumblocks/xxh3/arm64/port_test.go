//go:build arm64 || plan9_record

package xxh3

import (
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

type portFn = func(acc *[8]u64, data, key unsafe.Pointer, blocks u64)

// refStripe and refBlocks follow XXH3_accumulate_512, XXH3_scrambleAcc and
// XXH3_hashLong_internal_loop of the XXH3 specification.
func refStripe(acc *[8]uint64, data, key []byte) {
	for i := range acc {
		d := binary.LittleEndian.Uint64(data[8*i:])
		x := d ^ binary.LittleEndian.Uint64(key[8*i:])
		acc[i^1] += d
		acc[i] += x & 0xffffffff * (x >> 32)
	}
}

func refBlocks(acc *[8]uint64, data, key []byte) {
	for ; len(data) > 0; data = data[1024:] {
		for n := 0; n < 16; n++ {
			refStripe(acc, data[64*n:], key[8*n:])
		}
		for i := range acc {
			a := acc[i]
			a ^= a >> 47
			a ^= binary.LittleEndian.Uint64(key[128+8*i:])
			acc[i] = a * 0x9e3779b1
		}
	}
}

// refFast is refBlocks with the lanes unrolled and without bounds checks.
func refFast(acc *[8]uint64, data, key unsafe.Pointer, blocks int) {
	stripe := func(p, k unsafe.Pointer) {
		d, s := (*[8]uint64)(p), (*[8]uint64)(k)
		for i := 0; i < 8; i += 2 {
			x, y := d[i]^s[i], d[i+1]^s[i+1]
			acc[i] += d[i+1] + uint64(uint32(x))*(x>>32)
			acc[i+1] += d[i] + uint64(uint32(y))*(y>>32)
		}
	}
	for ; blocks > 0; blocks-- {
		for i := 0; i < 16; i++ {
			stripe(unsafe.Add(data, 64*i), unsafe.Add(key, 8*i))
		}
		s := (*[8]uint64)(unsafe.Add(key, 128))
		for i, a := range acc {
			acc[i] = (a ^ a>>47 ^ s[i]) * 0x9e3779b1
		}
		data = unsafe.Add(data, 1024)
	}
}

// portWords have halves at the extremes of the 32-bit multiplication.
var portWords = [8]uint64{0, ^uint64(0), 1 << 63, 1 << 31, 1 << 32, 0xffffffff, 0xffffffff00000000, 0x7fffffff80000001}

func portFill64(rng *rand.Rand, b []byte) {
	for i := 0; i < len(b); i += 8 {
		binary.LittleEndian.PutUint64(b[i:], portWords[rng.Uint32()%8])
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, blocks := range []int{1, 2, 3, 4, 7, 16} {
			for k := 0; k < 12; k++ {
				data, key := golden.Place[byte](k, 1024*blocks), golden.Place[byte](k/2, 192)
				acc := golden.New[[8]uint64](k)
				golden.Fill(rng, data)
				golden.Fill(rng, key)
				golden.Fill(rng, acc[:])
				switch k % 6 {
				case 2: // all products and sums at their maximum
					for i := range data {
						data[i] = 0xff
					}
					clear(key)
				case 3: // words of all zeros, all ones and single bits
					portFill64(rng, data)
				case 4: // no products: only the data sum
					for i := range key {
						key[i] = 0x5a
					}
					for i := range data {
						data[i] = 0x5a
					}
				case 5:
					portFill64(rng, data)
					portFill64(rng, key)
				}
				if k >= 6 && k%2 == 0 { // not aligned to 8 bytes
					data = golden.Off[byte](k%16+1, 1024*blocks)
					golden.Fill(rng, data)
					key = golden.Off[byte](k%16-1, 192)
					golden.Fill(rng, key)
				}
				want := *acc
				refBlocks(&want, data, key)
				c := rec.Case(im.Name, fmt.Sprint("blocks", blocks), data, key, acc)
				im.Fn(acc, unsafe.Pointer(unsafe.SliceData(data)), unsafe.Pointer(unsafe.SliceData(key)), u64(blocks))
				if *acc != want {
					t.Fatalf("%s blocks=%d k=%d: got %x want %x", im.Name, blocks, k, *acc, want)
				}
				c.Out(acc)
			}
		}
	})
}

func TestRefFast(t *testing.T) {
	rng := golden.NewRand(2)
	data, key := make([]byte, 3072), make([]byte, 192)
	golden.Fill(rng, data)
	golden.Fill(rng, key)
	var a, b [8]uint64
	refBlocks(&a, data, key)
	refFast(&b, unsafe.Pointer(&data[0]), unsafe.Pointer(&key[0]), 3)
	if a != b {
		t.Fatalf("%x and %x", a, b)
	}
}

func BenchmarkPort(b *testing.B) {
	var acc [8]uint64
	key := make([]byte, 192)
	golden.Fill(golden.NewRand(3), key)
	for _, blocks := range []int{1, 2, 4, 64, 1024} {
		n := 1024 * blocks
		data := make([]byte, n)
		golden.Fill(golden.NewRand(4), data)
		d, k := unsafe.Pointer(&data[0]), unsafe.Pointer(&key[0])
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(&acc, d, k, u64(blocks))
			}
		})
		golden.Ref(b, "go", label, n, func(N int) {
			for i := 0; i < N; i++ {
				refFast(&acc, d, k, blocks)
			}
		})
		if portOther != nil {
			golden.Ref(b, "asm:other", label, n, func(N int) {
				for i := 0; i < N; i++ {
					portOther(&acc, d, k, u64(blocks))
				}
			})
		}
	}
}
