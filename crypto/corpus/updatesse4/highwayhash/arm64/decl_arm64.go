package highwayhash

// updateNEON absorbs the complete 32-byte blocks of msg into the HighwayHash
// state (v0, v1, mul0, mul1, four words each). A message shorter than 32 bytes
// changes nothing, and bytes after the last complete block are ignored, as in
// the Go version; the amd64 original requires a multiple of 32 bytes above 32.
// msg must not overlap state.
//
//go:noescape
func updateNEON(state *[16]uint64, msg []byte)
