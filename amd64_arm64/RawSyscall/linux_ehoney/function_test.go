// Copyright 2015 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build linux && (amd64 || arm64)

package syscall

import (
	"os"
	"syscall"
	"testing"
)

func TestRawSyscall(t *testing.T) {

	id, _, err := RawSyscall(syscall.SYS_GETEUID, 0, 0, 0)
	if err != 0 || id != uintptr(os.Geteuid()) {
		t.Fatalf("geteuid: got %d, errno %d", id, err)
	}
}

func BenchmarkRawSyscall(b *testing.B) {

	b.ReportAllocs()
	b.ResetTimer()
	for k := 0; k < b.N; k++ {
		RawSyscall(syscall.SYS_GETEUID, 0, 0, 0)
	}
}
