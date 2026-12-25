package atomic

func CompareAndSwapUint64(addr *uint64, old, new uint64) (swapped bool)
