//go:build arm64

// Rebind the runtime-qualified TEXT and its tail-jump target to this package
// so they can be linked and called from a test. No instruction is changed.
#define runtime∕internal∕atomic·Casp1 ·Casp1
#define runtime∕internal∕atomic·Cas64 ·Cas64
#include "../Casp1_arm64.s"
