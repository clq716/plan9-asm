//go:build amd64

// Isolated wrapper: the corpus TEXT symbol lives in the real-runtime
// namespace (runtime·closeonexec) and cannot match the extracted package
// declaration. Rebind it to a plain local symbol, then include the
// original file verbatim. The declaration in interface.go uses
// //go:linkname to reference the renamed symbol.
#define runtime·closeonexec ·closeonexec
#include "../closeonexec_amd64.s"
