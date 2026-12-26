// Copyright 2015 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build (amd64 || arm64) && !purego

package gcm

//go:noescape
func gcmAesData(productTable *[256]byte, data []byte, T *[16]byte)
