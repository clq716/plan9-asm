package tscinfo

// GetTSCStart waits until the instructions before the call have finished and
// returns the virtual counter CNTVCT_EL0. It counts at the constant rate given by
// CNTFRQ_EL0 (100 MHz on the Kunpeng 920B), not at the CPU clock like the TSC, so
// two calls in a row may return the same value.
func GetTSCStart() uint64
