//go:build linux && arm64

// Bind the original TEXT to this package, never to the host Go runtime.
#define runtime·memclrNoHeapPointers ·memclrNoHeapPointers
#include "original/memclrNoHeapPointers_arm64.s"
