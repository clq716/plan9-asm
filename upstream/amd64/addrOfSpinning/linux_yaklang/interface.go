// Copyright 2020 The gVisor Authors.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build amd64

package sync

// addrOfSpinning returns the address of runtime.sched.nmspinning.
func addrOfSpinning() *int32
