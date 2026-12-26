package highwayhash

// initialize sets the HighwayHash state v0, v1, mul0, mul1 (four words each)
// from a key of exactly 32 bytes. The length is not checked: a shorter key would
// be over-read, as in the amd64 originals.
//
//go:noescape
func initialize(state *[16]uint64, key []byte)
