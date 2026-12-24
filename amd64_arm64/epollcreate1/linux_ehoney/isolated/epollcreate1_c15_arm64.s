//go:build arm64

// Isolated wrapper: the corpus TEXT symbol lives in the real-runtime
// namespace and cannot match the extracted package declaration. Rebind
// it to a plain local symbol, then include the original file verbatim.
// The declaration in interface.go uses //go:linkname to reference it.
#define runtime·epollcreate1 ·epollcreate1
#include "../epollcreate1_arm64.s"
