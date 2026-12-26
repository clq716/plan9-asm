//go:build arm64

// Isolated wrapper: see the amd64 variant for the rationale.
#define runtime·closeonexec ·closeonexec
#include "../closeonexec_arm64.s"
