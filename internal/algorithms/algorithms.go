package algorithms

import "github.com/load-balancer/lb/internal/pool"

type Balancer interface {
	// ** Here pool means package not Pool Entity
	NextBackend(backends []*pool.Backend) *pool.Backend
}
