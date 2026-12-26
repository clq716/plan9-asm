//go:build !purego && (!goexperiment.simd || go1.27)

// Differential test of validatePrefixAndSuffixLengthValuesAVX2 against the
// upstream scalar validation (byte_array_amd64.go): prefix lengths must be
// non-negative and non-decreasing w.r.t. the previous p+n; suffix lengths
// must be non-negative; the returned totals are the sums up to the point of
// validation and ok reports whether the whole sequence passed, including
// totalSuffixLength <= maxLength.
package delta

import (
	"math/rand"
	"testing"
)

var rotateLeft32 = [8]uint32{7, 0, 1, 2, 3, 4, 5, 6}

func refValidate(prefix, suffix []int32, maxLength int) (totalPrefixLength, totalSuffixLength int, ok bool) {
	lastValueLength := 0
	ok = true
	for i := range prefix {
		p := int(prefix[i])
		n := int(suffix[i])
		if p < 0 || n < 0 || p > lastValueLength {
			ok = false
			return
		}
		totalPrefixLength += p
		totalSuffixLength += n
		lastValueLength = p + n
	}
	if totalSuffixLength > maxLength {
		ok = false
	}
	return
}

func TestValidatePrefixAndSuffixLengthValues(t *testing.T) {
	cases := []struct {
		name      string
		prefix    []int32
		suffix    []int32
		maxLength int
	}{
		{"valid", []int32{0, 2, 2, 5}, []int32{10, 8, 6, 3}, 100},
		{"empty", nil, nil, 100},
		{"suffix-too-long", []int32{0, 0, 0}, []int32{10, 10, 10}, 25},
		{"negative-prefix", []int32{0, -1, 0}, []int32{1, 1, 1}, 100},
		{"negative-suffix", []int32{0, 0, 0}, []int32{1, -1, 1}, 100},
		{"prefix-out-of-bounds", []int32{0, 3, 1}, []int32{1, 1, 1}, 100},
		{"single", []int32{0}, []int32{7}, 7},
		{"single-too-long", []int32{0}, []int32{8}, 7},
	}
	for _, c := range cases {
		wantP, wantS, wantOK := refValidate(c.prefix, c.suffix, c.maxLength)
		gotP, gotS, gotOK := validatePrefixAndSuffixLengthValuesAVX2(c.prefix, c.suffix, c.maxLength)
		if gotOK != wantOK || gotP != wantP || gotS != wantS {
			t.Errorf("%s: got (%d,%d,%v), want (%d,%d,%v)", c.name, gotP, gotS, gotOK, wantP, wantS, wantOK)
		}
	}
	prng := rand.New(rand.NewSource(18))
	for iter := 0; iter < 16; iter++ {
		n := 1 + prng.Intn(64)
		prefix := make([]int32, n)
		suffix := make([]int32, n)
		last := 0
		for i := 0; i < n; i++ {
			p := 0
			if last > 0 && prng.Intn(2) == 0 {
				p = prng.Intn(last + 1)
			}
			s := int32(prng.Intn(16))
			prefix[i], suffix[i] = int32(p), s
			last = p + int(s)
		}
		maxLength := 100 + prng.Intn(200)
		wantP, wantS, wantOK := refValidate(prefix, suffix, maxLength)
		gotP, gotS, gotOK := validatePrefixAndSuffixLengthValuesAVX2(prefix, suffix, maxLength)
		if gotOK != wantOK || gotP != wantP || gotS != wantS {
			t.Fatalf("iter %d: got (%d,%d,%v), want (%d,%d,%v)", iter, gotP, gotS, gotOK, wantP, wantS, wantOK)
		}
	}
}

func BenchmarkValidatePrefixAndSuffixLengthValuesAVX2(b *testing.B) {
	prefix := make([]int32, 256)
	suffix := make([]int32, 256)
	for i := 0; i < b.N; i++ {
		validatePrefixAndSuffixLengthValuesAVX2(prefix, suffix, 1<<30)
	}
}
