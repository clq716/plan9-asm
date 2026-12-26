//go:build arm64

// Isolated wrapper (arm64): rebind package-qualified TEXT symbols
// to the current package so the corpus slice links standalone.
// No instruction is added or removed.
#define runtime·setitimer setittimer·setitimer
#include "../setitimer_arm64.s"
