//go:build linux && (amd64 || arm64)

// Copyright 2013 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime

//go:noescape
func epollctl(epfd, op, fd int32, ev *epollevent) int32
