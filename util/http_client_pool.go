package util

import (
	"net/http"
	"sync"
	"time"
)

var (
	httpClientPool *HTTPClientPool
	once           sync.Once
)

type HTTPClientPool struct {
	clients []*http.Client
	mu      sync.RWMutex
	size    int
	index   int
}

func GetHTTPClientPool() *HTTPClientPool {
	once.Do(func() {
		httpClientPool = NewHTTPClientPool(10) // สร้าง pool ขนาด 10
	})
	return httpClientPool
}

func NewHTTPClientPool(size int) *HTTPClientPool {
	pool := &HTTPClientPool{
		clients: make([]*http.Client, size),
		size:    size,
	}

	// สร้าง HTTP clients ที่ optimized
	for i := 0; i < size; i++ {
		pool.clients[i] = &http.Client{
			Transport: &http.Transport{
				MaxIdleConns:          100,
				MaxIdleConnsPerHost:   50,
				IdleConnTimeout:       90 * time.Second,
				DisableKeepAlives:     false,
				MaxConnsPerHost:       75,
				TLSHandshakeTimeout:   10 * time.Second,
				ResponseHeaderTimeout: 45 * time.Second,
				ExpectContinueTimeout: 1 * time.Second,
			},
			Timeout: 60 * time.Second,
		}
	}

	return pool
}

func (p *HTTPClientPool) GetClient() *http.Client {
	p.mu.Lock()
	defer p.mu.Unlock()

	client := p.clients[p.index]
	p.index = (p.index + 1) % p.size
	return client
}
