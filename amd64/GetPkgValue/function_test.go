package globalvar

import "testing"

// gopkgValue is the package-level variable read by GetPkgValue_amd64.s
// (MOVQ ·gopkgValue(SB), AX).
var gopkgValue = 42

func TestGetPkgValue(t *testing.T) {
	for _, want := range []int{42, 0, -7, 1 << 40, -1, 1<<63 - 1} {
		gopkgValue = want
		if got := GetPkgValue(); got != want {
			t.Errorf("GetPkgValue() with gopkgValue=%d = %d, want %d", want, got, want)
		}
	}
}

var pkgValueSink int

func BenchmarkGetPkgValue(b *testing.B) {
	gopkgValue = 42
	for i := 0; i < b.N; i++ {
		pkgValueSink = GetPkgValue()
	}
}
