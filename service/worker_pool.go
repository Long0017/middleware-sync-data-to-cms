package service

import (
	"database/sql"
	"log"
	"sync"
	"sync/atomic"
	"time"

	model_get_info "jdbbank/cms_middleware_generate_ufx/model/get_info"
	"jdbbank/cms_middleware_generate_ufx/util"
)

type WorkerPool struct {
	workerCount   int
	jobQueue      chan Job
	db            *sql.DB
	wg            sync.WaitGroup
	quit          chan bool
	activeJobs    int64 // ตัวนับงานที่กำลังทำอยู่
	processedJobs int64 // ตัวนับงานที่ทำเสร็จแล้ว
}

type Job struct {
	Data    model_get_info.GET_UFX_INFO_MODEL
	JobType string // "addFull", "addAccount", "addCIF", etc.
}

func NewWorkerPool(workerCount int, db *sql.DB) *WorkerPool {
	// คำนวณ queue size แบบ dynamic ตาม worker count
	queueSize := workerCount * 100 // 50 workers = 5000 queue size
	if queueSize < 3000 {
		queueSize = 3000 // minimum queue size
	}

	return &WorkerPool{
		workerCount:   workerCount,
		jobQueue:      make(chan Job, queueSize),
		db:            db,
		quit:          make(chan bool),
		activeJobs:    0,
		processedJobs: 0,
	}
}

func (wp *WorkerPool) Start() {
	// เริ่ม workers
	for i := 0; i < wp.workerCount; i++ {
		wp.wg.Add(1)
		go wp.worker(i)
	}
}

func (wp *WorkerPool) Stop() {
	close(wp.quit)
	wp.wg.Wait()
	close(wp.jobQueue)
}

func (wp *WorkerPool) AddJob(job Job) {
	select {
	case wp.jobQueue <- job:
		atomic.AddInt64(&wp.activeJobs, 1)
	case <-wp.quit:
		return
	}
}

// รอให้งานทั้งหมดในคิวเสร็จสิ้น
func (wp *WorkerPool) WaitForCompletion() {
	timeout := time.After(20 * time.Minute) // เพิ่ม timeout สำหรับ 100 workers
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()

	lastActiveCount := int64(-1)
	stableCount := 0

	for {
		select {
		case <-timeout:
			log.Printf("WaitForCompletion timeout reached after 45 minutes")
			return
		case <-ticker.C:
			active := atomic.LoadInt64(&wp.activeJobs)
			queueLen := len(wp.jobQueue)
			if active == 0 && queueLen == 0 {
				log.Printf("All jobs completed. Total processed: %d", atomic.LoadInt64(&wp.processedJobs))
				return
			}
			// ตรวจสอบว่า active jobs คงที่หรือไม่ (อาจ stuck)
			if active == lastActiveCount {
				stableCount++
				if stableCount > 1200 { // 1 นาที (50ms * 1200)
					log.Printf("WARNING: Active jobs unchanged for 1 minute (active: %d, queue: %d)", active, queueLen)
				}
			} else {
				stableCount = 0
				lastActiveCount = active
			}

			// Log progress ทุก 10 วินาที
			if stableCount%200 == 0 {
				log.Printf("Progress: %d active jobs, %d queued", active, queueLen)
			}
		}
	}
}

func (wp *WorkerPool) worker(id int) {
	defer wp.wg.Done()

	for {
		select {
		case job := <-wp.jobQueue:
			wp.processJob(job, id)
			atomic.AddInt64(&wp.activeJobs, -1)
			atomic.AddInt64(&wp.processedJobs, 1)
		case <-wp.quit:
			log.Printf("Worker %d stopping", id)
			return
		}
	}
}

func (wp *WorkerPool) processJob(job Job, workerID int) {
	log.Printf("Worker %d processing job for CIF: %s (Type: %s)",
		workerID, getStringValue(job.Data.CUSTOMER_NO), job.JobType)

	start := time.Now()
	err := util.GenerateUFXFile(wp.db, job.Data, job.JobType)
	duration := time.Since(start)

	if err != nil {
		log.Printf("Worker %d failed to process job for CIF %s: %v (took %v)",
			workerID, getStringValue(job.Data.CUSTOMER_NO), err, duration)
	} else {
		log.Printf("Worker %d completed job for CIF %s (took %v)",
			workerID, getStringValue(job.Data.CUSTOMER_NO), duration)
	}
}

// เพิ่มฟังก์ชันสำหรับตรวจสอบสถานะ
func (wp *WorkerPool) GetStats() map[string]interface{} {
	return map[string]interface{}{
		"active_jobs":    atomic.LoadInt64(&wp.activeJobs),
		"processed_jobs": atomic.LoadInt64(&wp.processedJobs),
		"queue_length":   len(wp.jobQueue),
		"worker_count":   wp.workerCount,
	}
}

func getStringValue(value interface{}) string {
	if value == nil {
		return ""
	}
	return value.(string)
}
