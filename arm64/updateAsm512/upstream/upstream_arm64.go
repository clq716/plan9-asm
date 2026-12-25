// Origin: minio/crc64nvme, crc64_arm64.go (Apache-2.0).

// Package upstream holds the arm64 kernel of github.com/minio/crc64nvme
// (Apache-2.0) for benchmark comparisons.
package upstream

//go:noescape
func updateAsm(crc uint64, p []byte) (checksum uint64)

func Update(crc uint64, p []byte) uint64 { return updateAsm(crc, p) }
