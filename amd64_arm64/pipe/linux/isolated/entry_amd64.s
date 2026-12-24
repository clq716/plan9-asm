//go:build linux && amd64

// Bind the original TEXT to this package, never to the host Go runtime.
#define runtime·pipe ·pipe
#include "../pipe_amd64.s"
