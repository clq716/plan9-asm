package xxhash

// Digest layout and primes copied from upstream xxhash implementations
// (cespare/xxhash and klauspost/compress zstd/internal/xxhash share the
// first-four-uint64 Digest layout the assembly reads/writes). The streaming
// reference replicates the upstream writeBlocks round math.

import (
	"encoding/binary"
	"math/bits"
	"testing"
)

const (
	prime1V uint64 = 11400714785074694791
	prime2V uint64 = 14029467366897019727
	prime3V uint64 = 1609587929392839161
	prime4V uint64 = 9650029242287828579
	prime5V uint64 = 2870177450012600261
)

// primes is referenced by the assembly.
var primes = [...]uint64{prime1V, prime2V, prime3V, prime4V, prime5V}

type Digest struct {
	v1    uint64
	v2    uint64
	v3    uint64
	v4    uint64
	total uint64
	mem   [32]byte
	n     int
}

func newDigest() *Digest {
	return &Digest{
		v1: primes[0] + primes[1],
		v2: primes[1] + primes[2],
		v3: 0 - primes[0],
		v4: primes[0] - primes[1],
	}
}

func xxRound(acc, x uint64) uint64 {
	acc += x * prime2V
	acc = bits.RotateLeft64(acc, 31)
	acc *= prime1V
	return acc
}

// refWriteBlocks replicates the block loop of upstream xxhash update():
// consume whole 32-byte blocks, update v1..v4, return the consumed length.
func refWriteBlocks(s *Digest, b []byte) int {
	v1, v2, v3, v4 := s.v1, s.v2, s.v3, s.v4
	n := len(b) / 32 * 32
	for i := 0; i+32 <= n; i += 32 {
		v1 = xxRound(v1, binary.LittleEndian.Uint64(b[i:i+8]))
		v2 = xxRound(v2, binary.LittleEndian.Uint64(b[i+8:i+16]))
		v3 = xxRound(v3, binary.LittleEndian.Uint64(b[i+16:i+24]))
		v4 = xxRound(v4, binary.LittleEndian.Uint64(b[i+24:i+32]))
	}
	s.v1, s.v2, s.v3, s.v4 = v1, v2, v3, v4
	return n
}

func TestWriteBlocks(t *testing.T) {
	for _, n := range []int{32, 64, 96, 100, 200, 1024} {
		b := make([]byte, n)
		for i := range b {
			b[i] = byte(i * 13 % 256)
		}
		s := newDigest()
		ref := newDigest()
		got := writeBlocks(s, b)
		want := refWriteBlocks(ref, b)
		if got != want {
			t.Fatalf("n=%d: consumed = %d, want %d", n, got, want)
		}
		if s.v1 != ref.v1 || s.v2 != ref.v2 || s.v3 != ref.v3 || s.v4 != ref.v4 {
			t.Fatalf("n=%d: state mismatch: got {%#x %#x %#x %#x}, want {%#x %#x %#x %#x}", n, s.v1, s.v2, s.v3, s.v4, ref.v1, ref.v2, ref.v3, ref.v4)
		}
		// the state must be usable for a second call
		b2 := make([]byte, 96)
		copy(b2, b)
		got2 := writeBlocks(s, b2)
		want2 := refWriteBlocks(ref, b2)
		if got2 != want2 || s.v1 != ref.v1 {
			t.Fatalf("n=%d: second call mismatch", n)
		}
	}
}

func BenchmarkWriteBlocks(b *testing.B) {
	s := newDigest()
	buf := make([]byte, 32)
	b.SetBytes(32)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		writeBlocks(s, buf)
	}
}