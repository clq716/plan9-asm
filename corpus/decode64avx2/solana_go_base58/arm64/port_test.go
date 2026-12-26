//go:build arm64 || plan9_record

package base58

import (
	"encoding/binary"
	"fmt"
	"math/big"
	"math/bits"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

type portFn = func(s *byte, n int, dst *[64]byte) int

const (
	portSize     = 64 // bytes of a decoded value, encoded with portMin..portMax characters
	portMin      = 64
	portMax      = 88
	portAlphabet = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"
)

var portDigit = func() (t [256]uint8) {
	for i := range t {
		t[i] = 255
	}
	for i := range portAlphabet {
		t[portAlphabet[i]] = uint8(i)
	}
	return t
}()

// refDecode follows the definition of base58; on code 2 the bytes hold the
// value modulo 2^(8*portSize), on code 1 they are not changed.
func refDecode(s []byte, dst *[portSize]byte) int {
	v, base := new(big.Int), big.NewInt(58)
	for _, c := range s {
		if portDigit[c] == 255 {
			return 1
		}
		v.Mul(v, base).Add(v, big.NewInt(int64(portDigit[c])))
	}
	mod := new(big.Int).Lsh(big.NewInt(1), 8*portSize)
	code := 0
	if v.Cmp(mod) >= 0 {
		code = 2
		v.Mod(v, mod)
	}
	v.FillBytes(dst[:])
	return code
}

// portEncode writes v with exactly n digits.
func portEncode(v *big.Int, n int) []byte {
	v = new(big.Int).Set(v)
	out, d, base := make([]byte, n), new(big.Int), big.NewInt(58)
	for i := n - 1; i >= 0; i-- {
		v.DivMod(v, base, d)
		out[i] = portAlphabet[d.Int64()]
	}
	return out
}

func portDigits(v *big.Int) (n int) {
	v = new(big.Int).Set(v)
	for base := big.NewInt(58); v.Sign() > 0; n++ {
		v.Div(v, base)
	}
	return n
}

func portCases(f func(group string, s []byte)) {
	r := golden.NewRand(58)
	for n := portMin; n <= portMax; n++ {
		for k := 0; k < 12; k++ {
			s := make([]byte, n)
			for i := range s {
				s[i] = portAlphabet[r.IntN(58)]
				if k&3 == 2 { // extreme digits
					s[i] = portAlphabet[57*r.IntN(2)]
				}
			}
			if k&3 == 1 { // leading zero digits
				for i := 0; i < 1+r.IntN(n); i++ {
					s[i] = '1'
				}
			}
			if k == 3 {
				for i := range s {
					s[i] = 'z'
				}
			}
			f(fmt.Sprint("n", n), s)
		}
	}
	// numbers whose words are 0 or all ones, and numbers next to the limit
	limit := new(big.Int).Lsh(big.NewInt(1), 8*portSize)
	for k := 0; k < 400; k++ {
		v := new(big.Int)
		for i := 0; i < portSize/8; i++ {
			w := []uint64{0, 1, 1<<32 - 1, 1 << 32, 1 << 63, ^uint64(0), ^uint64(0), r.Uint64()}[r.IntN(8)]
			v.Lsh(v, 64).Or(v, new(big.Int).SetUint64(w))
		}
		if k%4 == 0 {
			v.Add(limit, big.NewInt(r.Int64N(7)-3))
		}
		n := max(portMin, portDigits(v))
		f(fmt.Sprint("special", k/40), portEncode(v, n+r.IntN(portMax-n+1)))
	}
	// invalid characters: every position, every byte value
	for k := 0; k < 4*portMax+3*256; k++ {
		n := portMin + r.IntN(portMax-portMin+1)
		s := make([]byte, n)
		for i := range s {
			s[i] = portAlphabet[r.IntN(58)]
		}
		if k < 4*portMax {
			s[k%n] = []byte{0, '0', 'I', 'O', 'l', '1' + 64, 255, 200}[r.IntN(8)]
		} else {
			s[r.IntN(n)] = byte(k)
		}
		f(fmt.Sprint("bad", k/100), s)
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		k := 0
		portCases(func(group string, in []byte) {
			k++
			s, dst := golden.Place[byte](k, len(in)), golden.New[[portSize]byte](k/2)
			copy(s, in)
			for i := range dst {
				dst[i] = byte(i*37 + k)
			}
			want := *dst
			code, plain := refDecode(in, &want), *dst
			if c := portDecode(&s[0], len(s), &plain); c != code || c != 1 && plain != want {
				t.Fatalf("plain Go code gives %d %x for %s, want %d %x", c, plain, in, code, want)
			}
			first := &s[0]
			c := rec.Case(im.Name, group, s)
			got := im.Fn(first, len(s), dst)
			c.Out(got, dst)
			if got != code || *dst != want {
				t.Fatalf("%s: %s: got %d %x want %d %x", im.Name, in, got, *dst, code, want)
			}
		})
	})
}

