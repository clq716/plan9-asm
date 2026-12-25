package bytealg

// broadcastSVE sets every byte of dst to src. Any length (0 included) and any
// alignment are valid. It needs a CPU with SVE.
//
//go:noescape
func broadcastSVE(dst []byte, src byte)
