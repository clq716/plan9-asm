//go:build arm64

// Isolated wrapper: the corpus TEXT symbol lives in the real-runtime
// namespace (runtime.memmove) and cannot match the extracted package
// declaration. Rebind it into the isolated package namespace, then
// include the original file verbatim.
#define runtime·memmove ·memmove
#include "../memmove_arm64.s"
