//go:build arm64 || plan9_record

package mlkem

import (
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(f *ringElement, buf *[128]byte)

const (
	refQ   = 3329
	refEta = 2
)

// refSample is FIPS 203, Algorithm 8, on single bits.
func refSample(f *ringElement, buf *[128]byte) {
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
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		place := 0
		run := func(group string, in *[128]byte) {
			t.Helper()
			buf, f := golden.New[[128]byte](place), golden.New[ringElement](place/2)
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
		var buf [128]byte
		run("zero", &buf)
		for v := range 256 { // every byte value at every position
			for i := range buf {
				buf[i] = byte(v + i*37)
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
func refFast(f *ringElement, buf *[128]byte) {
	once := func(x uint16) fieldElement { return fieldElement(x + x>>15*refQ) }
	for i, b := range buf {
		d := b&0x55 + b>>1&0x55
		f[2*i&(n-1)] = once(uint16(d&3) - uint16(d>>2&3))
		f[(2*i+1)&(n-1)] = once(uint16(d>>4&3) - uint16(d>>6))
	}
}

func TestPortFastReference(t *testing.T) {
	var buf [128]byte
	golden.Fill(golden.NewRand(2), buf[:])
	var f, want ringElement
	refFast(&f, &buf)
	if refSample(&want, &buf); f != want {
		t.Fatal("the benchmark reference is wrong")
	}
}

func BenchmarkPort(b *testing.B) {
	buf, f := new([128]byte), new(ringElement)
	golden.Fill(golden.NewRand(3), buf[:])
	golden.Bench(b, impls, "n=256", 128, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(f, buf)
		}
	})
	golden.Ref(b, "go", "n=256", 128, func(N int) {
		for i := 0; i < N; i++ {
			refFast(f, buf)
		}
	})
}
