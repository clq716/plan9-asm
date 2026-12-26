package runtime

// Store64 stores v in *ptr with a single 64-bit release store: whoever loads v
// with an acquire load also sees every load and store made before the call. It is
// not a full fence; later accesses may become visible before it. ptr must be
// 8-byte aligned.
//
//go:noescape
func Store64(ptr *uint64, v uint64)
