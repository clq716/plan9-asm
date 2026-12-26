//go:build arm64 || plan9_record

package sm3

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(dig *digest, p []byte)

// portOther is the arm64 code of the original project, if this is arm64.
var portOther portFn

func portCase(t *testing.T, rec *golden.Recorder, im golden.Impl[portFn], group string, dig *digest, p []byte) {
	t.Helper()
	want, fast := *dig, *dig
	refBlocks(&want.h, p)
	refGeneric(&fast, p)
	if fast != want {
		t.Fatalf("%s: the two references disagree", group)
	}
	c := rec.Case(im.Name, group, dig, p)
	im.Fn(dig, p)
	if *dig != want {
		t.Fatalf("%s %s: got %08x want %08x", im.Name, group, *dig, want)
	}
	c.Out(dig)
}

func TestPort(t *testing.T) {
	// The amd64 version reads up to 63 bytes behind the last whole block.
	golden.SlackAMD64(64)
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		// random contents, including the fields that must not change
		state := func(k int) *digest {
			d := golden.New[digest](k)
			golden.Fill(rng, d.h[:])
			golden.Fill(rng, d.x[:])
			d.nx, d.len = rng.Int(), rng.Uint64()
			return d
		}
		// Whole blocks, and partial blocks at the end, which are ignored.
		for _, nb := range []int{1, 2, 3, 4, 5, 8, 9, 16, 17} {
			for k, tail := range []int{0, 0, 0, 0, 1, 31, 32, 63} {
				d, p := state(k), golden.Place[byte](k, 64*nb+tail)
				golden.Fill(rng, p)
				portCase(t, rec, im, fmt.Sprint("blocks", nb), d, p)
			}
		}
		for k := 0; k < 32; k++ {
			d, p := state(k), golden.Place[byte](k, 64*2)
			golden.FillEdge(rng, d.h[:])
			golden.FillEdge(rng, p)
			portCase(t, rec, im, "extremes", d, p)
		}
		// A single one-bit in every message position.
		for i := 0; i < 512; i += 7 {
			d, p := state(i), golden.Place[byte](i, 64)
			clear(p)
			p[i/8] = 1 << (i % 8)
			portCase(t, rec, im, "onebit", d, p)
		}
		for i := 0; i < 16; i++ {
			d, p := state(i), golden.Off[byte](i, 64*2)
			golden.Fill(rng, p)
			portCase(t, rec, im, "offset", d, p)
		}
	})
}

// TestPortDigest hashes the two examples of appendix A of the standard.
func TestPortDigest(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for _, v := range []struct{ msg, want string }{
			{"abc", "66c7f0f462eeedd9d1f2d46bdc10e4e24167c4875cf2f7a2297da02b8f4ba8e0"},
			{"abcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcd", "debe9ff92275b8a138604889c18e5a4d6fdb70e5387e5765293dcba39c0c5732"},
		} {
			p := append([]byte(v.msg), 0x80)
			for len(p)%64 != 56 {
				p = append(p, 0)
			}
			p = binary.BigEndian.AppendUint64(p, 8*uint64(len(v.msg)))
			d := digest{h: refIV}
			im.Fn(&d, p)
			var sum []byte
			for _, x := range d.h {
				sum = binary.BigEndian.AppendUint32(sum, x)
			}
			if got := hex.EncodeToString(sum); got != v.want {
				t.Fatalf("%s: SM3(%q) = %s, want %s", im.Name, v.msg, got, v.want)
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, nb := range []int{1, 4, 16, 256} {
		n := 64 * nb
		p, label := make([]byte, n), fmt.Sprint("n=", n)
		golden.Fill(golden.NewRand(1), p)
		d := digest{h: refIV}
		golden.Bench(b, impls, label, n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(&d, p)
			}
		})
		golden.Ref(b, "go", label, n, func(N int) {
			for i := 0; i < N; i++ {
				refGeneric(&d, p)
			}
		})
		if portOther != nil {
			golden.Ref(b, "asm:gmsm", label, n, func(N int) {
				for i := 0; i < N; i++ {
					portOther(&d, p)
				}
			})
		}
	}
}
