// Origin: minio/highwayhash, highwayhash_arm64.go (Apache-2.0).

// Package upstream holds the arm64 kernels of github.com/minio/highwayhash
// (Apache-2.0) for benchmark comparisons.
package upstream

//go:noescape
func updateArm64(state *[16]uint64, msg []byte)

//go:noescape
func initializeArm64(state *[16]uint64, key []byte)

//go:noescape
func finalizeArm64(out []byte, state *[16]uint64)

func InitializeNEON(state *[16]uint64, key []byte) { initializeArm64(state, key) }
