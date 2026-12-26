//go:build amd64 && !purego

// Isolated entry for mulA24Amd64 (x448). Same pattern as the x25519 isolated
// directory: the original body slice is included verbatim; headers are copied
// byte-identical into ./include/; fp448.Elt is mirrored as local Elt [56]byte;
// the dispatch flag hasBmi2Adx is defined in the test file.
#include "../body/mulA24Amd64_amd64.s"
