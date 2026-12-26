// The reference follows the generic block function of golang/go, src/crypto/md5/md5block.go (BSD-3-Clause).

package md5

import (
	"encoding/binary"
	"fmt"
	"math"
	"math/bits"
	"testing"

	upstream "plan9asm/amd64_arm64_opt/block/linux_cloudflare_go_md5/upstream"
	"plan9asm/amd64_arm64_opt/internal/check"
)

type optFn = func(dig *digest, p []byte)

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialBlock)},
	{Name: "opt", Fn: block},
}

var (
	refK [64]uint32 // floor(2^32 * abs(sin(i+1)))
	refS = [4][4]int{{7, 12, 17, 22}, {5, 9, 14, 20}, {4, 11, 16, 23}, {6, 10, 15, 21}}
)

func init() {
	for i := range refK {
		refK[i] = uint32(math.Floor(math.Abs(math.Sin(float64(i+1))) * (1 << 32)))
	}
}

// refBlock follows the definition in RFC 1321, section 3.4.
func refBlock(s *[4]uint32, p []byte) {
	var x [16]uint32
	for ; len(p) >= 64; p = p[64:] {
		for i := range x {
			x[i] = binary.LittleEndian.Uint32(p[4*i:])
		}
		a, b, c, d := s[0], s[1], s[2], s[3]
		for i := range refK {
			var f uint32
			var g int
			switch i / 16 {
			case 0:
				f, g = b&c|^b&d, i
			case 1:
				f, g = b&d|c&^d, 5*i+1
			case 2:
				f, g = b^c^d, 3*i+5
			case 3:
				f, g = c^(b|^d), 7*i
			}
			a, b, c, d = d, b+bits.RotateLeft32(a+f+refK[i]+x[g&15], refS[i/16][i&3]), b, c
		}
		s[0] += a
		s[1] += b
		s[2] += c
		s[3] += d
	}
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		for _, n := range check.Lens(0, 1, 63, 64, 65, 127, 128, 129, 191, 192, 200, 256, 1000, 4096+63) {
			for k := 0; k < 4; k++ {
				p := check.Place[byte](k, n)
				check.Fill(rng, p)
				if k == 3 {
					for i := range p {
						p[i] = 0xff
					}
				}
				d := check.New[digest](k)
				check.Fill(rng, d.x[:]) // the fields behind s must keep their contents
				d.nx, d.len = int(rng.Uint32()), rng.Uint64()
				check.Fill(rng, d.s[:])
				if k == 1 {
					d.s = [4]uint32{0x67452301, 0xefcdab89, 0x98badcfe, 0x10325476}
				}
				want := d.s
				refBlock(&want, p)
				c := rec.Case(im.Name, fmt.Sprint("n", n), p)
				im.Fn(d, p)
				if d.s != want {
					t.Fatalf("%s n=%d k=%d: got %x want %x", im.Name, n, k, d.s, want)
				}
				c.Out(d)
			}
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	for _, n := range []int{64, 1024, 8192} {
		p := make([]byte, n)
		check.Fill(check.NewRand(3), p)
		var d digest
		check.Bench(b, impls, fmt.Sprint("n=", n), n, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(&d, p)
			}
		})
	}
}
