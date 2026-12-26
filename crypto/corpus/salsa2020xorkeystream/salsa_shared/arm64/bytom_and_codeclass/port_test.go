//go:build arm64 || plan9_record

// Origin: goXOR from golang/crypto, salsa20/salsa/salsa20_ref.go (BSD-3-Clause).

package salsa

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math/bits"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(out, in *byte, n uint64, nonce, key *byte)

func refState(nonce, key []byte) (x [16]uint32) {
	for i := 0; i < 4; i++ {
		x[5*i] = binary.LittleEndian.Uint32([]byte("expand 32-byte k")[4*i:])
		x[1+i] = binary.LittleEndian.Uint32(key[4*i:])
		x[6+i] = binary.LittleEndian.Uint32(nonce[4*i:])
		x[11+i] = binary.LittleEndian.Uint32(key[16+4*i:])
	}
	return x
}

// refXOR follows the Salsa20 specification: every double round works on the
// columns and then on the rows of the 4x4 matrix, starting at the diagonal.
func refXOR(out, in, nonce, key []byte) {
	x := refState(nonce, key)
	for i := range in {
		if i%64 == 0 && i > 0 {
			ctr := uint64(x[8]) + uint64(x[9])<<32 + 1
			x[8], x[9] = uint32(ctr), uint32(ctr>>32)
		}
		if i%64 == 0 {
			y := x
			for r := 0; r < 20; r++ {
				down, right := 4, 1 // column round
				if r%2 == 1 {
					down, right = 1, 4 // row round: the transposed matrix
				}
				for q := 0; q < 4; q++ {
					at := func(k int) *uint32 { return &y[(q+k)%4*down+q*right] }
					*at(1) ^= bits.RotateLeft32(*at(0)+*at(3), 7)
					*at(2) ^= bits.RotateLeft32(*at(1)+*at(0), 9)
					*at(3) ^= bits.RotateLeft32(*at(2)+*at(1), 13)
					*at(0) ^= bits.RotateLeft32(*at(3)+*at(2), 18)
				}
			}
			for j := range y {
				y[j] += x[j]
			}
			for j := i; j < len(in) && j < i+64; j++ {
				out[j] = in[j] ^ byte(y[j%64/4]>>(j%4*8))
			}
		}
	}
}

// goXOR keeps the state in local variables, like golang.org/x/crypto/salsa20/salsa.
func goXOR(out, in []byte, nonce *[16]byte, key *[32]byte) {
	s := refState(nonce[:], key[:])
	var buf [64]byte
	for len(in) > 0 {
		x0, x1, x2, x3, x4, x5, x6, x7, x8, x9, x10, x11, x12, x13, x14, x15 := s[0], s[1], s[2], s[3], s[4], s[5], s[6], s[7], s[8], s[9], s[10], s[11], s[12], s[13], s[14], s[15]
		for i := 0; i < 10; i++ {
			x4 ^= bits.RotateLeft32(x0+x12, 7)
			x8 ^= bits.RotateLeft32(x4+x0, 9)
			x12 ^= bits.RotateLeft32(x8+x4, 13)
			x0 ^= bits.RotateLeft32(x12+x8, 18)
			x9 ^= bits.RotateLeft32(x5+x1, 7)
			x13 ^= bits.RotateLeft32(x9+x5, 9)
			x1 ^= bits.RotateLeft32(x13+x9, 13)
			x5 ^= bits.RotateLeft32(x1+x13, 18)
			x14 ^= bits.RotateLeft32(x10+x6, 7)
			x2 ^= bits.RotateLeft32(x14+x10, 9)
			x6 ^= bits.RotateLeft32(x2+x14, 13)
			x10 ^= bits.RotateLeft32(x6+x2, 18)
			x3 ^= bits.RotateLeft32(x15+x11, 7)
			x7 ^= bits.RotateLeft32(x3+x15, 9)
			x11 ^= bits.RotateLeft32(x7+x3, 13)
			x15 ^= bits.RotateLeft32(x11+x7, 18)
			x1 ^= bits.RotateLeft32(x0+x3, 7)
			x2 ^= bits.RotateLeft32(x1+x0, 9)
			x3 ^= bits.RotateLeft32(x2+x1, 13)
			x0 ^= bits.RotateLeft32(x3+x2, 18)
			x6 ^= bits.RotateLeft32(x5+x4, 7)
			x7 ^= bits.RotateLeft32(x6+x5, 9)
			x4 ^= bits.RotateLeft32(x7+x6, 13)
			x5 ^= bits.RotateLeft32(x4+x7, 18)
			x11 ^= bits.RotateLeft32(x10+x9, 7)
			x8 ^= bits.RotateLeft32(x11+x10, 9)
			x9 ^= bits.RotateLeft32(x8+x11, 13)
			x10 ^= bits.RotateLeft32(x9+x8, 18)
			x12 ^= bits.RotateLeft32(x15+x14, 7)
			x13 ^= bits.RotateLeft32(x12+x15, 9)
			x14 ^= bits.RotateLeft32(x13+x12, 13)
			x15 ^= bits.RotateLeft32(x14+x13, 18)
		}
		for i, v := range [16]uint32{x0, x1, x2, x3, x4, x5, x6, x7, x8, x9, x10, x11, x12, x13, x14, x15} {
			binary.LittleEndian.PutUint32(buf[4*i:], v+s[i])
		}
		if len(in) < 64 {
			for i, v := range in {
				out[i] = v ^ buf[i]
			}
			return
		}
		for i := 0; i < 64; i += 8 {
			binary.LittleEndian.PutUint64(out[i:], binary.LittleEndian.Uint64(in[i:])^binary.LittleEndian.Uint64(buf[i:]))
		}
		in, out = in[64:], out[64:]
		ctr := uint64(s[8]) + uint64(s[9])<<32 + 1
		s[8], s[9] = uint32(ctr), uint32(ctr>>32)
	}
}

