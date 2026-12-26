// Copyright 2016 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !appengine && gc && !noasm

package vector

//go:noescape
func fixedAccumulateOpOverSIMD(dst []uint8, src []uint32)
