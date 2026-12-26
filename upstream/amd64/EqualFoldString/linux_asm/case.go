package ascii

import "testing"
import "strings"

func Check(t *testing.T) {

	for n := 0; n < 260; n++ {
		a := strings.Repeat("AbCD[", n)
		c := strings.ToLower(a)
		for _, x := range []string{a, c, a + "x", ""} {
			if got, want := EqualFoldString(a, x), strings.EqualFold(a, x); got != want {
				t.Fatalf("n=%d got=%t want=%t", n, got, want)
			}
		}
		if n > 0 && EqualFoldString(a, c[:len(c)-1]+"_") {
			t.Fatalf("expected mismatch at tail n=%d", n)
		}
	}
}
func Measure(b *testing.B) {
	a := strings.Repeat("AbCD[", 200)
	c := strings.ToLower(a)
	b.SetBytes(int64(len(a) * 2))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		EqualFoldString(a, c)
	}
}
