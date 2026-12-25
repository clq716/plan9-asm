package crc64nvme

import (
	"plan9asm/arm64/internal/golden"
	"plan9asm/arm64/updateAsm512/upstream"
)

var impls = []golden.Impl[portFn]{
	{Name: "pmull", Need: "pmull", Fn: updateAsm512},
}

func init() {
	if golden.Has("pmull sha3") {
		portOther["asm:other"] = upstream.Update
	}
}
