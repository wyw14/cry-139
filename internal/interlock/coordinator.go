package interlock

type Coordinator struct {
	permits map[string]Permit
}

func NewCoordinator() *Coordinator {
	return &Coordinator{permits: make(map[string]Permit)}
}

func (c *Coordinator) Set(name string, permit Permit) {
	c.permits[name] = permit
}

func (c Coordinator) Get(name string) Permit {
	return c.permits[name]
}

func (c Coordinator) AllSafe() bool {
	if len(c.permits) == 0 {
		return false
	}
	for _, permit := range c.permits {
		if !permit.Safe() {
			return false
		}
	}
	return true
}

func (c Coordinator) Names() []string {
	names := make([]string, 0, len(c.permits))
	for name := range c.permits {
		names = append(names, name)
	}
	return names
}
