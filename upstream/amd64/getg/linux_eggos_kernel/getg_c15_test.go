package kernel

import "testing"

func TestGetg(t *testing.T) {
	g := getg()
	if g == 0 {
		t.Fatal("getg() returned 0")
	}
	if g2 := getg(); g != g2 {
		t.Fatal("getg not stable within a goroutine")
	}
	ch := make(chan uintptr, 1)
	go func() { ch <- getg() }()
	g3 := <-ch
	if g3 == 0 {
		t.Fatal("goroutine getg() returned 0")
	}
	if g3 == g {
		t.Fatal("different goroutines report the same g")
	}
}

func BenchmarkGetg(b *testing.B) {
	var last uintptr
	for i := 0; i < b.N; i++ {
		last = getg()
	}
	if last == 0 {
		b.Fatal("zero")
	}
}
