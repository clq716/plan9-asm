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
	lengths := []int{0, 1, 2, 3, 4, 5, 7, 8, 9, 15, 16, 17, 31, 32, 33, 63, 64, 65, 127, 128, 129, 255, 256, 257, 511, 512, 513, 1024, 4096}
	for _, n := range lengths {
		for off := 16; off < 32; off++ {
			data := bytes.Repeat([]byte{0x5a}, off+n+16)
			want := bytes.Clone(data)
			clear(want[off : off+n])
			_, sig := memclr(uintptr(unsafe.Pointer(&data[off])), uintptr(n))
			runtime.KeepAlive(data)
			if sig != 0 || !bytes.Equal(data, want) {
				t.Fatalf("memclr offset %d length %d: signal %d, output or guard check failed", off, n, sig)
			}
		}
	}
}

func BenchmarkMemclr(b *testing.B) {
	data := make([]byte, 4096)
	b.SetBytes(int64(len(data)))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		memclr(uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)))
	}
	runtime.KeepAlive(data)
}
