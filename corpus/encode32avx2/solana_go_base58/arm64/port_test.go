//go:build arm64 || plan9_record

// Origin: portEncode from solana-foundation/solana-go, base58/encode.go (Apache-2.0).

package base58

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"hash/crc32"
	"math/big"
	"strings"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(src *[32]byte, dst *[48]byte) int

const (
	portSize     = 32
	portWords    = portSize / 4
	portLimbs    = 9 // groups of five digits
	portD        = 58 * 58 * 58 * 58 * 58
	portAlphabet = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"
)

// refEncode follows the definition: the digits of the number, after one '1'
// for every leading zero byte.
func refEncode(src []byte) string {
	v, base, d := new(big.Int).SetBytes(src), big.NewInt(58), new(big.Int)
	var out []byte
	for v.Sign() > 0 {
		v.DivMod(v, base, d)
		out = append(out, portAlphabet[d.Int64()])
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	zeros := 0
	for zeros < len(src) && src[zeros] == 0 {
		zeros++
	}
	return strings.Repeat("1", zeros) + string(out)
}

// Inputs from solana-go that need the slow carry path of the amd64 version.
var portRipple = []string{
	"6df6d5331ee396d5c9fefd53ec237a5375defb6fc0bc0e05625812a69bd3ce4e",
	"f61687c75556f5c368d8a755e40d99aafe2073418c32a2b5004fa141fad3d4c4",
}

func portCases(f func(group string, src []byte)) {
	r := golden.NewRand(58)
	src := make([]byte, portSize)
	for k := 0; k < 600; k++ {
		for i := range src {
			src[i] = byte(r.Uint32())
		}
		f(fmt.Sprint("random", k/100), src)
	}
	// z leading zero bytes, then small, large and random bytes
	for z := 0; z <= portSize; z++ {
		for k := 0; k < 8; k++ {
			clear(src)
			for i := z; i < portSize; i++ {
				src[i] = []byte{0, 255, byte(r.Uint32()), byte(r.Uint32())}[k&3]
			}
			if z < portSize {
				src[z] = []byte{1, 255, 0, byte(1 + r.IntN(255)), 2, 128, 1, 58}[k]
			}
			f(fmt.Sprint("zeros", z), src)
		}
	}
	for _, s := range portRipple {
		b, _ := hex.DecodeString(s)
		f("ripple", b)
	}
	// The groups of five digits are 0 or 58^5-1 or next to them: the carries
	// arrive when the quotients have been estimated already.
	limit := new(big.Int).Lsh(big.NewInt(1), 8*portSize)
	for k := 0; k < 1000; k++ {
		v := new(big.Int)
		for i := 0; i < portLimbs; i++ {
			l := r.Int64N(portD)
			switch r.IntN(3 + k%3) {
			case 0:
				l = r.Int64N(80)
			case 1:
				l = 0
			case 2:
				l = portD - 1 - r.Int64N(3)
			}
			if i == 0 {
				l = r.Int64N(3361702)
			}
			if i < k%7-3 {
				l = 0
			}
			v.Mul(v, big.NewInt(portD)).Add(v, big.NewInt(l))
		}
		if v.Cmp(limit) >= 0 {
			continue
		}
		f(fmt.Sprint("limbs", k/50), v.FillBytes(src))
	}
	// one group of five digits is small: its sum and the carry from below
	// reach 58^5, so the carries must be resolved exactly
	for k := 0; k < 3*portLimbs; k++ {
		v := new(big.Int)
		for i := 0; i < portLimbs; i++ {
			l := r.Int64N(portD)
			if i == k/3 {
				l = r.Int64N(int64(60*(k%3)) + 1)
			}
			if i == 0 {
				l = r.Int64N(3361702)
			}
			v.Mul(v, big.NewInt(portD)).Add(v, big.NewInt(l))
		}
		if v.Cmp(limit) < 0 {
			f(fmt.Sprint("carry", k/9), v.FillBytes(src))
		}
	}
	// words of zeros and ones
	for k := 0; k < 300; k++ {
		for i := 0; i < portSize; i += 4 {
			binary.BigEndian.PutUint32(src[i:], []uint32{0, 1, 1 << 31, ^uint32(0), ^uint32(0), r.Uint32()}[r.IntN(6)])
		}
		f(fmt.Sprint("words", k/50), src)
	}
	// powers of 58 and their neighbours: the number of digits changes
	for p := big.NewInt(1); p.Cmp(limit) < 0; p = new(big.Int).Mul(p, big.NewInt(58)) {
		for d := int64(-1); d <= 1; d++ {
			f("powers", new(big.Int).Add(p, big.NewInt(d)).FillBytes(src))
		}
	}
}

func portCheck(t *testing.T, rec *golden.Recorder, im golden.Impl[portFn], group string, k int, in []byte) {
	src, dst := golden.New[[portSize]byte](k), golden.New[[48]byte](k/2)
	copy(src[:], in)
	want := refEncode(in)
	var c *golden.Case
	if rec != nil {
		c = rec.Case(im.Name, group, src)
	}
	n := im.Fn(src, dst)
	if n != len(want) || string(dst[:n]) != want {
		t.Fatalf("%s: %x: got %d %q want %q", im.Name, in, n, dst[:min(uint(n), 48)], want)
	}
	if c != nil {
		c.Out(n, dst[:n]) // the bytes after the text are unspecified
	}
	var plain [48]byte
	if n := portEncode(src, &plain); string(plain[:n]) != want {
		t.Fatalf("plain Go code: %x: got %q want %q", in, plain[:n], want)
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		k := 0
		portCases(func(group string, in []byte) {
			k++
			portCheck(t, rec, im, group, k, in)
		})
	})
}

