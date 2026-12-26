package algo

import (
	"bytes"
	"testing"
	"unsafe"
)

// TestBoundaryInputs places short slices on both sides of a page boundary and surrounds them with matches.
func TestBoundaryInputs(t *testing.T) {
	const page = 4096
	buf := bytes.Repeat([]byte{'A'}, 3*page)
	boundary := page + int(-uintptr(unsafe.Pointer(&buf[0]))%page)
	for back := 0; back <= 80; back++ {
		for n := 0; n <= 80; n++ {
			x := buf[boundary-back : boundary-back+n]
			for i := range x {
				x[i] = 'x'
			}
			for pos := -1; pos < n; pos++ {
				for other := pos; other < n; other += 7 {
					if pos >= 0 {
						x[other], x[pos] = 'A', 'B'
					}
					if got, want := lastIndexByteTwo(x, 'A', 'B'), bytes.LastIndexAny(x, "AB"); got != want {
						t.Fatalf("back=%d n=%d pos=%d other=%d got=%d want=%d", back, n, pos, other, got, want)
					}
					if pos < 0 {
						break
					}
					x[other], x[pos] = 'x', 'x'
				}
			}
			for i := range x {
				x[i] = 'A'
			}
		}
	}
}
