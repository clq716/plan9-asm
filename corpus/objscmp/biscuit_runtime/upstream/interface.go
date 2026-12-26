// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime

// returns a bit mask which is set when the corresponding element of a is
// larger than b.
func Objscmp(a *Resobjs_t, b *Resobjs_t) uint
