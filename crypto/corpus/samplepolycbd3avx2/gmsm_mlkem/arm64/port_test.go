//go:build arm64 || plan9_record

package mlkem

import (
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(f *ringElement, buf *[192]byte)

const (
	refQ   = 3329
	refEta = 3
)

// refSample is FIPS 203, Algorithm 8, on single bits.
func refSample(f *ringElement, buf *[192]byte) {
	bit := func(i int) int { return int(buf[i/8] >> (i % 8) & 1) }
	for i := range f {
		x := 0
		for j := range refEta {
			x += bit(2*i*refEta+j) - bit(2*i*refEta+refEta+j)
		}
		f[i] = fieldElement((x + refQ) % refQ)
	}
}

func TestPort(t *testing.T) {
	golden.SlackAMD64(64) // the original reads 8 bytes behind buf
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		place := 0
		run := func(group string, in *[192]byte) {
			t.Helper()
			buf, f := golden.New[[192]byte](place), golden.New[ringElement](place/2)
			place++
			*buf = *in
			var want ringElement
			refSample(&want, in)
			c := rec.Case(im.Name, group, buf)
			im.Fn(f, buf)
			if d := golden.Diff(f[:], want[:]); d != "" {
				t.Fatalf("%s %s: %s", im.Name, group, d)
			}
			c.Out(f)
		}
		var buf [192]byte
		run("zero", &buf)
		for v := range 64 { // every 6-bit group at every position
			clear(buf[:])
			for i := range n {
				w := uint16(v+i*11) & 63 << (6 * i % 8)
				buf[6*i/8] |= byte(w)
				if w > 255 {
					buf[6*i/8+1] |= byte(w >> 8)
				}
			}
			run("values", &buf)
		}
		for i := 0; i < 8*len(buf); i += 5 { // a single bit
			clear(buf[:])
			buf[i/8] = 1 << (i % 8)
			run("bit", &buf)
		}
		for range 32 {
			golden.Fill(rng, buf[:])
			run("random", &buf)
		}
	})
}

// refFast is a good portable version.
func refFast(f *ringElement, buf *[192]byte) {
	once := func(x uint16) fieldElement { return fieldElement(x + x>>15*refQ) }
	for i := 0; i < n/4; i++ {
		b := uint32(buf[3*i]) | uint32(buf[3*i+1])<<8 | uint32(buf[3*i+2])<<16
		d := b&0x249249 + b>>1&0x249249 + b>>2&0x249249
		g := f[4*i : 4*i+4 : 4*i+4]
		g[0] = once(uint16(d&7) - uint16(d>>3&7))
		g[1] = once(uint16(d>>6&7) - uint16(d>>9&7))
		g[2] = once(uint16(d>>12&7) - uint16(d>>15&7))
		g[3] = once(uint16(d>>18&7) - uint16(d>>21))
	}
}

func TestPortFastReference(t *testing.T) {
	var buf [192]byte
	golden.Fill(golden.NewRand(2), buf[:])
	var f, want ringElement
	refFast(&f, &buf)
	if refSample(&want, &buf); f != want {
		t.Fatal("the benchmark reference is wrong")
	}
}

func BenchmarkPort(b *testing.B) {
	buf, f := new([192]byte), new(ringElement)
	golden.Fill(golden.NewRand(3), buf[:])
	golden.Bench(b, impls, "n=256", 192, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(f, buf)
		}
	})
	golden.Ref(b, "go", "n=256", 192, func(N int) {
		for i := 0; i < N; i++ {
			refFast(f, buf)
		}
	})
}
