package amd64

import (
	"encoding/binary"

	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "arm64", Fn: entrypoint},
}

// portStub returns machine code that stores the registers of the contract at rec,
// in the order of portArgs, then the stack pointer, and returns.
func portStub(rec uint64) (code []byte) {
	for _, w := range []uint32{
		0x58000109, // ldr x9, rec
		0xa9000138, // stp x24, x0, [x9]
		0xa9014d21, // stp x1, x19, [x9, #16]
		0xf900113a, // str x26, [x9, #32]
		0x910003ea, // mov x10, sp
		0xf900152a, // str x10, [x9, #40]
		0xd65f03c0, // ret
		0xd503201f, // nop
	} {
		code = binary.LittleEndian.AppendUint32(code, w)
	}
	return binary.LittleEndian.AppendUint64(code, rec)
}

// portReturn is machine code that returns at once.
var portReturn = []byte{0xc0, 0x03, 0x5f, 0xd6}
