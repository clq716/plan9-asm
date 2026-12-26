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
#define TWIDDLE_REGS() \
	NOTQ R15; \
	NOTQ R14; \
	NOTQ R13; \
	NOTQ R12; \
	NOTQ BP; \
	NOTQ BX; \
	NOTQ R11; \
	NOTQ R10; \
	NOTQ R9; \
	NOTQ R8; \
	NOTQ AX; \
	NOTQ CX; \
	NOTQ DX; \
	NOTQ SI; \
	NOTQ DI; \
	NOTQ SP;

// Address reference only. Never invoked by this harness.
TEXT ·twiddleRegsFault(SB),NOSPLIT|NOFRAME,$0
	TWIDDLE_REGS()
	JMP AX // must fault
	RET // never reached
