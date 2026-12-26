// Origin: slackhq/nebula, overlay/checksum/checksum_arm64.go (MIT).

// Package upstream holds the arm64 kernel of github.com/slackhq/nebula (MIT)
// for benchmark comparisons.
package upstream

//go:noescape
func checksumNEON(buf []byte, initial uint16) uint16

func Checksum(buf []byte, initial uint16) uint16 { return checksumNEON(buf, initial) }
