// Origin: cespare/xxhash, xxhash_asm.go (MIT).

// Package upstream holds the arm64 kernel of github.com/cespare/xxhash/v2 as the
// baseline for the benchmark of the port in the parent directory.
package upstream

var primes = [5]uint64{
	11400714785074694791,
	14029467366897019727,
	1609587929392839161,
	9650029242287828579,
	2870177450012600261,
}

//go:noescape
func Sum64(b []byte) uint64
