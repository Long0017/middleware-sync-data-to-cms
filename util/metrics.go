package util

import (
	"sync/atomic"
	"time"
)

type Metrics struct {
	ProcessedCount  int64
	SuccessCount    int64
	FailureCount    int64
	LastProcessTime time.Time
	StartTime       time.Time
}

var AppMetrics = &Metrics{
	StartTime: time.Now(),
}

func (m *Metrics) IncrementProcessed() {
	atomic.AddInt64(&m.ProcessedCount, 1)
	m.LastProcessTime = time.Now()
}

func (m *Metrics) IncrementSuccess() {
	atomic.AddInt64(&m.SuccessCount, 1)
}

func (m *Metrics) IncrementFailure() {
	atomic.AddInt64(&m.FailureCount, 1)
}

func (m *Metrics) GetStats() map[string]interface{} {
	processed := atomic.LoadInt64(&m.ProcessedCount)
	success := atomic.LoadInt64(&m.SuccessCount)
	failure := atomic.LoadInt64(&m.FailureCount)

	successRate := float64(0)
	if processed > 0 {
		successRate = float64(success) / float64(processed) * 100
	}

	return map[string]interface{}{
		"total_processed": processed,
		"success_count":   success,
		"failure_count":   failure,
		"success_rate":    successRate,
		"uptime":          time.Since(m.StartTime).String(),
		"last_process":    m.LastProcessTime.Format("2006-01-02 15:04:05"),
	}
}

func (m *Metrics) Reset() {
	atomic.StoreInt64(&m.ProcessedCount, 0)
	atomic.StoreInt64(&m.SuccessCount, 0)
	atomic.StoreInt64(&m.FailureCount, 0)
	m.StartTime = time.Now()
}
