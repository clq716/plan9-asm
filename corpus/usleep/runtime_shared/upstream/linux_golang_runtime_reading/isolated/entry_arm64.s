//go:build linux && arm64

// Bind the original TEXT to this package, never to the host Go runtime.
#define runtime·usleep ·usleep
#include "../usleep_arm64.s"
