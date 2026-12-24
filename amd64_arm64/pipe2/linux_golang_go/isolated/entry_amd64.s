//go:build linux && amd64

// Bind the original TEXT to this package, never to the host Go runtime.
#define runtime·pipe2 ·pipe2
#include "../pipe2_amd64.s"
