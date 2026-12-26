// Copyright 2024 Sun Yimin. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

//go:build (amd64 || arm64 || s390x || ppc64 || ppc64le || loong64) && !purego

package sm3

//go:noescape
func copyResultsBy4(dig *uint32, p *byte)
