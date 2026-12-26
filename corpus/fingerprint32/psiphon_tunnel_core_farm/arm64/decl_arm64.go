package farm

// Fingerprint32 returns the 32-bit FarmHash fingerprint (farmhashmk::Hash32) of
// s. Every length is valid; nothing outside s is read.
//
//go:noescape
func Fingerprint32(s []byte) uint32
