package journal

type State struct {
	FurnaceLoaded          bool
	TinBathLoaded          bool
	CampaignLoaded         bool
	RibbonGenerationLoaded bool
	EdgeRollsStarted       bool
}

func (s State) ProcessReady() bool {
	return s.FurnaceLoaded && s.TinBathLoaded && s.CampaignLoaded
}

func (s State) RibbonReady() bool {
	return s.RibbonGenerationLoaded && s.ProcessReady()
}

func (s *State) Mark(step string) {
	switch step {
	case "furnace":
		s.FurnaceLoaded = true
	case "tinbath":
		s.TinBathLoaded = true
	case "campaign":
		s.CampaignLoaded = true
	case "ribbon_generation":
		s.RibbonGenerationLoaded = true
	case "edge_rolls":
		s.EdgeRollsStarted = true
	}
}

func (s State) Complete() bool {
	return s.RibbonReady() && s.EdgeRollsStarted
}
