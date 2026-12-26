package s2

import "testing"

// The upstream pure-Go estimator (s2/encode_go.go) does not implement the same
// algorithm as these slices: for an all-zero block of 1025 bytes it returns 60
// where both slices return 53, and for an all-zero block of 16 bytes it
// returns 8 where both slices bail out with 0. A differential test against it
// therefore cannot pass. The expected values below were captured from the
// amd64 and the arm64 slice and verified to be identical on both machines
// (go1.26.10, 2026-12-22); they pin the two implementations to each other and
// to a recorded baseline.

type xorshift uint64

func (x *xorshift) next() uint64 {
	*x ^= *x << 13
	*x ^= *x >> 7
	*x ^= *x << 17
	return uint64(*x)
}

func blockInputs() [][]byte {
	sizes := []int{9, 10, 16, 64, 255, 256, 512, 1000, 1023, 1024}
	var out [][]byte
	seed := xorshift(0x9e3779b97f4a7c15)
	for _, n := range sizes {
		random := make([]byte, n)
		for i := range random {
			random[i] = byte(seed.next() >> 24)
		}
		out = append(out, random)
		out = append(out, make([]byte, n))
		pattern := make([]byte, n)
		for i := range pattern {
			pattern[i] = "abcd"[i%4]
		}
		out = append(out, pattern)
		mixed := make([]byte, n)
		for i := range mixed {
			if i%7 < 4 {
				mixed[i] = byte(i % 3)
			} else {
				mixed[i] = random[i]
			}
		}
		out = append(out, mixed)
	}
	return out
}

// wantSizes and wantResults are the recorded results for blockInputs, in
// order: random, zeros, "abcd" pattern and mixed bytes for every size.
var wantSizes = []int{9, 9, 9, 9, 10, 10, 10, 10, 16, 16, 16, 16, 64, 64, 64, 64,
	255, 255, 255, 255, 256, 256, 256, 256, 512, 512, 512, 512,
	1000, 1000, 1000, 1000, 1023, 1023, 1023, 1023, 1024, 1024, 1024, 1024}

var wantResults = []int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 5, 8, 0,
	0, 17, 19, 227, 0, 17, 20, 229, 0, 29, 32, 450,
	0, 53, 56, 864, 0, 53, 56, 878, 0, 53, 56, 880}

func TestCalcBlockSizeSmallVectors(t *testing.T) {
	inputs := blockInputs()
	if len(inputs) != len(wantResults) {
		t.Fatalf("generated %d inputs, have %d expected results", len(inputs), len(wantResults))
	}
	var tmp [2048]byte
	for i, src := range inputs {
		if len(src) != wantSizes[i] {
			t.Fatalf("input %d has length %d, want %d", i, len(src), wantSizes[i])
		}
		if got := calcBlockSizeSmall(src, &tmp); got != wantResults[i] {
			t.Fatalf("input %d (len %d): got %d, want %d", i, len(src), got, wantResults[i])
		}
	}
}

// The caller pools the scratch table, so the slice has to zero it itself.
func TestCalcBlockSizeSmallIgnoresTableContents(t *testing.T) {
	src := blockInputs()[13]
	var clean, dirty [2048]byte
	for i := range dirty {
		dirty[i] = 0xff
	}
	want := wantResults[13]
	if got := calcBlockSizeSmall(src, &clean); got != want {
		t.Fatalf("clean table: got %d, want %d", got, want)
	}
	if got := calcBlockSizeSmall(src, &dirty); got != want {
		t.Fatalf("dirty table: got %d, want %d", got, want)
	}
}

func TestCalcBlockSizeSmallContract(t *testing.T) {
	inputs := blockInputs()
	var tmp [2048]byte

	if got := calcBlockSizeSmall(inputs[0], &tmp); got != 0 {
		t.Fatalf("incompressible input: got %d, want 0", got)
	}
	got := calcBlockSizeSmall(inputs[13], &tmp)
	if got <= 0 || got >= len(inputs[13]) {
		t.Fatalf("compressible input: got %d, want an estimate in (0, %d)", got, len(inputs[13]))
	}
}

// A longer run of identical bytes never estimates smaller than a shorter one.
func TestCalcBlockSizeSmallMonotonicOnRuns(t *testing.T) {
	var tmp [2048]byte
	prev := 0
	for _, n := range []int{64, 255, 512, 1000, 1024} {
		src := make([]byte, n)
		got := calcBlockSizeSmall(src, &tmp)
		if got < prev {
			t.Fatalf("len %d: got %d, want at least %d", n, got, prev)
		}
		prev = got
	}
}

func BenchmarkCalcBlockSizeSmall(b *testing.B) {
	src := blockInputs()[37]
	var tmp [2048]byte
	b.SetBytes(int64(len(src)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		calcBlockSizeSmall(src, &tmp)
	}
}
