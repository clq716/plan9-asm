//go:build amd64

// Isolated wrapper (amd64): rebind package-qualified TEXT symbols
// to the current package so the corpus slice links standalone.
// No instruction is added or removed.
#define runtime·write rtwrite·write
#include "../write_amd64.s"
