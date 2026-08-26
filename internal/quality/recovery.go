package quality

type Recovery struct {
	Revision     int
	TracePresent bool
}

func LoadRecovery(revision int, tracePresent bool) Recovery {
	return Recovery{Revision: revision, TracePresent: tracePresent}
}

func (r Recovery) CanRelease() bool {
	return r.TracePresent && r.Revision > 0
}

func (r *Recovery) MarkTrace() {
	r.TracePresent = true
}

func (r Recovery) Summary() string {
	if r.CanRelease() {
		return "durable"
	}
	return "pending"
}
