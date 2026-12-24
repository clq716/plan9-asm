// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime

//go:noescape
func timer_create(clockid int32, sevp *sigevent, timerid *int32) int32

// sigevent mirrors the size of struct sigevent; the asm only forwards the
// pointer to the kernel.
type sigevent struct{ _ [64]byte }
