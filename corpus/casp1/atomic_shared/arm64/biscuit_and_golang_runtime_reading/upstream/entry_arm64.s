//go:build arm64

// Rebind the runtime-qualified TEXT and its tail-jump target to this package
// so they can be linked and called from a test. No instruction is changed.
#define runtime∕internal∕atomic·Casp1 ·Casp1
#define runtime∕internal∕atomic·Cas64 ·Cas64
// Copyright 2015 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "textflag.h"

// bool Casp1(void **val, void *old, void *new)
// Atomically:
//	if(*val == old){
//		*val = new;
//		return 1;
//	} else
//		return 0;
TEXT runtime∕internal∕atomic·Casp1(SB), NOSPLIT, $0-25
	B runtime∕internal∕atomic·Cas64(SB)
