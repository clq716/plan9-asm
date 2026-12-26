//go:build amd64

// Rebind the runtime-qualified TEXT to this package so it can be linked and
// called from a test. No instruction is changed.
#define runtime∕internal∕atomic·Casp1 ·Casp1
#include "../Casp1_amd64.s"
