package crc64nvme

import (
	"plan9asm/internal/golden"
	"plan9asm/corpus/updateasm512/psiphon_tunnel_core_crc64nvme/arm64/upstream"
)

var impls = []golden.Impl[portFn]{
	{Name: "pmull", Need: "pmull", Fn: updateAsm512},
}

func init() {
	if golden.Has("pmull sha3") {
		portOther["asm:other"] = upstream.Update
	}
}
