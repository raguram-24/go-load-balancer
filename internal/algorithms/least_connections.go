package algorithms

import (
	"github.com/load-balancer/lb/internal/pool"
)

type LeastConnections struct{}

func (r *LeastConnections) NextBackend(backends []*pool.Backend) *pool.Backend {
	// ** 1. Validation.
	backendsLength := len(backends)
	if backendsLength == 0 {
		return nil
	}
	// ** 2. Assign backend with least connection as first backend in the list.
	leastActiveBackend := backends[0]
	// ** 3. Loop and find the backend with minimum active connections
	for _, backend := range backends[1:] {
		currentActiveConnections := leastActiveBackend.ActiveConnections.Load()
		incomingActiveConnections := backend.ActiveConnections.Load()
		if currentActiveConnections > incomingActiveConnections {
			leastActiveBackend = backend
		}
	}
	return leastActiveBackend
}

// ! If a function needs to exported then first letter should be Capital
func NewLeastConnections() *LeastConnections {
	// ** Returning the pointer
	return &LeastConnections{}
}
