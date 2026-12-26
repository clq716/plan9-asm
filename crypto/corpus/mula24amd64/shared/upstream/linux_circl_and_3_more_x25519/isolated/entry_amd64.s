//go:build amd64 && !purego

// Isolated entry for mulA24Amd64 (x25519).
//
// The corpus version entry mulA24Amd64_amd64.s includes body/mulA24Amd64_amd64.s
// and its interface declares package x25519 importing fp25519 from the circl
// module, which is unavailable offline. This wrapper includes the original body
// slice verbatim (no instruction added, removed or rewritten); the body resolves
// its #include "include/..." headers against the assembling directory, so
// byte-identical header copies live in ./include/. fp25519.Elt is mirrored in
// the test as local type Elt [32]byte (same memory layout). The dispatch flag
// ·hasBmi2Adx referenced by the header is defined in the test file.
#include "../body/mulA24Amd64_amd64.s"
