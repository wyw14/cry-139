package ribbon

type Recovery struct {
	Generation int
	Width      float64
	Loaded     bool
}

func LoadRecovery(generation int, width float64) Recovery {
	return Recovery{Generation: generation, Width: width, Loaded: generation > 0 && width > 0}
}

func (r Recovery) Proof() WidthProof {
	return WidthProof{Generation: r.Generation, Width: r.Width, Valid: r.Loaded}
}

func (r *Recovery) MarkLoaded(generation int, width float64) {
	r.Generation = generation
	r.Width = width
	r.Loaded = generation > 0 && width > 0
}

func (r Recovery) Ready() bool {
	return r.Loaded && r.Generation > 0
}
