//go:build linux && amd64

// Bind the original TEXT to this package, never to the host Go runtime.
#define runtime·memclrNoHeapPointers ·memclrNoHeapPointers
#define runtime·support_avx2 ·support_avx2
#include "original/memclrNoHeapPointers_amd64.s"
