//go:build arm64

// Isolated wrapper (arm64): rebind package-qualified TEXT symbols
// to the current package so the corpus slice links standalone.
// No instruction is added or removed.
#define runtime·sigaltstack bisa·sigaltstack
#define runtime·hack_sigaltstack bisa·hack_sigaltstack
#define runtime·hackmode bisa·hackmode
#include "../sigaltstack_arm64.s"
