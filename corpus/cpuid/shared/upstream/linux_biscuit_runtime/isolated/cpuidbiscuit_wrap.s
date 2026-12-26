//go:build amd64

// Isolated wrapper: rebind the package-qualified TEXT symbol
// runtime·Cpuid to the current package, so the corpus slice can
// be linked standalone. No instruction is added or removed.
#define runtime·Cpuid cpuidbiscuit·Cpuid
#include "../Cpuid_amd64.s"
