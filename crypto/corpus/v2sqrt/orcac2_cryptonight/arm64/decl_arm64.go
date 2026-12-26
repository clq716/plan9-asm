package cryptonight

// v2Sqrt returns floor(2*(sqrt(2^64+in) - 2^32)), the integer square root of
// variant 2 of CryptoNight. All inputs are valid; the result is below 2^32.
//
//go:noescape
func v2Sqrt(in uint64) (out uint64)
