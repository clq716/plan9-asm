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
	sizes := []int{1025, 1026, 1032, 2048, 4096, 65536, 1 << 20}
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
var wantSizes = []int{1025, 1025, 1025, 1025, 1026, 1026, 1026, 1026, 1032, 1032, 1032, 1032,
	2048, 2048, 2048, 2048, 4096, 4096, 4096, 4096, 65536, 65536, 65536, 65536,
	1 << 20, 1 << 20, 1 << 20, 1 << 20}

var wantResults = []int{0, 53, 56, 978, 0, 55, 56, 977, 0, 55, 58, 984,
	0, 106, 107, 1951, 0, 209, 212, 3900, 0, 3281, 3284, 0,
	0, 52433, 52436, 0}

func TestCalcBlockSizeVectors(t *testing.T) {
	inputs := blockInputs()
	if len(inputs) != len(wantResults) {
		t.Fatalf("generated %d inputs, have %d expected results", len(inputs), len(wantResults))
	}
	var tmp [32768]byte
	for i, src := range inputs {
		if len(src) != wantSizes[i] {
			t.Fatalf("input %d has length %d, want %d", i, len(src), wantSizes[i])
		}
		if got := calcBlockSize(src, &tmp); got != wantResults[i] {
			t.Fatalf("input %d (len %d): got %d, want %d", i, len(src), got, wantResults[i])
		}
	}
}

// The caller pools the scratch table, so the slice has to zero it itself.
func TestCalcBlockSizeIgnoresTableContents(t *testing.T) {
	src := blockInputs()[1]
	var clean, dirty [32768]byte
	for i := range dirty {
		dirty[i] = 0xff
	}
	want := wantResults[1]
	if got := calcBlockSize(src, &clean); got != want {
		t.Fatalf("clean table: got %d, want %d", got, want)
	}
	if got := calcBlockSize(src, &dirty); got != want {
		t.Fatalf("dirty table: got %d, want %d", got, want)
	}
}

func TestCalcBlockSizeContract(t *testing.T) {
	inputs := blockInputs()
	var tmp [32768]byte

	if got := calcBlockSize(inputs[0], &tmp); got != 0 {
		t.Fatalf("incompressible input: got %d, want 0", got)
	}
	got := calcBlockSize(inputs[1], &tmp)
	if got <= 0 || got >= len(inputs[1]) {
		t.Fatalf("compressible input: got %d, want an estimate in (0, %d)", got, len(inputs[1]))
	}
}

// A longer run of identical bytes never estimates smaller than a shorter one.
func TestCalcBlockSizeMonotonicOnRuns(t *testing.T) {
	var tmp [32768]byte
	prev := 0
	for _, n := range []int{1025, 2048, 4096, 65536, 1 << 20} {
		src := make([]byte, n)
		got := calcBlockSize(src, &tmp)
		if got < prev {
			t.Fatalf("len %d: got %d, want at least %d", n, got, prev)
		}
		prev = got
	}
}

func BenchmarkCalcBlockSize(b *testing.B) {
	src := blockInputs()[25]
	var tmp [32768]byte
	b.SetBytes(int64(len(src)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		calcBlockSize(src, &tmp)
	}
}
