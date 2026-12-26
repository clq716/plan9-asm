//go:build plan9_record

package amd64

import (
	"encoding/binary"

	"plan9asm/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: entrypoint},
}

// portStub returns machine code that stores the registers of the contract at rec,
// in the order of portArgs, then the stack pointer, and returns.
func portStub(rec uint64) []byte {
	return append(binary.LittleEndian.AppendUint64([]byte{0x49, 0xba}, rec), // mov r10, rec
		0x4d, 0x89, 0x32, // mov [r10], r14
		0x49, 0x89, 0x42, 0x08, // mov [r10+8], rax
		0x49, 0x89, 0x5a, 0x10, // mov [r10+16], rbx
		0x4d, 0x89, 0x62, 0x18, // mov [r10+24], r12
		0x4d, 0x89, 0x6a, 0x20, // mov [r10+32], r13
		0x49, 0x89, 0x62, 0x28, // mov [r10+40], rsp
		0xc3) // ret
}

// portReturn is machine code that returns at once.
var portReturn = []byte{0xc3}
