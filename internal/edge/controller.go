package edge

import "sync"

type CapacityLease struct {
	mu     sync.Mutex
	owner  string
	active bool
}

func NewCapacityLease() *CapacityLease {
	return &CapacityLease{}
}

func (l *CapacityLease) Reserve(owner string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.active || owner == "" {
		return false
	}
	l.owner = owner
	l.active = true
	return true
}

func (l *CapacityLease) Release(owner string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.active || l.owner != owner {
		return false
	}
	l.owner = ""
	l.active = false
	return true
}

func (l *CapacityLease) Owner() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.owner
}
