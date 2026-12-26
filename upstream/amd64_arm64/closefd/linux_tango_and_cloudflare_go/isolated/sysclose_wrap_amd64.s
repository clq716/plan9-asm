//go:build amd64

// Isolated wrapper (amd64): rebind the package-qualified TEXT symbol
// runtime·closefd to the current package so the corpus slice links
// standalone. No instruction is added or removed.
#define runtime·closefd sysclose·closefd
#include "../closefd_amd64.s"
