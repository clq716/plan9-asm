package safecopy

// Interval boundary symbols referenced by signalHandler_{amd64,arm64}.s,
// matching upstream gvisor/pkg/safecopy. Values are installed by the test.
var (
	memcpyBegin, memcpyEnd                             uintptr
	memclrBegin, memclrEnd                             uintptr
	swapUint32Begin, swapUint32End                     uintptr
	swapUint64Begin, swapUint64End                     uintptr
	compareAndSwapUint32Begin, compareAndSwapUint32End uintptr
	loadUint32Begin, loadUint32End                     uintptr
	checkXstateBegin, checkXstateEnd                   uintptr
)

// Saved handlers used by the original_handler branch.
var (
	savedSigSegVHandler uintptr
	savedSigBusHandler  uintptr
)

// dispatchResult is set by the saved-handler stubs: 1 for SIGSEGV, 2 for SIGBUS.
var dispatchResult uint64

// Fault-handler addresses used by handle_fault, populated by initSupport.
var (
	faultMemcpy      uintptr
	faultMemclr      uintptr
	faultSwapUint32  uintptr
	faultSwapUint64  uintptr
	faultCASUint32   uintptr
	faultLoadUint32  uintptr
	faultCheckXstate uintptr
)

// callSignalHandler loads the signal-handler register arguments
// (DI/SI/DX on amd64, R0/R1/R2 on arm64) and calls ·signalHandler.
func callSignalHandler(sig int32, info *byte, uctx *byte) int

// initSupport installs the test saved handlers and records fault stub addresses.
func initSupport()