// TestPortBad puts a foreign character at every position of every length, and
// decodes on top of the text.
func TestPortBad(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		r := golden.NewRand(59)
		buf := golden.Buf[byte](portMax + portSize)
		for n := portMin; n <= portMax; n++ {
			for pos := -1; pos < n; pos++ {
				off := r.IntN(portMax - portMin + 1)
				s := buf[off : off+n]
				for i := range s {
					s[i] = portAlphabet[r.IntN(58)]
				}
				if pos >= 0 {
					s[pos] = []byte{0, '0', 'I', 'O', 'l', '1' + 64, 128 + '1', 255}[r.IntN(8)]
				}
				dst := (*[portSize]byte)(buf[r.IntN(portMax):])
				want := *dst
				code := refDecode(s, &want)
				if got := im.Fn(&s[0], n, dst); got != code || *dst != want {
					t.Fatalf("%s n=%d position %d: got %d %x want %d %x", im.Name, n, pos, got, *dst, code, want)
				}
			}
		}
	})
}

// portDecode is a plain Go version: ten digits per word, then Horner's rule
// with one multiplication of the growing number by 58^10 per word.
func portDecode(s *byte, n int, dst *[portSize]byte) int {
	const step = 58 * 58 * 58 * 58 * 58 * 58 * 58 * 58 * 58 * 58
	in := unsafe.Slice(s, n)
	var w [portSize/8 + 1]uint64
	used := 0
	for len(in) > 0 {
		k := (len(in)-1)%10 + 1
		var l uint64
		bad := uint8(0)
		for _, c := range in[:k] {
			d := portDigit[c]
			bad |= d
			l = l*58 + uint64(d)
		}
		if bad >= 128 {
			return 1
		}
		in = in[k:]
		carry := l
		for i := 0; i < used; i++ {
			hi, lo := bits.Mul64(w[i], step)
			var c uint64
			w[i], c = bits.Add64(lo, carry, 0)
			carry = hi + c
		}
		if used < len(w) {
			w[used] = carry
			used++
		}
	}
	for i := 0; i < portSize/8; i++ {
		binary.BigEndian.PutUint64(dst[portSize-8-8*i:], w[i])
	}
	if w[portSize/8] != 0 {
		return 2
	}
	return 0
}

func BenchmarkPort(b *testing.B) {
	r := golden.NewRand(3)
	var in [64][]byte
	for i := range in {
		v := new(big.Int)
		for j := 0; j < portSize/8; j++ {
			v.Lsh(v, 64).Or(v, new(big.Int).SetUint64(r.Uint64()))
		}
		in[i] = portEncode(v, portDigits(v))
	}
	var dst [portSize]byte
	run := func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			s := in[i&63]
			fn(&s[0], len(s), &dst)
		}
	}
	golden.Bench(b, impls, "random", portSize, run)
	golden.Ref(b, "go", "random", portSize, func(N int) { run(portDecode, N) })
}
