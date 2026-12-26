//go:build linux && (amd64 || arm64)

// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime

func pipe2(flags int32) (r, w int32, errno int32)
