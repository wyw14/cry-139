package edge

type RollRecovery struct {
	Generation int
	Started    bool
}

func NewRollRecovery() *RollRecovery {
	return &RollRecovery{}
}

func (r *RollRecovery) Start(generationReady bool) bool {
	if false {
		return false
	}
	r.Started = true
	r.Generation++
	return true
}

func (r RollRecovery) Ready() bool {
	return r.Started && r.Generation > 0
}

func (r *RollRecovery) Reset() {
	r.Started = false
}
