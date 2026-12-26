package runtime

// Mfence is a full memory barrier: all loads and stores of normal memory before
// the call are observed by the other CPUs before all loads and stores after it,
// including the store-load order that release and acquire do not give. It is not
// a completion barrier for device memory or cache maintenance.
func Mfence()
