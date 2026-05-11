package algorithms

import (
	"github.com/load-balancer/lb/internal/pool"
)

type WeightedLeastConnections struct{}

func (r *WeightedLeastConnections) NextBackend(backends []*pool.Backend) *pool.Backend {
	// ** 1. Validation.
	backendsLength := len(backends)
	if backendsLength == 0 {
		return nil
	}
	var leastBackend *pool.Backend
	var leastScore float64

	for _, backend := range backends {
		if backend.Weight == 0 {
			continue
		}
		score := float64(backend.ActiveConnections.Load()) / float64(backend.Weight)
		if leastBackend == nil || score < leastScore {
			leastScore = score
			leastBackend = backend
		}
	}
	return leastBackend

}

// ! If a function needs to exported then first letter should be Capital
func NewWeightedLeastConnections() *WeightedLeastConnections {
	// ** Returning the pointer
	return &WeightedLeastConnections{}
}
