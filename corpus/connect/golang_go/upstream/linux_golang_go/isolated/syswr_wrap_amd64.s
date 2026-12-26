//go:build amd64

// Isolated wrapper (amd64): rebind the package-qualified TEXT symbols
// to the current package so the corpus slice links standalone.
// No instruction is added or removed.
#define runtime·connect syswr·connect
#include "../connect_amd64.s"
