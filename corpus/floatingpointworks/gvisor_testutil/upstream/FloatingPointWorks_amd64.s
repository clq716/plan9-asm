// Copyright 2018 The gVisor Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// +build amd64

// test_util_amd64.s provides AMD64 test functions.

#include "funcdata.h"
#include "textflag.h"

TEXT ·FloatingPointWorks(SB),NOSPLIT|NOFRAME,$0
	NO_LOCAL_POINTERS
	MOVQ $1, AX
	MOVQ AX, X0
	MOVQ $39, AX // getpid
	SYSCALL
	MOVQ X0, AX
	CMPQ AX, $1
	SETEQ ret+0(FP)
	RET
