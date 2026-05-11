// ** Entity of Pool where It will contains group of backends
package pool

import (
	"errors"
	"sync"
	"time"
)

type Pool struct {
	ID        string
	Name      string
	Algorithm Algorithm
	Enabled   bool
	CreatedAt time.Time
	UpdatedAt time.Time
	mu        sync.RWMutex
	backends  []*Backend
}
type Algorithm string

const (
	ROUND_ROBIN                Algorithm = "roundRobin"
	WEIGHTED_ROUND_ROBIN       Algorithm = "weightedRoundRobin"
	LEAST_CONNECTIONS          Algorithm = "leastConnections"
	WEIGHTED_LEAST_CONNECTIONS Algorithm = "weightedLeastConnections"
)

// ** In GO when an operation can fail, the convention is to return an error as last return

// ** Add a Backend to pool
func (p *Pool) AddBackend(b *Backend) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.isBackendAlreadyExists(b.ID) {
		return errors.New("backend already exists")
	}
	p.backends = append(p.backends, b)
	return nil
}

// ** Delete a Backend from pool
func (p *Pool) DeleteBackend(id string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.isBackendAlreadyExists(id) {
		return errors.New("requested backend not found")
	}
	for i, existing := range p.backends {
		if existing.ID == id {
			p.backends = append(p.backends[:i], p.backends[i+1:]...)
			return nil
		}

	}

	return nil
}

// ** Get a Backend
func (p *Pool) GetBackend(id string) (*Backend, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	for _, existing := range p.backends {
		if existing.ID == id {
			return existing, nil
		}
	}
	return nil, errors.New("backend not found")
}

func (p *Pool) isBackendAlreadyExists(id string) bool {
	for _, existing := range p.backends {
		if existing.ID == id {
			return true
		}

	}
	return false
}

type CreatePoolInput struct {
	ID        string
	Name      string
	Algorithm Algorithm
}

func NewPool(input CreatePoolInput) *Pool {
	return &Pool{
		ID:        input.ID,
		Algorithm: input.Algorithm,
		Name:      input.Name,
		Enabled:   true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

func (p *Pool) GetHealthyBackends() []*Backend {
	p.mu.RLock()
	defer p.mu.RUnlock()
	// ** Initializing a slice variable
	var healthyBackends []*Backend
	for _, backend := range p.backends {
		if backend.IsHealthy() {
			// ** Add new element to slice
			healthyBackends = append(healthyBackends, backend)
		}

	}
	return healthyBackends
}

func (p *Pool) GetAllBackends() []*Backend {
	p.mu.RLock()
	defer p.mu.RUnlock()
	// ! Cannot return actual slice, leads to unplanned modification by other services.
	// ** Make a copy and send that copy
	// ** make function creates a slice with same length of input slice.
	result := make([]*Backend, len(p.backends))
	// ** Copy the contents from input slice to output slice.
	copy(result, p.backends)
	return result
}
