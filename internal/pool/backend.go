// ** Entity of the Single Backend handles by Load Balancer
package pool

import (
	"sync"
	"sync/atomic"
	"time"
)

type Backend struct {
	ID                string
	PoolID            string
	Address           string
	Port              int32
	Weight            int
	MaxConnections    int
	Enabled           bool
	ActiveConnections atomic.Int64
	TotalRequests     atomic.Int64
	FailedRequests    atomic.Int64
	CreatedAt         time.Time
	UpdatedAt         time.Time
	// group health-related fields under one mutex
	mu                  sync.RWMutex
	healthy             bool
	lastCheck           time.Time
	responseTimeMs      int64
	consecutiveFailures int
}

type HealthStatus struct {
	Healthy             bool
	LastCheck           time.Time
	ResponseTimeMs      int64
	ConsecutiveFailures int
}

type CreateBackendInput struct {
	ID             string
	PoolID         string
	Address        string
	Port           int32
	Weight         int
	MaxConnections int
}

func (b *Backend) IsHealthy() bool {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.healthy
}

func (b *Backend) SetHealthy(healthy bool, lastCheck time.Time, responseTime int64) {
	b.mu.Lock()
	// ** Always put unlock after lock to avoid issues if any panics happens
	defer b.mu.Unlock()
	if !healthy {
		b.consecutiveFailures++
		if b.consecutiveFailures >= 3 {
			b.healthy = false
		}
	} else {
		b.consecutiveFailures = 0
		b.healthy = true
	}
	b.lastCheck = lastCheck
	b.responseTimeMs = responseTime
}

func (b *Backend) GetHealthStatus() HealthStatus {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return HealthStatus{
		Healthy:             b.healthy,
		LastCheck:           b.lastCheck,
		ResponseTimeMs:      b.responseTimeMs,
		ConsecutiveFailures: b.consecutiveFailures,
	}
}

func NewBackend(incomingBackend CreateBackendInput) *Backend {
	return &Backend{
		ID:             incomingBackend.ID,
		PoolID:         incomingBackend.PoolID,
		Address:        incomingBackend.Address,
		Port:           incomingBackend.Port,
		MaxConnections: incomingBackend.MaxConnections,
		Weight:         incomingBackend.Weight,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
		healthy:        false,
		Enabled:        true,
	}
}
