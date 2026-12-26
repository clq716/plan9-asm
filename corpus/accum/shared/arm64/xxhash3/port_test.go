//go:build arm64 || plan9_record

package xxhash3

import (
	"encoding/binary"
	"fmt"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

type portFn = func(acc *[8]uint64, xinput, xsecret unsafe.Pointer, len uintptr)

// refStripe and refAccum follow XXH3_accumulate_512, XXH3_scrambleAcc and
// XXH3_hashLong_internal_loop of the XXH3 specification.
func refStripe(acc *[8]uint64, data, key []byte) {
	for i := range acc {
		d := binary.LittleEndian.Uint64(data[8*i:])
		x := d ^ binary.LittleEndian.Uint64(key[8*i:])
		acc[i^1] += d
		acc[i] += x & 0xffffffff * (x >> 32)
	}
}

func refAccum(acc *[8]uint64, data, key []byte) {
	if len(data) == 0 {
		return
	}
	last := data[len(data)-64:]
	for len(data) > 1024 {
		for n := 0; n < 16; n++ {
			refStripe(acc, data[64*n:], key[8*n:])
		}
		for i := range acc {
			a := acc[i]
			a ^= a >> 47
			a ^= binary.LittleEndian.Uint64(key[128+8*i:])
			acc[i] = a * 0x9e3779b1
		}
		data = data[1024:]
	}
	for n := 0; 64*(n+1) < len(data); n++ {
		refStripe(acc, data[64*n:], key[8*n:])
	}
	refStripe(acc, last, key[121:])
}

// refFast is refAccum with the lanes unrolled and without bounds checks.
func refFast(acc *[8]uint64, data, key unsafe.Pointer, n uint64) {
	stripe := func(p, k unsafe.Pointer) {
		d, s := (*[8]uint64)(p), (*[8]uint64)(k)
		for i := 0; i < 8; i += 2 {
			x, y := d[i]^s[i], d[i+1]^s[i+1]
			acc[i] += d[i+1] + uint64(uint32(x))*(x>>32)
			acc[i+1] += d[i] + uint64(uint32(y))*(y>>32)
		}
	}
	for ; n > 1024; n -= 1024 {
		for i := 0; i < 16; i++ {
			stripe(unsafe.Add(data, 64*i), unsafe.Add(key, 8*i))
		}
		s := (*[8]uint64)(unsafe.Add(key, 128))
		for i, a := range acc {
			acc[i] = (a ^ a>>47 ^ s[i]) * 0x9e3779b1
		}
		data = unsafe.Add(data, 1024)
	}
	k := key
	for ; n > 64; n -= 64 {
		stripe(data, k)
		data, k = unsafe.Add(data, 64), unsafe.Add(k, 8)
	}
	stripe(unsafe.Add(data, int(n)-64), unsafe.Add(key, 121))
}

func TestPort(t *testing.T) {
	// 64 and every remainder of a stripe, every stripe count of a block, and
	// both sides of the scramble after one, two, three and eight blocks.
	lens := []int{0}
	for n := 64; n <= 200; n++ {
		lens = append(lens, n)
	}
	for n := 241; n <= 3300; n += 61 {
		lens = append(lens, n)
	}
	for _, b := range []int{256, 512, 1024, 2048, 3072, 8192} {
		lens = append(lens, b-1, b, b+1, b+63, b+64, b+65)
	}
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range lens {
			for k := 0; k < 6; k++ {
				data, key := golden.Place[byte](k, n), golden.Place[byte](k/2, 192)
				acc := golden.New[[8]uint64](k)
				golden.Fill(rng, data)
				golden.Fill(rng, key)
				golden.Fill(rng, acc[:])
				switch k {
				case 2: // all products and sums at their maximum
					for i := range data {
						data[i] = 0xff
					}
					clear(key)
				case 3: // words of all zeros, all ones and single bits
					words := unsafe.Slice((*uint64)(unsafe.Pointer(unsafe.SliceData(data))), n/8)
					for i := range words {
						words[i] = [8]uint64{0, ^uint64(0), 1 << 63, 1 << 31, 1 << 32, 0xffffffff, 0xffffffff00000000, 0x7fffffff80000001}[rng.Uint32()%8]
					}
				case 4: // no products: only the data sum
					for i := range key {
						key[i] = 0x5a
					}
					for i := range data {
						data[i] = 0x5a
					}
				}
				want := *acc
				refAccum(&want, data, key)
				c := rec.Case(im.Name, fmt.Sprint("n", n), data, key, acc)
				im.Fn(acc, unsafe.Pointer(unsafe.SliceData(data)), unsafe.Pointer(unsafe.SliceData(key)), uintptr(n))
				if *acc != want {
					t.Fatalf("%s n=%d k=%d: got %x want %x", im.Name, n, k, *acc, want)
				}
				c.Out(acc)
			}
		}
	})
}

// TestPortOffset puts key and data at every byte offset within 64 bytes: no
// alignment is required, and the hash functions pass keys derived from user data.
func TestPortOffset(t *testing.T) {
	if testing.Short() {
		t.Skip("short")
	}
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(5)
		for off := range 64 {
			for _, o := range [][2]int{{off, 0}, {0, off}, {off, off}, {off, rng.IntN(64)}} {
				for _, n := range []int{64 + rng.IntN(64), 129 + rng.IntN(900), 1025 + rng.IntN(1100)} {
					if im.Name == "sse2" { // the original faults if n > 1024 and the key is not 16-byte aligned
						o[0] &^= 15
					}
					key, data := golden.Off[byte](o[0], 192), golden.Off[byte](o[1], n)
					golden.Fill(rng, key)
					golden.Fill(rng, data)
					var acc [8]uint64
					golden.Fill(rng, acc[:])
					want := acc
					refAccum(&want, data, key)
					im.Fn(&acc, unsafe.Pointer(&data[0]), unsafe.Pointer(&key[0]), uintptr(n))
					if acc != want {
						t.Fatalf("%s n=%d key+%d data+%d: got %x want %x", im.Name, n, o[0], o[1], acc, want)
					}
				}
			}
		}
	})
}

func TestRefFast(t *testing.T) {
	rng := golden.NewRand(2)
	data, key := make([]byte, 4097), make([]byte, 192)
	golden.Fill(rng, data)
	golden.Fill(rng, key)
	for _, n := range []int{64, 65, 1000, 1024, 1025, 4097} {
		var a, b [8]uint64
		refAccum(&a, data[:n], key)
		refFast(&b, unsafe.Pointer(&data[0]), unsafe.Pointer(&key[0]), uint64(n))
		if a != b {
			t.Fatalf("n=%d: %x and %x", n, a, b)
		}
	}
}

func BenchmarkPort(b *testing.B) {
	var acc [8]uint64
	key := make([]byte, 192)
	golden.Fill(golden.NewRand(3), key)
	for _, n := range []int{64, 256, 1024, 65536, 1 << 20} {
		data := make([]byte, n)
		golden.Fill(golden.NewRand(4), data)
		d, k := unsafe.Pointer(&data[0]), unsafe.Pointer(&key[0])
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(&acc, d, k, uintptr(n))
			}
		})
		golden.Ref(b, "go", label, n, func(N int) {
			for i := 0; i < N; i++ {
				refFast(&acc, d, k, uint64(n))
			}
		})
		if portOther != nil {
			golden.Ref(b, "asm:other", label, n, func(N int) {
				for i := 0; i < N; i++ {
					portOther(&acc, d, k, uint64(n))
				}
			})
		}
	}
}
