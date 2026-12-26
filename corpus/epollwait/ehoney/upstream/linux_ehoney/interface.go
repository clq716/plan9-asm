// Copyright 2013 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build linux

package runtime

//go:noescape
func epollwait(epfd int32, ev *epollevent, nev, timeout int32) int32
