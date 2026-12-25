package atomicbitops

// Exported for the comparison with the replacement.
var (
	OfficialCompareAndSwapUint32 = compareAndSwapUint32
)

// SetLSE selects the LSE path, as gVisor does on CPUs that have these instructions.
func SetLSE(on bool) { arm64HasATOMICS = on }
