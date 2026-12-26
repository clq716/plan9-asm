// Copyright 2010 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build linux && (amd64 || arm64)

package runtime

import (
	"bytes"
	"testing"
	"unsafe"
)

func TestMemclrNoHeapPointers(t *testing.T) {

	for _, n := range []int{0, 1, 2, 3, 4, 7, 8, 15, 16, 17, 31, 32, 63, 64, 127, 128, 255, 256, 511, 1024, 4096} {
		for _, off := range []int{1, 8, 15, 16} {
			data := bytes.Repeat([]byte{0x5a}, off+n+16)
			want := bytes.Clone(data)
			clear(want[off : off+n])
			memclrNoHeapPointers(unsafe.Pointer(&data[off]), uintptr(n))
			if !bytes.Equal(data, want) {
				t.Fatalf("incorrect result at offset %d, length %d", off, n)
			}
		}
	}
}

func BenchmarkMemclrNoHeapPointers(b *testing.B) {
	data := make([]byte, 4096)
	b.SetBytes(int64(len(data)))
	b.ReportAllocs()
	b.ResetTimer()
	for k := 0; k < b.N; k++ {
		memclrNoHeapPointers(unsafe.Pointer(&data[0]), uintptr(len(data)))
	}
}
