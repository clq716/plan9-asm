package keyset

import "testing"
import "strconv"

func sample(n int) []byte {
	set := make([]byte, n*16)
	for i := 0; i < n; i++ {
		copy(set[16*i:], strconv.Itoa(i))
	}
	return set
}
func Check(t *testing.T) {

	for n := 0; n <= 32; n++ {
		set := sample(n)
		for i := 0; i <= n; i++ {
			key := []byte(strconv.Itoa(i))
			if j := Lookup(set, key); j != i {
				t.Fatalf("n=%d i=%d got=%d", n, i, j)
			}
		}
		if j := Lookup(set, []byte("not-a-key")); j != n {
			t.Fatal(j)
		}
	}

}
func Measure(b *testing.B) {
	set := sample(32)
	key := []byte("21")

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Lookup(set, key)
	}
}
