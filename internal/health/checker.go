package health

import (
	"fmt"
	"net/http"
	"time"

	"github.com/load-balancer/lb/internal/pool"
)

type HealthChecker struct {
	pool          *pool.Pool
	checkInterval time.Duration
	httpClient    *http.Client
}

func NewHealthChecker(pool *pool.Pool, checkInterval time.Duration, httpClient *http.Client) *HealthChecker {
	if httpClient == nil {
		httpClient = &http.Client{
			Timeout: 5 * time.Second,
		}
	}
	return &HealthChecker{
		pool:          pool,
		checkInterval: checkInterval,
		httpClient:    httpClient,
	}
}

func (hc *HealthChecker) Start() {
	// ! Goroutine func(){} defines anonymous function
	// ! To Call it immediately structure should be func(){}()
	go func() {
		ticker := time.NewTicker(hc.checkInterval)
		for {
			<-ticker.C
			// ** Function handling checking the backends
			allBackends := hc.pool.GetAllBackends()
			for _, backend := range allBackends {
				go hc.checkBackend(backend)
			}
		}
	}()
}

func (hc *HealthChecker) checkBackend(backend *pool.Backend) {
	url := fmt.Sprintf("http://%s:%d/health", backend.Address, backend.Port)
	start := time.Now()
	resp, err := hc.httpClient.Get(url)
	elapsed := time.Since(start).Milliseconds()

	if err != nil {
		backend.SetHealthy(false, time.Now(), elapsed)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		backend.SetHealthy(true, time.Now(), elapsed)
		return
	} else {
		backend.SetHealthy(false, time.Now(), elapsed)
	}

}
