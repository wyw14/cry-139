package edge

import (
	"fmt"
	"sort"
	"sync"
	"time"
)

type Allocation struct {
	OperationID string
	Generation  int
	Units       int
	ReservedAt  time.Time
	CommittedAt time.Time
	State       string
}

type AllocationBook struct {
	mu          sync.Mutex
	capacity    int
	allocations map[string]Allocation
}

func NewAllocationBook(capacity int) (*AllocationBook, error) {
	if capacity < 1 {
		return nil, fmt.Errorf("edge allocation capacity must be positive")
	}
	return &AllocationBook{capacity: capacity, allocations: make(map[string]Allocation)}, nil
}

func (b *AllocationBook) Reserve(operationID string, generation, units int, at time.Time) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if operationID == "" || generation < 1 || units < 1 {
		return fmt.Errorf("edge allocation request is incomplete")
	}
	if _, found := b.allocations[operationID]; found {
		return fmt.Errorf("edge allocation already exists")
	}
	used := 0
	for _, allocation := range b.allocations {
		if allocation.State == "reserved" || allocation.State == "committed" {
			used += allocation.Units
		}
	}
	if used+units > b.capacity {
		return fmt.Errorf("edge allocation capacity exceeded")
	}
	b.allocations[operationID] = Allocation{OperationID: operationID, Generation: generation, Units: units, ReservedAt: at, State: "reserved"}
	return nil
}

func (b *AllocationBook) Commit(operationID string, generation int, at time.Time) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	allocation, found := b.allocations[operationID]
	if !found || allocation.State != "reserved" {
		return fmt.Errorf("edge allocation is not reserved")
	}
	if allocation.Generation != generation {
		return fmt.Errorf("edge allocation generation mismatch")
	}
	allocation.State = "committed"
	allocation.CommittedAt = at
	b.allocations[operationID] = allocation
	return nil
}

func (b *AllocationBook) Cancel(operationID string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	allocation, found := b.allocations[operationID]
	if !found || allocation.State == "cancelled" {
		return false
	}
	allocation.State = "cancelled"
	b.allocations[operationID] = allocation
	return true
}

func (b *AllocationBook) Snapshot() []Allocation {
	b.mu.Lock()
	defer b.mu.Unlock()
	result := make([]Allocation, 0, len(b.allocations))
	for _, allocation := range b.allocations {
		result = append(result, allocation)
	}
	sort.SliceStable(result, func(i, j int) bool {
		return result[i].OperationID < result[j].OperationID
	})
	return result
}

func (b *AllocationBook) Available() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	used := 0
	for _, allocation := range b.allocations {
		if allocation.State == "reserved" || allocation.State == "committed" {
			used += allocation.Units
		}
	}
	return b.capacity - used
}

func (b *AllocationBook) Summary() map[string]any {
	allocations := b.Snapshot()
	states := make(map[string]int)
	for _, allocation := range allocations {
		states[allocation.State]++
	}
	return map[string]any{"capacity": b.capacity, "available": b.Available(), "states": states, "allocations": allocations}
}
