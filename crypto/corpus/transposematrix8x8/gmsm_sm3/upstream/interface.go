// Copyright 2024 Sun Yimin. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

//go:build (amd64 || loong64) && !purego

package sm3

//go:noescape
func transposeMatrix8x8(dig **[8]uint32)
