package main

import (
	"testing"
	"unsafe"
)

func TestGetg(t *testing.T) {
	g := getg()
	if g == nil {
		t.Fatal("getg() returned nil")
	}
	if g2 := getg(); g != g2 {
		t.Fatal("getg not stable within a goroutine")
	}
	ch := make(chan unsafe.Pointer, 1)
	go func() { ch <- getg() }()
	g3 := <-ch
	if g3 == nil {
		t.Fatal("goroutine getg() returned nil")
	}
	if g3 == g {
		t.Fatal("different goroutines report the same g")
	}
}

func BenchmarkGetg(b *testing.B) {
	var last unsafe.Pointer
	for i := 0; i < b.N; i++ {
		last = getg()
	}
	if last == nil {
		b.Fatal("nil")
	}
}
