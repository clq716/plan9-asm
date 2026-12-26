//go:build arm64 || plan9_record

package simd

import (
	"encoding/binary"
	"fmt"
	"math/bits"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

type portFn = func(metadata *[16]int8, hash int8) uint16

func refMatch(metadata *[16]int8, hash int8) (mask uint16) {
	for i, v := range metadata {
		if v == hash {
			mask |= 1 << i
		}
	}
	return mask
}

// refSWAR is the fastest plain Go version: exact zero-byte detection in two words.
func refSWAR(metadata *[16]int8, hash int8) uint16 {
	const low = 0x7f7f7f7f7f7f7f7f
	m := (*[16]byte)(unsafe.Pointer(metadata))
	h := uint64(uint8(hash)) * 0x0101010101010101
	a, b := binary.LittleEndian.Uint64(m[:8])^h, binary.LittleEndian.Uint64(m[8:])^h
	a = ^((a&low + low) | a | low) >> 7
	b = ^((b&low + low) | b | low) >> 7
	return uint16(a*0x0102040810204080>>56 | b*0x0102040810204080>>56<<8)
}

func portCheck(t *testing.T, rec *golden.Recorder, im golden.Impl[portFn], group string, m *[16]int8, hash int8) {
	t.Helper()
	c := rec.Case(im.Name, group, m, hash)
	got := im.Fn(m, hash)
	if want := refMatch(m, hash); got != want || refSWAR(m, hash) != want {
		t.Fatalf("%s %s %v hash=%d: got %#x want %#x swar %#x", im.Name, group, m, hash, got, want, refSWAR(m, hash))
	}
	c.Out(got)
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for v := 0; v < 256; v++ { // every hash; 0 is an empty slot, negative values are deleted ones
			hash := int8(v)
			group := fmt.Sprint("v", v/16)
			m := golden.New[[16]int8](v)
			for i := range m {
				m[i] = hash
			}
			portCheck(t, rec, im, group, m, hash)
			m = golden.New[[16]int8](v)
			for i := range m { // one bit off, never equal
				m[i] = hash ^ 1<<(i%8)
			}
			portCheck(t, rec, im, group, m, hash)
			m = golden.New[[16]int8](v)
			golden.Fill(rng, m[:])
			portCheck(t, rec, im, group, m, m[v%16])
		}
		for pos := 0; pos < 16; pos++ { // one match, one mismatch at every position
			hash := int8(rng.Uint32())
			one, other := golden.New[[16]int8](pos), golden.New[[16]int8](pos+1)
			for i := range one {
				one[i], other[i] = hash+int8(i)+1, hash
			}
			one[pos], other[pos] = hash, hash+1
			portCheck(t, rec, im, "position", one, hash)
			portCheck(t, rec, im, "position", other, hash)
		}
		for i := 0; i < 300; i++ {
			hash, set := int8(rng.Uint32()), uint16(rng.Uint32())
			m := golden.Off[int8](i%64, 16)
			for j := range m {
				if m[j] = int8(rng.Uint32()); set>>j&1 != 0 {
					m[j] = hash
				}
			}
			portCheck(t, rec, im, "random", (*[16]int8)(m), hash)
		}
	})
}

var portSink uint16

func BenchmarkPort(b *testing.B) {
	m := new([16]int8)
	golden.Fill(golden.NewRand(1), m[:])
	golden.Bench(b, impls, "throughput", 16, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			portSink += fn(m, int8(i))
		}
	})
	golden.Ref(b, "go", "throughput", 16, func(N int) {
		for i := 0; i < N; i++ {
			portSink += refSWAR(m, int8(i))
		}
	})
	golden.Ref(b, "loop", "throughput", 16, func(N int) {
		for i := 0; i < N; i++ {
			portSink += refMatch(m, int8(i))
		}
	})
	// The next hash depends on the previous mask, as in a probe loop.
	golden.Bench(b, impls, "latency", 16, func(fn portFn, N int) {
		h := 0
		for i := 0; i < N; i++ {
			h = bits.TrailingZeros16(fn(m, int8(h)))
		}
		portSink += uint16(h)
	})
	golden.Ref(b, "go", "latency", 16, func(N int) {
		h := 0
		for i := 0; i < N; i++ {
			h = bits.TrailingZeros16(refSWAR(m, int8(h)))
		}
		portSink += uint16(h)
	})
}
