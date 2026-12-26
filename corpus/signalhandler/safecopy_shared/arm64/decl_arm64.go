package safecopy

var (
	memcpyBegin, memcpyEnd                             uintptr
	memclrBegin, memclrEnd                             uintptr
	swapUint32Begin, swapUint32End                     uintptr
	swapUint64Begin, swapUint64End                     uintptr
	compareAndSwapUint32Begin, compareAndSwapUint32End uintptr
	loadUint32Begin, loadUint32End                     uintptr
	checkXstateBegin, checkXstateEnd                   uintptr
)

var (
	savedSigSegVHandler uintptr
	savedSigBusHandler  uintptr
)

var dispatchResult uint64

var (
	faultMemcpy      uintptr
	faultMemclr      uintptr
	faultSwapUint32  uintptr
	faultSwapUint64  uintptr
	faultCASUint32   uintptr
	faultLoadUint32  uintptr
	faultCheckXstate uintptr
)

func signalHandler()

func callSignalHandler(sig int32, info *byte, uctx *byte) int

func initSupport()
