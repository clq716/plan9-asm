// Origin: emmansun/gmsm, internal/sm3/sm3block_arm64.go (MIT).

// Package upstream holds the arm64 code of github.com/emmansun/gmsm for comparison.
package upstream

//go:noescape
func blockSM3NI(h []uint32, p []byte, t *uint32)

func BlockSM3NI(h []uint32, p []byte, t *uint32) { blockSM3NI(h, p, t) }
