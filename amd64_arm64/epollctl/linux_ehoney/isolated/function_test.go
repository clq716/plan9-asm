// Copyright 2012 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build linux && (amd64 || arm64)

package runtime

import (
	"syscall"
	"testing"
)

func TestEpollctl(t *testing.T) {

	if got := epollctl(-1, 1, -1, &epollevent{}); got != -int32(syscall.EBADF) {
		t.Fatalf("got %d, want -EBADF", got)
	}
}

func BenchmarkEpollctl(b *testing.B) {
	var ev epollevent
	b.ReportAllocs()
	b.ResetTimer()
	for k := 0; k < b.N; k++ {
		epollctl(-1, 1, -1, &ev)
	}
}
