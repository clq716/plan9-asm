//go:build arm64 || plan9_record

// Origin: goBlocks from golang/crypto, internal/poly1305/sum_generic.go (BSD-3-Clause).

package poly1305

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math/big"
	"math/bits"
	"math/rand/v2"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(state *macState, msg []byte)

var prime = new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 130), big.NewInt(5))

func toInt(words ...uint64) *big.Int {
	v := new(big.Int)
	for i := len(words) - 1; i >= 0; i-- {
		v.Add(v.Lsh(v, 64), new(big.Int).SetUint64(words[i]))
	}
	return v
}

func toWords(v *big.Int) (w [3]uint64) {
	var b [24]byte
	v.FillBytes(b[:])
	for i := range w {
		w[i] = binary.BigEndian.Uint64(b[16-8*i:])
	}
	return w
}

// refBlocks computes h = (h + block) * r mod p for each 16 bytes of m; a 1 follows
// the last byte of each block. The result is fully reduced.
func refBlocks(h *big.Int, r [2]uint64, m []byte) *big.Int {
	h = new(big.Int).Set(h)
	for len(m) > 0 {
		n := min(16, len(m))
		b := make([]byte, n+1)
		b[0] = 1
		for i, v := range m[:n] {
			b[n-i] = v
		}
		h.Mod(h.Mul(h.Add(h, new(big.Int).SetBytes(b)), toInt(r[0], r[1])), prime)
		m = m[n:]
	}
	return h
}

// goBlocks is the benchmark baseline: 64-bit limbs with math/bits, like the
// generic version of golang.org/x/crypto.
func goBlocks(h *[3]uint64, r *[2]uint64, m []byte) {
	h0, h1, h2, r0, r1 := h[0], h[1], h[2], r[0], r[1]
	for len(m) > 0 {
		var c uint64
		if len(m) >= 16 {
			h0, c = bits.Add64(h0, binary.LittleEndian.Uint64(m), 0)
			h1, c = bits.Add64(h1, binary.LittleEndian.Uint64(m[8:]), c)
			h2 += c + 1
			m = m[16:]
		} else {
			var buf [16]byte
			copy(buf[:], m)
			buf[len(m)] = 1
			h0, c = bits.Add64(h0, binary.LittleEndian.Uint64(buf[:]), 0)
			h1, c = bits.Add64(h1, binary.LittleEndian.Uint64(buf[8:]), c)
			h2 += c
			m = nil
		}
		ah, al := bits.Mul64(h0, r0)
		bh, bl := bits.Mul64(h1, r0)
		ch, cl := bits.Mul64(h0, r1)
		dh, dl := bits.Mul64(h1, r1)
		bl, c = bits.Add64(bl, cl, 0)
		bh += ch + c // r0 and r1 are less than 2^60
		dl, c = bits.Add64(dl, h2*r0, 0)
		dh += c
		t1, c := bits.Add64(bl, ah, 0)
		t2, c := bits.Add64(dl, bh, c)
		t3 := dh + h2*r1 + c
		h0, h1, h2 = al, t1, t2&3
		h0, c = bits.Add64(h0, t2&^3, 0)
		h1, c = bits.Add64(h1, t3, c)
		h2 += c
		h0, c = bits.Add64(h0, t2>>2|t3<<62, 0)
		h1, c = bits.Add64(h1, t3>>2, c)
		h2 += c
	}
	h[0], h[1], h[2] = h0, h1, h2
}

// portMessage fills m so that the sums reach their limits in some cases.
func portMessage(rng *rand.Rand, m []byte, kind int) {
	golden.Fill(rng, m)
	switch kind % 4 {
	case 1:
		for i := range m {
			m[i] = 0xff
		}
	case 2:
		clear(m)
	}
}

// portWide is WIDE in csrc/poly1305.h.
const portWide = 256

const clamp0, clamp1 = 0x0ffffffc0fffffff, 0x0ffffffc0ffffffc

