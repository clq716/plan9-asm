//go:build arm64

// Isolated wrapper (arm64): rebind the package-qualified TEXT symbol
// runtime·closefd to the current package so the corpus slice links
// standalone. No instruction is added or removed.
#define runtime·closefd sysclose·closefd
#include "../closefd_arm64.s"
