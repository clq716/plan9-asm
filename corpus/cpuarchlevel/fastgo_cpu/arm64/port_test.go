//go:build linux && (arm64 || plan9_record)

package cpu

import (
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func() int

func TestPort(t *testing.T) {
	want := refLevel()
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for i := 0; i < 20; i++ {
			c := rec.Case(im.Name, "level")
			got := im.Fn()
			if got != want {
				t.Fatalf("%s: level %d, /proc/cpuinfo says %d", im.Name, got, want)
			}
			c.Out(got == want) // the level itself differs between the machines
		}
	})
}

var portSink int

func BenchmarkPort(b *testing.B) {
	golden.Bench(b, impls, "call", 0, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			portSink = fn()
		}
	})
}
