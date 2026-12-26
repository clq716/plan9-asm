package lscq

// Exported for the comparison with the replacement.
var (
	OfficialCompareAndSwapUint128 = compareAndSwapUint128
)

// SetLSE selects the LSE path, as the package does on CPUs that have these instructions.
func SetLSE(on bool) { arm64HasAtomics = on }
