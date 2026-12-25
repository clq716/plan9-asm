//go:build linux

package cpu

import (
	"testing"

	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "arm64", Fn: cpuArchLevel},
}

// refLevel derives the level from /proc/cpuinfo.
func refLevel() int {
	switch {
	case !golden.Has("asimd"):
		return 0
	case !golden.Has("sve"):
		return 1
	case !golden.Has("sve2"):
		return 2
	}
	return 3
}

// TestPortLevel checks the levels of CPUs that are not at hand.
func TestPortLevel(t *testing.T) {
	rng := golden.NewRand(1)
	for i := 0; i < 4000; i++ {
		simd, sve, sve2 := []uint64{0, 1, 15}[i%3], uint64(i/3%2), []uint64{0, 1, 2, 3}[i/6%4]
		pfr0, zfr0 := rng.Uint64(), rng.Uint64()
		if i%2 == 0 { // the other fields must not matter
			pfr0, zfr0 = 0, 0
		}
		pfr0 = pfr0&^(15<<20|15<<32) | simd<<20 | sve<<32
		zfr0 = zfr0&^15 | sve2
		want := 0
		if simd != 15 {
			want = 1
			if sve != 0 {
				want = 2
				if sve2 != 0 {
					want = 3
				}
			}
		}
		if got := levelOf(pfr0, zfr0); got != want {
			t.Fatalf("pfr0=%#x zfr0=%#x: level %d, want %d", pfr0, zfr0, got, want)
		}
	}
}

// TestPortStale calls the function when R0, which receives the ID register, holds
// the result of another call: 1, which would look like a CPU without SVE, or 0.
func TestPortStale(t *testing.T) {
	want := refLevel()
	for _, pfr0 := range []uint64{0, 15 << 20} {
		levelOf(pfr0, 0)
		if got := cpuArchLevel(); got != want {
			t.Fatalf("after levelOf(%#x, 0): level %d, want %d", pfr0, got, want)
		}
	}
}
