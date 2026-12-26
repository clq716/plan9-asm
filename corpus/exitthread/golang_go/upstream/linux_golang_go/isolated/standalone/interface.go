// Copyright 2014 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package exitthread

// exitThread terminates the current thread and writes 0 to *wait.
// ABI-equivalent declaration for runtime.exitThread(wait *atomic.Uint32)
// without the runtime/internal/runtime/atomic import.
//
//go:noescape
func exitThread(wait *uint32)