// portR returns a clamped multiplier: random, the largest one, 0, 1 or a small one.
func portR(rng *rand.Rand, kind int) [2]uint64 {
	switch kind {
	case 1, 2:
		return [2]uint64{clamp0, clamp1}
	case 3:
		return [2]uint64{0, 0}
	case 4:
		return [2]uint64{1, 0}
	case 5:
		return [2]uint64{rng.Uint64() % 8, 0}
	}
	return [2]uint64{rng.Uint64() & clamp0, rng.Uint64() & clamp1}
}

// portH returns a start value for h: random, 0, or next to p, 2^130 or 2*p.
func portH(rng *rand.Rand, kind int) [3]uint64 {
	base := new(big.Int)
	switch kind % 5 {
	case 0:
		return [3]uint64{rng.Uint64(), rng.Uint64(), rng.Uint64() % 7}
	case 1:
		return [3]uint64{}
	case 2:
		base.Set(prime)
	case 3:
		base.Lsh(big.NewInt(1), 130)
	case 4:
		base.Lsh(prime, 1)
	}
	return toWords(base.Add(base, big.NewInt(int64(rng.IntN(9)-5))))
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range golden.Lens(140, 191, 192, 255, 256, 257, 271, 272, 319, 320, 331, 383, 384, 385, 447, 448, 511, 512, 575, 640, 1000, 1023, 4096) {
			cases := 8
			if n == portWide {
				cases = 1500 // many random powers of r, for the rare carries
			}
			for k := 0; k < cases; k++ {
				msg := golden.Place[byte](k, n)
				portMessage(rng, msg, k)
				s := golden.New[macState](k)
				s.h, s.r = portH(rng, k%5), portR(rng, k%16)
				s.s = [2]uint64{rng.Uint64(), rng.Uint64()} // must not change
				old := *s
				want := refBlocks(toInt(s.h[:]...), s.r, msg)
				c := rec.Case(im.Name, fmt.Sprint("n/16=", n/16, " k/50=", k/50), msg, s.h[:], s.r[:], s.s[:])
				im.Fn(s, msg)
				h := toInt(s.h[:]...)
				if n > 0 && h.Cmp(new(big.Int).Lsh(prime, 1)) >= 0 {
					t.Fatalf("%s n=%d k=%d: h=%x is not less than 2*p", im.Name, n, k, h)
				}
				if n > 0 && h.Mod(h, prime).Cmp(want) != 0 || n == 0 && s.h != old.h {
					t.Fatalf("%s n=%d k=%d: got %x want %x", im.Name, n, k, h, want)
				}
				if s.r != old.r || s.s != old.s {
					t.Fatalf("%s n=%d: r or s changed", im.Name, n)
				}
				// Several values of h stand for the same residue. The words are the
				// same as on amd64 only for short messages, see port.json.
				words := toWords(want)
				if n >= portWide {
					copy(s.h[:], words[:])
				}
				c.Out(s.h[:], s.r[:], s.s[:])
			}
		}
	})
}

// portRareR are multipliers for which r^4 = h1*2^64 + ... has a middle word next to
// 2^64, so that a carry into the top word of r^8 occurs, which random values
// practically never cause. They were found by taking fourth roots modulo p.
var portRareR = [][2]uint64{
	{0x0170355408263a38, 0x066bf3f404363ea8},
	{0x019e443403e948ad, 0x047d7e24089d1b48},
	{0x0bde3bb006d90130, 0x0f71fe4803737d94},
}

// portAimLast changes the last 16 bytes of m so that the result is a value whose low
// word is small: the final additions then carry out of the low word.
func portAimLast(rng *rand.Rand, h *big.Int, r [2]uint64, m []byte) {
	last := len(m) - 16
	h = refBlocks(h, r, m[:last])
	inverse := new(big.Int).ModInverse(toInt(r[0], r[1]), prime)
	for {
		v := toInt(rng.Uint64()>>36, rng.Uint64(), rng.Uint64()%4)
		v.Mod(v.Sub(v.Mul(v, inverse), h), prime)
		v.Sub(v, new(big.Int).Lsh(big.NewInt(1), 128))
		if v.Sign() >= 0 && v.BitLen() <= 128 {
			w := toWords(v)
			binary.LittleEndian.PutUint64(m[last:], w[0])
			binary.LittleEndian.PutUint64(m[last+8:], w[1])
			return
		}
	}
}

