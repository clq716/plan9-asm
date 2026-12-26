// Copyright ©2016 The Gonum Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !noasm && !gccgo && !safe
// +build !noasm,!gccgo,!safe

package f32

// Sum is
//
//	 var sum float32
//	 for _, v := range x {
//			sum += v
//	 }
//	 return sum
func Sum(x []float32) float32
