//go:build arm64

// Isolated wrapper (arm64): rebind the package-qualified TEXT symbols
// to the current package so the corpus slice links standalone.
// No instruction is added or removed.
#define runtime·mincore syswr·mincore
#include "../mincore_arm64.s"
