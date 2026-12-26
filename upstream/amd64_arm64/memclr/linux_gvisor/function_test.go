// Copyright 2018 The gVisor Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

//go:build linux && (amd64 || arm64)

package safecopy

import (
	"bytes"
	"runtime"
	"testing"
	"unsafe"
)

func TestMemclr(t *testing.T) {

	for _, n := range []int{0, 1, 2, 3, 4, 7, 8, 15, 16, 17, 31, 32, 63, 64, 127, 128, 255, 256, 511, 1024, 4096} {
		for _, off := range []int{1, 8, 15, 16} {
			data := bytes.Repeat([]byte{0x5a}, off+n+16)
			want := bytes.Clone(data)
			clear(want[off : off+n])
			_, sig := memclr(uintptr(unsafe.Pointer(&data[off])), uintptr(n), false)
			runtime.KeepAlive(data)
			if sig != 0 {
				t.Fatalf("unexpected signal %d", sig)
			}
			if !bytes.Equal(data, want) {
				t.Fatalf("incorrect result at offset %d, length %d", off, n)
			}
		}
	}
}

func BenchmarkMemclr(b *testing.B) {
	data := make([]byte, 4096)
	b.SetBytes(int64(len(data)))
	b.ReportAllocs()
	b.ResetTimer()
	for k := 0; k < b.N; k++ {
		memclr(uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)), false)
		runtime.KeepAlive(data)
	}
}
