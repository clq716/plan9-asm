//go:build arm64 || plan9_record

package poly1305

import (
	"encoding/binary"
	"math/big"
	"math/rand/v2"
	"testing"

	"plan9asm/crypto/internal/golden"
)

// portSweepWord returns 0, all ones, 2^k, 2^k-1, -2^k, all ones or zeros in some 26-bit limbs, or a random number.
func portSweepWord(r *rand.Rand) uint64 {
	k := uint(r.IntN(64))
	limbs := uint64(1<<26-1) << (k % 3 * 26)
	return []uint64{0, ^uint64(0), 1 << k, 1<<k - 1, -(1 << k), limbs, ^limbs, r.Uint64()}[r.IntN(8)]
}

// portSweepAim changes the last 16 bytes of m so that the accumulator, h before m, ends next to 0, p or a
// multiple of 2^64. It gives up if r has no inverse or no such block is found.
func portSweepAim(rng *rand.Rand, h *big.Int, r [2]uint64, m []byte) {
	inverse := new(big.Int).ModInverse(toInt(r[0], r[1]), prime)
	if inverse == nil {
		return
	}
	last := len(m) - 16
	h = refBlocks(h, r, m[:last])
	for range 20 {
		v := toInt(0, rng.Uint64()&-rng.Uint64N(2), rng.Uint64N(4))
		v.Mul(v.Add(v, big.NewInt(rng.Int64N(13)-6)), inverse).Sub(v, h).Mod(v, prime)
		if v.Sub(v, new(big.Int).Lsh(big.NewInt(1), 128)); v.Sign() >= 0 && v.BitLen() <= 128 {
			w := toWords(v)
			binary.LittleEndian.PutUint64(m[last:], w[0])
			binary.LittleEndian.PutUint64(m[last+8:], w[1])
			return
		}
	}
}

// TestPortSweep compares accumulators, multipliers and messages with extreme limbs with math/big.
func TestPortSweep(t *testing.T) {
	if testing.Short() {
		t.Skip("the recorded inputs are enough for the mutants")
	}
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		r := golden.NewRand(2024)
		for i := range 1500 {
			n := []int{16 * r.IntN(12), 256 + 16*r.IntN(12), r.IntN(1000)}[i%3]
			msg := golden.Place[byte](i, n)
			for j := range msg {
				msg[j] = byte(portSweepWord(r) >> 56)
			}
			if i%2 == 0 {
				for j := 0; j+8 <= n; j += 8 {
					binary.LittleEndian.PutUint64(msg[j:], portSweepWord(r))
				}
			}
			mul := [2]uint64{portSweepWord(r) & 0x0ffffffc0fffffff, portSweepWord(r) & 0x0ffffffc0ffffffc}
			s := golden.New[macState](i)
			s.h, s.r = [3]uint64{portSweepWord(r), portSweepWord(r), r.Uint64N(7)}, mul
			if i%5 == 0 {
				s.h = portH(r, i/5)
			}
			if n >= 16 && n%16 == 0 {
				portSweepAim(r, toInt(s.h[:]...), s.r, msg)
			}
			old := *s
			want := refBlocks(toInt(s.h[:]...), s.r, msg)
			im.Fn(s, msg)
			h := toInt(s.h[:]...)
			if n > 0 && (h.Cmp(new(big.Int).Lsh(prime, 1)) >= 0 || h.Mod(h, prime).Cmp(want) != 0) {
				t.Fatalf("%s: h=%x r=%x msg=%x: got %x want %x", im.Name, old.h, old.r, msg, s.h, want)
			}
		}
	})
}
