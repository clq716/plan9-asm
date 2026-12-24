// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package setittimer

//go:noescape
func setitimer(mode int32, new, old *itimerval)
