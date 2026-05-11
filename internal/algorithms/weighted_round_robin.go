package algorithms

import (
	"sync/atomic"

	"github.com/load-balancer/lb/internal/pool"
)

type WeightedRoundRobin struct {
	backendCounter atomic.Int64
}

func (r *WeightedRoundRobin) NextBackend(backends []*pool.Backend) *pool.Backend {
	backendsLength := len(backends)
	if backendsLength == 0 {
		return nil
	}
	weightedBackends := expandedWeightedBackends(backends)
	totalBackend := len(weightedBackends)
	if totalBackend == 0 {
		return nil
	}
	counter := r.backendCounter.Add(1) - 1
	var requiredIndex int64 = counter % int64(totalBackend)
	return weightedBackends[requiredIndex]
}

func NewWeightedRoundRobin() *WeightedRoundRobin {
	// ** It will normally assign values of counter as zero
	return &WeightedRoundRobin{}

	// ** If we want to assign a value first initialize it and use store method -> BackendCounter.store(5)
}

func expandedWeightedBackends(backends []*pool.Backend) []*pool.Backend {
	var weightedBackends []*pool.Backend
	for _, backend := range backends {
		for i := 0; i < backend.Weight; i++ {
			// append backend to weightedBackends
			weightedBackends = append(weightedBackends, backend)
		}
	}
	return weightedBackends
}