// TestPortFlag calls the function with 0 in R9, which rec.Case never leaves there:
// the arm64 version keeps its flag for a rare carry in that register, and a missing
// assignment shows only if the old value means "no carry".
func TestPortFlag(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		castagnoli := crc32.MakeTable(crc32.Castagnoli)
		portCases(func(group string, in []byte) {
			if !strings.HasPrefix(group, "carry") && !strings.HasPrefix(group, "limbs") {
				return
			}
			src, dst := (*[portSize]byte)(in), new([48]byte)
			want := refEncode(in)
			crc32.Update(1<<32-1, castagnoli, nil) // the arm64 code of hash/crc32 returns with the state 0 in R9
			n := im.Fn(src, dst)
			if n != len(want) || string(dst[:n]) != want {
				t.Fatalf("%s: %x: got %d %q want %q", im.Name, in, n, dst[:min(uint(n), 48)], want)
			}
		})
	})
}

var portTable = func() (t [portWords][portLimbs]uint32) {
	d := big.NewInt(portD)
	for j := range t {
		v, m := new(big.Int).Lsh(big.NewInt(1), uint(32*(portWords-1-j))), new(big.Int)
		for k := portLimbs - 1; k >= 0; k-- {
			v.DivMod(v, d, m)
			t[j][k] = uint32(m.Uint64())
		}
	}
	return t
}()

// portEncode is encode32Generic of solana-go (Apache-2.0): the 32-bit words
// times a table of powers of two in base 58^5, then carries, then digits.
func portEncode(src *[portSize]byte, dst *[48]byte) int {
	var sum [portLimbs]uint64
	for j := 0; j < portWords; j++ {
		w := uint64(binary.BigEndian.Uint32(src[4*j:]))
		for k, t := range &portTable[j] {
			sum[k] += w * uint64(t)
		}
	}
	for k := portLimbs - 1; k > 0; k-- {
		sum[k-1] += sum[k] / portD
		sum[k] %= portD
	}
	var raw [5 * portLimbs]byte
	for k, s := range &sum {
		v := uint32(s)
		raw[5*k+4] = byte(v % 58)
		v /= 58
		raw[5*k+3] = byte(v % 58)
		v /= 58
		raw[5*k+2] = byte(v % 58)
		v /= 58
		raw[5*k+1] = byte(v % 58)
		raw[5*k] = byte(v / 58)
	}
	skip := 0
	for skip < len(raw) && raw[skip] == 0 {
		skip++
	}
	for i := 0; i < portSize && src[i] == 0; i++ {
		skip--
	}
	n := len(raw) - skip
	for i, d := range raw[skip:] {
		dst[i] = portAlphabet[d]
	}
	return n
}

func BenchmarkPort(b *testing.B) {
	r := golden.NewRand(3)
	var in [64][portSize]byte
	for i := range in {
		for j := range in[i] {
			in[i][j] = byte(r.Uint32())
		}
	}
	zero := new([portSize]byte)
	var dst [48]byte
	for _, label := range []string{"random", "zero"} {
		run := func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				if label == "zero" {
					fn(zero, &dst)
				} else {
					fn(&in[i&63], &dst)
				}
			}
		}
		golden.Bench(b, impls, label, portSize, run)
		golden.Ref(b, "go", label, portSize, func(N int) { run(portEncode, N) })
	}
}
