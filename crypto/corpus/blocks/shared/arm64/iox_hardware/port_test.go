//go:build arm64 || plan9_record

// Origin: goQuarter and goBlocks from golang/crypto, chacha20/chacha_generic.go (BSD-3-Clause).

package hardware

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math/bits"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(s *[16]uint32, in, out []byte)

// refPermute runs the 20 rounds of RFC 8439, section 2.3.
func refPermute(x *[16]uint32) {
	qr := func(a, b, c, d int) {
		x[a] += x[b]
		x[d] = bits.RotateLeft32(x[d]^x[a], 16)
		x[c] += x[d]
		x[b] = bits.RotateLeft32(x[b]^x[c], 12)
		x[a] += x[b]
		x[d] = bits.RotateLeft32(x[d]^x[a], 8)
		x[c] += x[d]
		x[b] = bits.RotateLeft32(x[b]^x[c], 7)
	}
	for i := 0; i < 10; i++ {
		for k := 0; k < 4; k++ {
			qr(k, 4+k, 8+k, 12+k)
		}
		for k := 0; k < 4; k++ {
			qr(k, 4+(k+1)%4, 8+(k+2)%4, 12+(k+3)%4)
		}
	}
}

// refBlocks produces one block after the other. The block counter is the 64-bit
// number in words 12 and 13, as in the original ChaCha20.
func refBlocks(s *[16]uint32, in, out []byte) {
	for i := 0; i < len(in); i += 64 {
		x := *s
		x[0], x[1], x[2], x[3] = 0x61707865, 0x3320646e, 0x79622d32, 0x6b206574
		y := x
		refPermute(&y)
		for j := i; j < len(in) && j < i+64; j++ {
			w := j % 64 / 4
			out[j] = in[j] ^ byte((x[w]+y[w])>>(j%4*8))
		}
		ctr := uint64(s[12]) + uint64(s[13])<<32 + 1
		s[12], s[13] = uint32(ctr), uint32(ctr>>32)
	}
}

func goQuarter(a, b, c, d uint32) (uint32, uint32, uint32, uint32) {
	a += b
	d = bits.RotateLeft32(d^a, 16)
	c += d
	b = bits.RotateLeft32(b^c, 12)
	a += b
	d = bits.RotateLeft32(d^a, 8)
	c += d
	b = bits.RotateLeft32(b^c, 7)
	return a, b, c, d
}

