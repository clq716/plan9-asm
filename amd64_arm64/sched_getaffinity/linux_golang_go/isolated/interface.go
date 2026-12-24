// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime

//go:noescape
func sched_getaffinity(pid, len uintptr, buf *byte) int32
