//go:build linux

package cpu

// cpuArchLevel returns what the CPU can do: 0 without NEON, 1 with NEON, 2 with
// SVE, 3 with SVE2 or later. The numbers cannot be compared with those of the
// amd64 version. It needs a Linux kernel that lets programs read the ID registers
// (HWCAP_CPUID, since 4.11), and shows only what this kernel supports. The kernel
// emulates each read, so call it once and keep the result.
func cpuArchLevel() int

// levelOf is cpuArchLevel for given values of ID_AA64PFR0_EL1 and ID_AA64ZFR0_EL1.
func levelOf(pfr0, zfr0 uint64) int