// TestPortRareCarry has inputs for two carries of the NEON part.
func TestPortRareCarry(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(5)
		for k := 0; k < 40; k++ {
			msg := golden.Place[byte](k, 256+64*(k%5))
			golden.Fill(rng, msg)
			s := golden.New[macState](k)
			s.h, s.r = portH(rng, k), portR(rng, 0)
			if k < len(portRareR) {
				s.r = portRareR[k]
			} else {
				portAimLast(rng, toInt(s.h[:]...), s.r, msg)
			}
			want := refBlocks(toInt(s.h[:]...), s.r, msg)
			im.Fn(s, msg)
			if h := toInt(s.h[:]...); h.Mod(h, prime).Cmp(want) != 0 {
				t.Fatalf("%s k=%d r=%x: got %x want %x", im.Name, k, s.r, h, want)
			}
		}
	})
}

// TestPortSplit absorbs a message in pieces, as the callers do: every h that one call
// returns, with NEON or without, has to be a valid start value for the next one.
func TestPortSplit(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(6)
		for k := 0; k < 80; k++ {
			msg := golden.Off[byte](k%16, rng.IntN(2000))
			portMessage(rng, msg, k)
			s := golden.New[macState](k)
			s.h, s.r = portH(rng, k), portR(rng, k%8)
			want := refBlocks(toInt(s.h[:]...), s.r, msg)
			for rest := msg; len(rest) > 0; {
				n := min(16*(1+rng.IntN(1+rng.IntN(40))), len(rest))
				im.Fn(s, rest[:n])
				if s.h[2] > 7 {
					t.Fatalf("%s k=%d: h=%x is not less than 2^131", im.Name, k, s.h)
				}
				rest = rest[n:]
			}
			if h := toInt(s.h[:]...); len(msg) > 0 && h.Mod(h, prime).Cmp(want) != 0 {
				t.Fatalf("%s n=%d k=%d: got %x want %x", im.Name, len(msg), k, h, want)
			}
		}
	})
}

// TestPortVector is the example of RFC 8439, section 2.5.2.
func TestPortVector(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		key, _ := hex.DecodeString("85d6be7857556d337f4452fe42d506a80103808afb0db2fd4abff6af4149f51b")
		var s macState
		s.r = [2]uint64{binary.LittleEndian.Uint64(key) & clamp0, binary.LittleEndian.Uint64(key[8:]) & clamp1}
		im.Fn(&s, []byte("Cryptographic Forum Research Group"))
		h := toWords(new(big.Int).Mod(toInt(s.h[:]...), prime))
		lo, c := bits.Add64(h[0], binary.LittleEndian.Uint64(key[16:]), 0)
		tag := binary.LittleEndian.AppendUint64(nil, lo)
		tag = binary.LittleEndian.AppendUint64(tag, h[1]+binary.LittleEndian.Uint64(key[24:])+c)
		if got := hex.EncodeToString(tag); got != "a8061dc1305136c6c22b8baf0c0127a9" {
			t.Fatalf("%s: got %s", im.Name, got)
		}
		g := s
		s.h, g.h = [3]uint64{1, 2, 3}, [3]uint64{1, 2, 3}
		im.Fn(&s, key[:27])
		goBlocks(&g.h, &g.r, key[:27])
		if s.h != g.h {
			t.Fatalf("%s: goBlocks: got %x want %x", im.Name, g.h, s.h)
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{8, 16, 64, 128, 256, 1024, 8192} {
		label, m, s := fmt.Sprint("n=", n), make([]byte, n), &macState{r: [2]uint64{clamp0, clamp1}}
		golden.Bench(b, impls, label, n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(s, m)
			}
		})
		golden.Ref(b, "go", label, n, func(N int) {
			for i := 0; i < N; i++ {
				goBlocks(&s.h, &s.r, m)
			}
		})
	}
}
