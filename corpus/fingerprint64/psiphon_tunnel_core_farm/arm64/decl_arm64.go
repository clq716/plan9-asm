package farm

// Fingerprint64 returns the 64-bit FarmHash fingerprint (farmhashna::Hash64) of
// s. Every length is valid; nothing outside s is read.
//
//go:noescape
func Fingerprint64(s []byte) uint64
