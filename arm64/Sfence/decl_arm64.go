package runtime

// Sfence is a store barrier: all stores to normal memory made before the call are
// observed by the other CPUs before all stores made after it. Loads are not
// ordered. It is not a completion barrier for device memory.
func Sfence()
