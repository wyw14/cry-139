package quality

type Coordinator struct {
	window   Window
	released bool
}

func NewCoordinator(window Window) *Coordinator {
	return &Coordinator{window: window}
}

func (c *Coordinator) Commit(state string) bool {
	if !c.window.ReleaseReady(state) {
		return false
	}
	c.released = true
	return true
}

func (c Coordinator) Released() bool {
	return c.released
}

func (c *Coordinator) Window() Window {
	return c.window
}

func (c *Coordinator) Replace(window Window) {
	c.window = window
	c.released = false
}
