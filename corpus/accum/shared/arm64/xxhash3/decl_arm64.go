package xxhash3

import "unsafe"

// accumNEON is the long-input loop of XXH3. It updates acc in place with the
// length bytes at xinput (data) under the 192-byte key at xsecret (key):
//
//   - every 64-byte stripe n of a 1024-byte block is added with key[8n:8n+64];
//   - a block that is followed by more data ends with a scramble under
//     key[128:192], so exactly 1024 bytes are not scrambled;
//   - the last stripe is always data[len-64:len] under key[121:185].
//
// len is 0, which leaves acc unchanged, or at least 64: a shorter length would
// read before data, as the original does. No alignment is required. acc must
// not overlap data or key.
//
//go:noescape
func accumNEON(acc *[8]uint64, xinput, xsecret unsafe.Pointer, len uintptr)