// goBlocks keeps the state in local variables, like golang.org/x/crypto.
func goBlocks(s *[16]uint32, in, out []byte) {
	le := binary.LittleEndian
	for len(in) > 0 {
		x0, x1, x2, x3 := uint32(0x61707865), uint32(0x3320646e), uint32(0x79622d32), uint32(0x6b206574)
		x4, x5, x6, x7, x8, x9, x10, x11 := s[4], s[5], s[6], s[7], s[8], s[9], s[10], s[11]
		x12, x13, x14, x15 := s[12], s[13], s[14], s[15]
		for i := 0; i < 10; i++ {
			x0, x4, x8, x12 = goQuarter(x0, x4, x8, x12)
			x1, x5, x9, x13 = goQuarter(x1, x5, x9, x13)
			x2, x6, x10, x14 = goQuarter(x2, x6, x10, x14)
			x3, x7, x11, x15 = goQuarter(x3, x7, x11, x15)
			x0, x5, x10, x15 = goQuarter(x0, x5, x10, x15)
			x1, x6, x11, x12 = goQuarter(x1, x6, x11, x12)
			x2, x7, x8, x13 = goQuarter(x2, x7, x8, x13)
			x3, x4, x9, x14 = goQuarter(x3, x4, x9, x14)
		}
		var buf [64]byte
		src, dst := in, out
		if len(in) < 64 {
			copy(buf[:], in)
			src, dst = buf[:], buf[:]
		}
		src, dst = src[:64], dst[:64]
		le.PutUint32(dst[0:], le.Uint32(src[0:])^(x0+0x61707865))
		le.PutUint32(dst[4:], le.Uint32(src[4:])^(x1+0x3320646e))
		le.PutUint32(dst[8:], le.Uint32(src[8:])^(x2+0x79622d32))
		le.PutUint32(dst[12:], le.Uint32(src[12:])^(x3+0x6b206574))
		le.PutUint32(dst[16:], le.Uint32(src[16:])^(x4+s[4]))
		le.PutUint32(dst[20:], le.Uint32(src[20:])^(x5+s[5]))
		le.PutUint32(dst[24:], le.Uint32(src[24:])^(x6+s[6]))
		le.PutUint32(dst[28:], le.Uint32(src[28:])^(x7+s[7]))
		le.PutUint32(dst[32:], le.Uint32(src[32:])^(x8+s[8]))
		le.PutUint32(dst[36:], le.Uint32(src[36:])^(x9+s[9]))
		le.PutUint32(dst[40:], le.Uint32(src[40:])^(x10+s[10]))
		le.PutUint32(dst[44:], le.Uint32(src[44:])^(x11+s[11]))
		le.PutUint32(dst[48:], le.Uint32(src[48:])^(x12+s[12]))
		le.PutUint32(dst[52:], le.Uint32(src[52:])^(x13+s[13]))
		le.PutUint32(dst[56:], le.Uint32(src[56:])^(x14+s[14]))
		le.PutUint32(dst[60:], le.Uint32(src[60:])^(x15+s[15]))
		ctr := uint64(s[12]) + uint64(s[13])<<32 + 1
		s[12], s[13] = uint32(ctr), uint32(ctr>>32)
		if len(in) < 64 {
			copy(out, buf[:len(in)])
			return
		}
		in, out = in[64:], out[64:]
	}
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
			s := golden.New[[16]uint32](i / 4) // words 0-3 are not used
			golden.Fill(rng, s[:])
			switch i % 3 {
			case 1: // the low half of the counter overflows after 0 to 31 blocks
				s[12] = -(rng.Uint32() % 32)
			case 2:
				s[12], s[13] = -(rng.Uint32() % 32), 1<<32-1
			}
			want, wantState := make([]byte, n), *s
			refBlocks(&wantState, in, want)
			c := rec.Case(im.Name, fmt.Sprint("n/32=", n/32), s, in)
			im.Fn(s, in, out)
			if d := golden.Diff(out, want); d != "" {
				t.Fatalf("%s n=%d: %s", im.Name, n, d)
			}
			if *s != wantState {
				t.Fatalf("%s n=%d: state %08x, want %08x", im.Name, n, *s, wantState)
			}
			c.Out(out, s)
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
			s, in, out, want := new([16]uint32), make([]byte, 200), make([]byte, 200), make([]byte, 200)
			golden.Fill(rng, s[:])
			golden.Fill(rng, in)
			state := *s
			refBlocks(&state, in, want)
			done := make(chan bool)
			go func() {
				portDeep(depth, func() { im.Fn(s, in, out) })
				done <- true
			}()
			<-done
			if d := golden.Diff(out, want); d != "" || *s != state {
				t.Fatalf("%s depth=%d: %s; state %08x, want %08x", im.Name, depth, d, *s, state)
			}
		}
	})
}

// TestPortVector uses the keystream of draft-agl-tls-chacha20poly1305, section 7
// (key, nonce and counter are zero), and checks the Go version of the benchmark.
func TestPortVector(t *testing.T) {
	const want = "76b8e0ada0f13d90405d6ae55386bd28bdd219b8a08ded1aa836efcc8b770dc7da41597c5157488d7724e03fb8d84a376a43b8f41518a11cc387b669b2ee6586"
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		var s [16]uint32
		var out [64]byte
		im.Fn(&s, make([]byte, 64), out[:])
		if got := hex.EncodeToString(out[:]); got != want {
			t.Fatalf("%s: got %s want %s", im.Name, got, want)
		}
	})
	s := [16]uint32{4: 1, 5: 2, 11: 3, 12: 1<<32 - 1, 14: 4}
	s2, in := s, make([]byte, 200)
	a, b := make([]byte, 200), make([]byte, 200)
	goBlocks(&s, in, a)
	refBlocks(&s2, in, b)
	if string(a) != string(b) || s != s2 {
		t.Fatal("goBlocks is wrong")
	}
}

var portSizes = []int{64, 128, 256, 576, 1024, 1152, 8192, 65536}

func BenchmarkPort(b *testing.B) {
	for _, n := range portSizes {
		p, s, label := make([]byte, n), new([16]uint32), fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(s, p, p)
			}
		})
		golden.Ref(b, "go", label, n, func(N int) {
			for i := 0; i < N; i++ {
				goBlocks(s, p, p)
			}
		})
		portOther(b, label, p)
	}
}
