//go:build arm64 || plan9_record

package decoder

import (
	"fmt"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

type portFn = func(p unsafe.Pointer, m *scanMasks)

func refScanBlock(x *[64]byte) (m scanMasks) {
	for i, c := range x {
		switch c {
		case '"':
			m.quote |= 1 << i
		case '\\':
			m.backslash |= 1 << i
		case '[', '{':
			m.open |= 1 << i
		case ']', '}':
			m.close |= 1 << i
		}
	}
	return m
}

func portCheck(t *testing.T, rec *golden.Recorder, im golden.Impl[portFn], group string, k int, x *[64]byte) {
	t.Helper()
	m, want := golden.New[scanMasks](k), refScanBlock(x)
	c := rec.Case(im.Name, group, x)
	im.Fn(unsafe.Pointer(x), m)
	if *m != want {
		t.Fatalf("%s %s: got %x want %x for %x", im.Name, group, *m, want, *x)
	}
	c.Out(m)
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		// the characters, and what one flipped bit makes of them
		const near = "\"\\[]{};=ZXK_^|~y\x02\xa2\xdc\xdb\xdd\xfb\xfd #&*2bLT"
		for k := 0; k < 600; k++ {
			// also at addresses that are not aligned
			x := (*[64]byte)(golden.Off[byte](k%64, 64))
			if k%4 == 0 {
				x = golden.New[[64]byte](k / 4)
			}
			for i := range x {
				switch k % 3 {
				case 0:
					x[i] = near[rng.IntN(len(near))]
				case 1:
					x[i] = byte(rng.Uint32())
				case 2:
					x[i] = "\"\\[]{}  "[rng.IntN(8)]
				}
			}
			portCheck(t, rec, im, fmt.Sprint("k", k%64), k, x)
		}
	})
}

// TestPortValue puts every byte value at every position, alone and everywhere.
func TestPortValue(t *testing.T) {
	rec := golden.Open(t, "value")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for v := 0; v < 256; v++ {
			x := golden.New[[64]byte](v)
			for i := range x {
				x[i] = byte(v)
			}
			portCheck(t, rec, im, fmt.Sprint("v", v/16), v, x)
			for i := range x {
				x[i] = byte(v + i*5)
			}
			portCheck(t, rec, im, fmt.Sprint("v", v/16), v, x)
		}
		for pos := 0; pos < 64; pos++ {
			for _, v := range "\"\\[]{}" {
				x := golden.New[[64]byte](pos)
				*x = [64]byte{}
				x[pos] = byte(v)
				portCheck(t, rec, im, fmt.Sprint("pos", pos), pos, x)
			}
		}
	})
}

var portSink uint64

func portBench(b *testing.B, impls []golden.Impl[portFn]) {
	const blocks = 64
	text := []byte{}
	for i := 0; len(text) < blocks*64; i++ {
		text = fmt.Appendf(text, `{"id":%d,"name":"item \\"%d\\"","tags":["a","b"]},`, i, i*i)
	}
	var m scanMasks
	golden.Bench(b, impls, "n=64", 64, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(unsafe.Pointer(&text[i%blocks*64]), &m)
			portSink += m.quote ^ m.close // as the caller reads them
		}
	})
}

func BenchmarkPort(b *testing.B) {
	portBench(b, impls)
	x := golden.New[[64]byte](0)
	copy(x[:], `{"id":1234,"name":"item \\"5678\\"","tags":["a","b"]},{"id":1235,`)
	var m scanMasks
	golden.Ref(b, "go", "n=64", 64, func(N int) {
		for i := 0; i < N; i++ {
			m = refScanBlock(x)
			portSink += m.quote ^ m.close
		}
	})
}
