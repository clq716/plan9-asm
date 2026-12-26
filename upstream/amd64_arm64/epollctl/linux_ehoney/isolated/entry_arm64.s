//go:build linux && arm64

// Bind the original TEXT to this package, never to the host Go runtime.
#define runtime·epollctl ·epollctl
#include "../epollctl_arm64.s"
