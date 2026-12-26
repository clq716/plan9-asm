package compress

// State houses the current chain value and salt used during block compression.
type State struct {
	CV [8]uint32 // the current chain value
	S  [4]uint32 // salt (zero by default)
}

// blocks performs BLAKE-224 and BLAKE-256 block compression (the SHA-3
// finalist, 14 rounds) over the whole 64-byte blocks of msg and updates the
// chain value in state. The salt is only read. counter is the number of message
// bits hashed so far including the first block; it grows by 512 per block.
//
// A partial block at the end of msg is ignored, and without a whole block
// nothing is written. state and msg must not overlap and need no particular
// alignment beyond that of their types.
//
//go:noescape
func blocks(state *State, msg []byte, counter uint64)
