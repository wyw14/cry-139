package quality

type State struct {
	Revision int
	Status   string
	Error    string
}

func Ready(revision int) State {
	return State{Revision: revision, Status: "ready"}
}

func Failed(revision int, message string) State {
	return State{Revision: revision, Status: "failed", Error: message}
}

func (s State) IsReady() bool {
	return s.Status == "ready" && s.Error == ""
}

func (s State) SameRevision(revision int) bool {
	return s.Revision == revision
}

func (s *State) Reset(revision int) {
	s.Revision = revision
	s.Status = "pending"
	s.Error = ""
}
