package vm

// jumpdestBitmapNEON sets one bit for every JUMPDEST (0x5b) in steps*32 bytes of EVM code
// that is not data of a PUSH1..PUSH32 (0x60..0x7f). It writes 4 bytes to out per step and
// returns the offset (0..32) behind the last step at which the next instruction starts.
// steps must be at least 1. tab is the scratch table of the amd64 version; it is not used
// and may be nil. The time does not depend on the code.
//
//go:noescape
func jumpdestBitmapNEON(code *byte, steps int, tab *byte, out *uint64) (entry int)
