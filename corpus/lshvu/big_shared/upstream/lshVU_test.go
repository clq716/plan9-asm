package big

import "testing"

type Word = uint

// refLsh replicates math/big's lshVU: z = x << s, c = bits shifted out of
// the top word. The assembly requires 1 <= s < 64 (callers guarantee it).
func refLsh(z, x []Word, s uint) (c Word) {
	c = x[len(x)-1] >> (64 - s)
	for i := len(x) - 1; i > 0; i-- {
		z[i] = x[i]<<s | x[i-1]>>(64-s)
	}
	z[0] = x[0] << s
	return c
}

func fillW(a []Word, seed uint64) {
	for i := range a {
		seed = seed*6364136223846793005 + 1442695040888963407
		a[i] = Word(seed >> 16)
	}
}

func TestLshVU(t *testing.T) {
	for _, n := range []int{1, 2, 3, 4, 5, 8, 16, 33} {
		for _, s := range []uint{1, 7, 31, 32, 63} {
			x := make([]Word, n)
			z := make([]Word, n)
			fillW(x, uint64(n)*1000+uint64(s))
			got := lshVU(z, x, s)
			want := refLsh(z, x, s)
			if got != want {
				t.Fatalf("n=%d s=%d: c = %#x, want %#x", n, s, got, want)
			}
			for i := range z {
				w := x[i]<<s | func() Word {
					if i == 0 {
						return 0
					}
					return x[i-1] >> (64 - s)
				}()
				if z[i] != w {
					t.Fatalf("n=%d s=%d: z[%d] = %#x, want %#x", n, s, i, z[i], w)
				}
			}
		}
	}
	// shifting the top bits out: c must capture all high bits
	x := []Word{0, 0, 0xFFFFFFFFFFFFFFFF}
	z := make([]Word, 3)
	c := lshVU(z, x, 32)
	if c != 0xFFFFFFFF {
		t.Fatalf("c = %#x, want 0xFFFFFFFF", c)
	}
	if z[2] != 0xFFFFFFFF00000000 || z[1] != 0 || z[0] != 0 {
		t.Fatalf("z = {%#x %#x %#x}", z[0], z[1], z[2])
	}
}

func BenchmarkLshVU(b *testing.B) {
	x := make([]Word, 64)
	z := make([]Word, 64)
	fillW(x, 5)
	b.SetBytes(8 * 64)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		lshVU(z, x, 13)
	}
}
