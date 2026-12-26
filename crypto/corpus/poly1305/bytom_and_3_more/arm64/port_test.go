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

type portFn = func(out *[16]byte, m *byte, mlen uint64, key *[32]byte)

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

func refSum(m []byte, key *[32]byte) (tag [16]byte) {
	var k [4]uint64
	for i := range k {
		k[i] = binary.LittleEndian.Uint64(key[8*i:])
	}
	h := refBlocks(new(big.Int), [2]uint64{k[0] & clamp0, k[1] & clamp1}, m)
	w := toWords(h.Mod(h.Add(h, toInt(k[2], k[3])), new(big.Int).Lsh(big.NewInt(1), 128)))
	binary.LittleEndian.PutUint64(tag[:], w[0])
	binary.LittleEndian.PutUint64(tag[8:], w[1])
	return tag
}

func goSum(out *[16]byte, m []byte, key *[32]byte) {
	var h [3]uint64
	r := [2]uint64{binary.LittleEndian.Uint64(key[:]) & clamp0, binary.LittleEndian.Uint64(key[8:]) & clamp1}
	goBlocks(&h, &r, m)
	lo, c := bits.Sub64(h[0], 1<<64-5, 0)
	hi, c := bits.Sub64(h[1], 1<<64-1, c)
	_, c = bits.Sub64(h[2], 3, c)
	lo, hi = lo^(lo^h[0])&-c, hi^(hi^h[1])&-c
	lo, c = bits.Add64(lo, binary.LittleEndian.Uint64(key[16:]), 0)
	hi, _ = bits.Add64(hi, binary.LittleEndian.Uint64(key[24:]), c)
	binary.LittleEndian.PutUint64(out[:], lo)
	binary.LittleEndian.PutUint64(out[8:], hi)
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
				key := golden.New[[32]byte](k / 2)
				golden.Fill(rng, key[:])
				if r := portR(rng, k%16); k%16 != 0 {
					binary.LittleEndian.PutUint64(key[:], r[0])
					binary.LittleEndian.PutUint64(key[8:], r[1])
				}
				if k%16 == 5 && n >= 16 {
					// r = 1 and the last blocks move h to the values next to p.
					copy(key[:], append([]byte{1}, make([]byte, 15)...))
					last := n &^ 15
					h := refBlocks(new(big.Int), [2]uint64{1, 0}, msg[:last-16])
					// h + block + 2^128 = p + d
					d := new(big.Int).Add(prime, big.NewInt(int64(rng.IntN(12)-6)))
					d.Sub(d.Sub(d, h), new(big.Int).Lsh(big.NewInt(1), 128))
					if d.Sign() >= 0 && d.BitLen() <= 128 {
						w := toWords(d)
						binary.LittleEndian.PutUint64(msg[last-16:], w[0])
						binary.LittleEndian.PutUint64(msg[last-8:], w[1])
					}
				}
				p := new(byte) // not accessed if n is 0
				if n > 0 {
					p = &msg[0]
				}
				out := golden.New[[16]byte](k + 1)
				want := refSum(msg, key)
				c := rec.Case(im.Name, fmt.Sprint("n/16=", n/16, " k/50=", k/50), msg, key[:])
				im.Fn(out, p, uint64(n), key)
				if *out != want {
					t.Fatalf("%s n=%d k=%d: got %x want %x", im.Name, n, k, *out, want)
				}
				c.Out(out[:])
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
			r := portR(rng, 0)
			if k < len(portRareR) {
				r = portRareR[k]
			} else {
				portAimLast(rng, new(big.Int), r, msg)
			}
			key, out := golden.New[[32]byte](k), golden.New[[16]byte](k)
			golden.Fill(rng, key[:])
			binary.LittleEndian.PutUint64(key[:], r[0])
			binary.LittleEndian.PutUint64(key[8:], r[1])
			want := refSum(msg, key)
			im.Fn(out, &msg[0], uint64(len(msg)), key)
			if *out != want {
				t.Fatalf("%s k=%d r=%x: got %x want %x", im.Name, k, r, *out, want)
			}
		}
	})
}

// TestPortOverlap writes the tag over the message or the key.
func TestPortOverlap(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(6)
		for _, n := range []int{16, 17, 31, 100, 255, 256, 300, 400} {
			for k := 0; k < 12; k++ {
				msg, key := golden.Place[byte](k, n), golden.New[[32]byte](k/2)
				golden.Fill(rng, msg)
				golden.Fill(rng, key[:])
				want := refSum(msg, key)
				out := (*[16]byte)(msg[rng.IntN(n-15):])
				switch k % 4 {
				case 1:
					out = (*[16]byte)(msg[n-16:])
				case 2, 3:
					out = (*[16]byte)(key[rng.IntN(17):])
				}
				if im.Fn(out, &msg[0], uint64(n), key); *out != want {
					t.Fatalf("%s n=%d k=%d: got %x want %x", im.Name, n, k, *out, want)
				}
			}
		}
	})
}

// TestPortVector is the example of RFC 8439, section 2.5.2.
func TestPortVector(t *testing.T) {
	const want = "a8061dc1305136c6c22b8baf0c0127a9"
	var key [32]byte
	hex.Decode(key[:], []byte("85d6be7857556d337f4452fe42d506a80103808afb0db2fd4abff6af4149f51b"))
	msg, out := []byte("Cryptographic Forum Research Group"), new([16]byte)
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		im.Fn(out, &msg[0], uint64(len(msg)), &key)
		if got := hex.EncodeToString(out[:]); got != want {
			t.Fatalf("%s: got %s want %s", im.Name, got, want)
		}
	})
	goSum(out, msg, &key)
	if got := hex.EncodeToString(out[:]); got != want {
		t.Fatalf("goSum: got %s want %s", got, want)
	}
}

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{8, 16, 64, 128, 256, 1024, 8192} {
		label, m, out, key := fmt.Sprint("n=", n), make([]byte, n), new([16]byte), new([32]byte)
		for i := range key {
			key[i] = 0xff
		}
		golden.Bench(b, impls, label, n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(out, &m[0], uint64(n), key)
			}
		})
		golden.Ref(b, "go", label, n, func(N int) {
			for i := 0; i < N; i++ {
				goSum(out, m, key)
			}
		})
	}
}
