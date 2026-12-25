package atomic

func CompareAndSwapUint32(addr *uint32, old, new uint32) (swapped bool)
