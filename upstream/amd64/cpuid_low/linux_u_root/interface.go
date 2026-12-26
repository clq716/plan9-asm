// Copyright 2015 Intel Corporation.
// Copyright 2025 the u-root Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build amd64 && !tinygo

package cpuid

func cpuid_low(arg1, arg2 uint32) (eax, ebx, ecx, edx uint32)
