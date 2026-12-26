// Copyright 2020 The gVisor Authors.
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

//go:build linux && amd64

package ring0

import (
	"testing"
)

func TestStmxcsr(t *testing.T) {

	x := ^uint32(0)
	stmxcsr(&x)
	if x>>16 != 0 {
		t.Fatalf("unexpected MXCSR: %#x", x)
	}
}

func BenchmarkStmxcsr(b *testing.B) {
	var x uint32
	b.ReportAllocs()
	b.ResetTimer()
	for k := 0; k < b.N; k++ {
		stmxcsr(&x)
	}
}
