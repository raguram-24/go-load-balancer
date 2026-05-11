package algorithms

import (
	"sync/atomic"

	"github.com/load-balancer/lb/internal/pool"
)

type RoundRobin struct {
	backendCounter atomic.Int64
}

func (r *RoundRobin) NextBackend(backends []*pool.Backend) *pool.Backend {
	totalBackend := len(backends)
	if totalBackend == 0 {
		return nil
	}
	counter := r.backendCounter.Add(1) - 1
	var requiredIndex int64 = counter % int64(totalBackend)
	return backends[requiredIndex]
}

func NewRoundRobin() *RoundRobin {
	// ** It will normally assign values of counter as zero
	return &RoundRobin{}

	// ** If we want to assign a value first initialize it and use store method -> BackendCounter.store(5)
}
