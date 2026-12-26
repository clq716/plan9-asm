//go:build arm64 || plan9_record

package sm3

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(dig **[8]uint32, p **byte, buffer *byte, blocks int)

// portScratch is what the amd64 version uses.
const portScratch = 256 + 68*32

func portCase(t *testing.T, rec *golden.Recorder, im golden.Impl[portFn], group string, k int, dig *[8]*[8]uint32, msg *[8][]byte) {
	t.Helper()
	blocks := len(msg[0]) / 64
	var want [8][8]uint32
	p := golden.New[[8]*byte](k)
	digs := golden.New[[8]*[8]uint32](k / 2)
	*digs = *dig
	in, out := []any{blocks}, []any{}
	for i := range want {
		want[i] = *dig[i]
		fast := want[i]
		refBlocks(&want[i], msg[i])
		refGeneric(&fast, msg[i])
		if fast != want[i] {
			t.Fatalf("%s: the two references disagree", group)
		}
		p[i] = &msg[i][0]
		in = append(in, dig[i], msg[i])
		out = append(out, dig[i])
	}
	ptrs := *p
	buffer := golden.Off[byte](16*(k%8), portScratch)
	if k%3 == 0 {
		buffer = golden.Place[byte](k, portScratch)
	}
	c := rec.Case(im.Name, group, in...)
	im.Fn(&digs[0], &p[0], &buffer[0], blocks)
	for i := range want {
		if *dig[i] != want[i] {
			t.Fatalf("%s %s stream %d: got %08x want %08x", im.Name, group, i, *dig[i], want[i])
		}
	}
	if *digs != *dig || *p != ptrs {
		t.Fatalf("%s %s: a pointer table was changed", im.Name, group)
	}
	c.Out(out...)
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		// Eight different states and messages, each next to an inaccessible
		// page and in an order that has nothing to do with the addresses.
		args := func(k, blocks int) (dig [8]*[8]uint32, msg [8][]byte) {
			for _, i := range rng.Perm(8) {
				dig[i], msg[i] = golden.New[[8]uint32](k+i/2), golden.Place[byte](k+i, 64*blocks)
				golden.Fill(rng, dig[i][:])
				golden.Fill(rng, msg[i])
			}
			return
		}
		for _, blocks := range []int{1, 2, 3, 5, 9} {
			for k := 0; k < 6; k++ {
				dig, msg := args(k, blocks)
				portCase(t, rec, im, fmt.Sprint("blocks", blocks), k, &dig, &msg)
			}
		}
		for k := 0; k < 16; k++ {
			dig, msg := args(k, 1+k%2)
			for i := range msg {
				golden.FillEdge(rng, dig[i][:])
				golden.FillEdge(rng, msg[i])
			}
			portCase(t, rec, im, "extremes", k, &dig, &msg)
		}
		// All streams start alike and one bit of one message is set.
		for k := 0; k < 64; k++ {
			dig, msg := args(k, 1)
			for i := range msg {
				*dig[i] = refIV
				clear(msg[i])
			}
			msg[k%8][k] = 1 << (k / 8)
			portCase(t, rec, im, "onebit", k, &dig, &msg)
		}
		// Contiguous states, one message for all, unaligned messages.
		for k := 0; k < 8; k++ {
			dig, msg := args(k, 2)
			states := golden.New[[8][8]uint32](k)
			for i := range dig {
				golden.Fill(rng, states[i][:])
				dig[i], msg[i] = &states[i], msg[0]
			}
			portCase(t, rec, im, "onemessage", k, &dig, &msg)
			dig, _ = args(k, 1)
			for i := range msg {
				msg[i] = golden.Off[byte](2*i+k%2, 128)
				golden.Fill(rng, msg[i])
			}
			portCase(t, rec, im, "offset", k, &dig, &msg)
		}
	})
}

// TestPortDigest hashes the two examples of appendix A of the standard in all
// eight streams.
func TestPortDigest(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for _, v := range []struct{ msg, want string }{
			{"abc", "66c7f0f462eeedd9d1f2d46bdc10e4e24167c4875cf2f7a2297da02b8f4ba8e0"},
			{"abcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcd", "debe9ff92275b8a138604889c18e5a4d6fdb70e5387e5765293dcba39c0c5732"},
		} {
			m := append([]byte(v.msg), 0x80)
			for len(m)%64 != 56 {
				m = append(m, 0)
			}
			m = binary.BigEndian.AppendUint64(m, 8*uint64(len(v.msg)))
			var dig [8]*[8]uint32
			var p [8]*byte
			for i := range dig {
				iv := refIV
				dig[i], p[i] = &iv, &m[0]
			}
			buffer := make([]byte, portScratch)
			im.Fn(&dig[0], &p[0], &buffer[0], len(m)/64)
			for i := range dig {
				var sum []byte
				for _, x := range dig[i] {
					sum = binary.BigEndian.AppendUint32(sum, x)
				}
				if got := hex.EncodeToString(sum); got != v.want {
					t.Fatalf("%s: SM3(%q) = %s in stream %d, want %s", im.Name, v.msg, got, i, v.want)
				}
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, blocks := range []int{1, 2, 16, 64} {
		var dig [8]*[8]uint32
		var p [8]*byte
		var msg [8][]byte
		rng := golden.NewRand(1)
		for i := range dig {
			iv := refIV
			msg[i] = make([]byte, 64*blocks)
			golden.Fill(rng, msg[i])
			dig[i], p[i] = &iv, &msg[i][0]
		}
		buffer := make([]byte, 3456)
		n, label := 8*64*blocks, fmt.Sprint("blocks=", blocks)
		golden.Bench(b, impls, label, n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(&dig[0], &p[0], &buffer[0], blocks)
			}
		})
		golden.Ref(b, "go", label, n, func(N int) {
			for i := 0; i < N; i++ {
				for j := range dig {
					refGeneric(dig[j], msg[j])
				}
			}
		})
	}
}
