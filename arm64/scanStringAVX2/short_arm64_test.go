package jsonstring

import (
	"testing"
	"unsafe"

	"plan9asm/arm64/internal/golden"
)

// TestPortShort covers n < 32, for which the amd64 original reads before p.
func TestPortShort(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		tab := portTables(0, nil)
		for n := 0; n < 32; n++ {
			x := golden.Place[byte](n/2, n)
			for i := range x {
				x[i] = 'x'
			}
			for pos := -1; pos < n; pos++ {
				if pos >= 0 {
					x[pos] = '"'
				}
				if got, want := im.Fn(unsafe.Pointer(unsafe.SliceData(x)), n, &tab), refScanString(x, &tab); got != want {
					t.Fatalf("%s n=%d pos=%d: got %d want %d", im.Name, n, pos, got, want)
				}
				if pos >= 0 {
					x[pos] = 'x'
				}
			}
		}
	})
}