// portCounter sets the 64-bit block counter: random, or with a low half that
// overflows after 0 to 31 blocks. The original is wrong when it processes 256 or
// more bytes with a high half that is or becomes nonzero; these cases are tested
// separately on each machine.
func portCounter(ctr []byte, i, n int, r uint32) {
	switch {
	case n >= 256:
		clear(ctr[4:])
		ctr[3] &= 0x7f
	case i%3 == 1:
		binary.LittleEndian.PutUint32(ctr, -(r % 4))
	case i%3 == 2:
		binary.LittleEndian.PutUint32(ctr, -(r % 4))
		binary.LittleEndian.PutUint32(ctr[4:], 1<<32-1)
	}
}

// portWrongBlock returns the first block that differs from the reference, or -1.
func portWrongBlock(fn portFn, n int, ctr uint64) int {
	nonce, key := make([]byte, 16), make([]byte, 32)
	binary.LittleEndian.PutUint64(nonce[8:], ctr)
	in, got, want := make([]byte, n), make([]byte, n), make([]byte, n)
	fn(&got[0], &in[0], uint64(n), &nonce[0], &key[0])
	refXOR(want, in, nonce, key)
	for i := range got {
		if got[i] != want[i] {
			return i / 64
		}
	}
	return -1
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		lens := golden.Lens(200, 255, 256, 257, 319, 320, 321, 1535, 1536, 1537, 2048, 3000, 4096)
		for n := 203; n < 1300; n += 5 { // every remainder modulo 64
			lens = append(lens, n)
		}
		for i, n := range lens {
			in, out := golden.Place[byte](i, n), golden.Place[byte](i/2, n)
			golden.Fill(rng, in)
			if i%5 == 4 {
				out = in
			}
			nonce, key := golden.Place[byte](i/4, 16), golden.Place[byte](i/8, 32)
			golden.Fill(rng, nonce)
			golden.Fill(rng, key)
			portCounter(nonce[8:], i, n, rng.Uint32())
			want := make([]byte, n)
			refXOR(want, in, nonce, key)
			p, q := new(byte), new(byte) // not accessed if n is 0
			if n > 0 {
				p, q = &in[0], &out[0]
			}
			c := rec.Case(im.Name, fmt.Sprint("n/32=", n/32), in, nonce, key)
			im.Fn(q, p, uint64(n), &nonce[0], &key[0])
			if d := golden.Diff(out, want); d != "" {
				t.Fatalf("%s n=%d: %s", im.Name, n, d)
			}
			c.Out(out)
		}
	})
}

// portDeep calls f after n more stack frames.
//
//go:noinline
func portDeep(n int, f func()) {
	var pad [96]byte
	if n > 0 {
		portDeep(n-1, f)
	} else {
		f()
	}
	portPad = pad[n]
}

var portPad byte

// TestPortStack runs in new goroutines with more and more of the small first stack
// in use, so that it has to grow when the function is called.
func TestPortStack(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(7)
		for depth := 0; depth < 90; depth++ {
			in, out, want, nonce, key := make([]byte, 200), make([]byte, 200), make([]byte, 200), make([]byte, 16), make([]byte, 32)
			golden.Fill(rng, in)
			golden.Fill(rng, nonce)
			golden.Fill(rng, key)
			refXOR(want, in, nonce, key)
			done := make(chan bool)
			go func() {
				portDeep(depth, func() { im.Fn(&out[0], &in[0], 200, &nonce[0], &key[0]) })
				done <- true
			}()
			<-done
			if d := golden.Diff(out, want); d != "" {
				t.Fatalf("%s depth=%d: %s", im.Name, depth, d)
			}
		}
	})
}

// TestPortVector uses the first 256-bit key of the ECRYPT test vectors (set 1,
// vector 0) and checks the Go version of the benchmark.
func TestPortVector(t *testing.T) {
	const want = "e3be8fdd8beca2e3ea8ef9475b29a6e7003951e1097a5c38d23b7a5fad9f6844b22c97559e2723c7cbbd3fe4fc8d9a0744652a83e72a9c461876af4d7ef1a117"
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		key, nonce, out := [32]byte{0x80}, new([16]byte), new([64]byte)
		im.Fn(&out[0], &new([64]byte)[0], 64, &nonce[0], &key[0])
		if got := hex.EncodeToString(out[:]); got != want {
			t.Fatalf("%s: got %s want %s", im.Name, got, want)
		}
	})
	key, nonce := [32]byte{1, 2, 3}, [16]byte{4, 5, 6, 7, 8, 9, 10, 11, 0xff, 0xff, 0xff, 0xff}
	a, b, in := make([]byte, 200), make([]byte, 200), make([]byte, 200)
	goXOR(a, in, &nonce, &key)
	refXOR(b, in, nonce[:], key[:])
	if string(a) != string(b) {
		t.Fatal("goXOR is wrong")
	}
}

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{64, 128, 256, 576, 1024, 8192, 65536} {
		p, nonce, key, label := make([]byte, n), new([16]byte), new([32]byte), fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(&p[0], &p[0], uint64(n), &nonce[0], &key[0])
			}
		})
		golden.Ref(b, "go", label, n, func(N int) {
			for i := 0; i < N; i++ {
				goXOR(p, p, nonce, key)
			}
		})
	}
}
