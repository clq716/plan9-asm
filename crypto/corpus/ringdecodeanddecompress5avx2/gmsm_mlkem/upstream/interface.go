// Copyright 2026 Sun Yimin. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

//go:build amd64 && !purego

package mlkem

//go:noescape
func ringDecodeAndDecompress5AVX2(b *[encodingSize5]byte, f *ringElement)
