// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

//go:build arm64 || amd64 || loong64 || riscv64

package reg

// defined in reg_*.s to avoid register read
func Write64(addr uint64, val uint64)
