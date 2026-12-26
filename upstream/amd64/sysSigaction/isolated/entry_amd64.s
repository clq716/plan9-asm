//go:build linux && amd64

// Isolated entry for sysSigaction.
//
// The corpus sysSigaction_amd64.s defines the TEXT symbol with the absolute
// prefix runtime·sysSigaction which duplicates a same-named symbol inside
// the real Go runtime when the test binary links. This wrapper rebinds it to
// a package-relative symbol via #define (no instruction change) and includes
// the original file verbatim; its #include "include/..." headers resolve
// against this directory via byte-identical copies in ./include/.
#define runtime·sysSigaction ·sysSigaction
#include "../sysSigaction_amd64.s"
