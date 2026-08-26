package edge

func Acquire(lease *CapacityLease, owner string) bool {
	return lease.Reserve(owner)
}

func Release(lease *CapacityLease, owner string) bool {
	return lease.Release(owner)
}

func WidthProofFor(generation int, width float64, stable bool) WidthProof {
	return WidthProof{Generation: generation, Width: width, Valid: stable}
}

func ResultForJam(side string) Result {
	return Result{Status: "failed", Error: side + " edge roll jam"}
}

func ResultForStable() Result {
	return Result{Status: "stable"}
}
