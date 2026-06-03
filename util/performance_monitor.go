package util

import (
	"runtime"
	"sync/atomic"
	"time"
)

type PerformanceMonitor struct {
	startTime       time.Time
	requestCount    int64
	errorCount      int64
	averageResponse time.Duration
	totalResponse   int64
	responseCount   int64
}

var (
	PerfMonitor = &PerformanceMonitor{
		startTime: time.Now(),
	}
)

func (pm *PerformanceMonitor) RecordRequest() {
	atomic.AddInt64(&pm.requestCount, 1)
}

func (pm *PerformanceMonitor) RecordError() {
	atomic.AddInt64(&pm.errorCount, 1)
}

func (pm *PerformanceMonitor) RecordResponse(duration time.Duration) {
	atomic.AddInt64(&pm.totalResponse, duration.Nanoseconds())
	atomic.AddInt64(&pm.responseCount, 1)

	// คำนวณ average แบบ atomic
	if count := atomic.LoadInt64(&pm.responseCount); count > 0 {
		total := atomic.LoadInt64(&pm.totalResponse)
		pm.averageResponse = time.Duration(total / count)
	}
}

func (pm *PerformanceMonitor) GetStats() map[string]interface{} {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	requestCount := atomic.LoadInt64(&pm.requestCount)
	errorCount := atomic.LoadInt64(&pm.errorCount)

	successRate := float64(0)
	if requestCount > 0 {
		successRate = float64(requestCount-errorCount) / float64(requestCount) * 100
	}

	uptime := time.Since(pm.startTime)

	return map[string]interface{}{
		"application": map[string]interface{}{
			"total_processed": requestCount,
			"success_rate":    successRate,
			"uptime":          uptime.String(),
		},
		"performance": map[string]interface{}{
			"memory_alloc_mb":  bToMb(m.Alloc),
			"goroutines_count": runtime.NumGoroutine(),
			"cpu_cores":        runtime.NumCPU(),
			"gc_cycles":        m.NumGC,
			"avg_gc_pause_ms":  float64(m.PauseTotalNs) / float64(m.NumGC) / 1e6,
		},
		"logging": func() map[string]interface{} {
			logger := GetOptimizedLogger()
			if logger != nil {
				return logger.GetStats()
			}
			return map[string]interface{}{"status": "not initialized"}
		}(),
	}
}

func (pm *PerformanceMonitor) ForceGC() {
	runtime.GC()
}

func bToMb(b uint64) float64 {
	return float64(b) / 1024 / 1024
}
