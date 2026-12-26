//go:build amd64

// Isolated wrapper: the corpus TEXT symbol lives in the real-runtime
// namespace and cannot match the extracted package declaration. Rebind
// it with the relative middle-dot form, then include the original file
// verbatim.
#define runtime·getrlimit ·getrlimit
#include "../getrlimit_amd64.s"
