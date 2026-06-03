package controller

import (
	"database/sql"
	"log"
	"time"

	"jdbbank/cms_middleware_generate_ufx/connection"
	model_get_info "jdbbank/cms_middleware_generate_ufx/model/get_info"
	"jdbbank/cms_middleware_generate_ufx/repository"
	"jdbbank/cms_middleware_generate_ufx/service"
)

type BatchProcessor struct {
	batchSize   int
	workerCount int
}

func NewBatchProcessor() *BatchProcessor {
	return &BatchProcessor{
		batchSize:   2000, // เพิ่มจาก 1000 เป็น 2000 เพื่อลด DB round trips
		workerCount: 50,   // ลดจาก 100 เป็น 50 เพื่อประสิทธิภาพที่ดีขึ้น
	}
}

func BatchController() {
	// เชื่อมต่อ database ครั้งเดียวตั้งแต่เริ่มต้น
	db, err := connection.ConnectDB()
	if err != nil {
		log.Printf("Error connecting to database: %v", err)
		return
	}
	defer db.Close()

	processor := NewBatchProcessor()
	processor.ProcessStatusSequentiallyWithDB(db) // ส่ง db connection ผ่าน parameter
}

// เพิ่ม method ใหม่ที่รับ db connection เป็น parameter
func (bp *BatchProcessor) ProcessStatusSequentiallyWithDB(db *sql.DB) {
	// สร้าง worker pool โดยใช้ connection ที่ส่งมา
	workerPool := service.NewWorkerPool(bp.workerCount, db)
	workerPool.Start()
	defer workerPool.Stop()

	// ประมวลผล Status N ให้เสร็จก่อน
	log.Println("=== Starting processing Status N (New) ===")
	totalN := bp.processStatusCompletely(db, "N", workerPool)
	log.Printf("=== Completed Status N: Total %d records processed ===", totalN)

	// หน่วงเวลาก่อนประมวลผล status ถัดไป
	// time.Sleep(2 * time.Second)

	// ประมวลผล Status A หลังจาก N เสร็จแล้ว
	log.Println("=== Starting processing Status A (Add) ===")
	totalA := bp.processStatusCompletely(db, "A", workerPool)
	log.Printf("=== Completed Status A: Total %d records processed ===", totalA)

	// หน่วงเวลาก่อนประมวลผล status ถัดไป
	time.Sleep(2 * time.Second)

	log.Println("=== Starting processing Status U (Update) ===")
	totalU := bp.processStatusCompletely(db, "U", workerPool)
	log.Printf("=== Completed Status U: Total %d records processed ===", totalU)

	// หน่วงเวลาก่อนประมวลผล status ถัดไป
	time.Sleep(2 * time.Second)

	log.Println("=== Starting processing Status M (UpdateMember) ===")
	totalM := bp.processStatusCompletely(db, "M", workerPool)
	log.Printf("=== Completed Status M: Total %d records processed ===", totalM)

	log.Println("=== Starting processing Status S (UpdateShortName) ===")
	totalS := bp.processStatusCompletely(db, "S", workerPool)
	log.Printf("=== Completed Status S: Total %d records processed ===", totalS)

	// ✅ รอให้งานทั้งหมดเสร็จเพียงครั้งเดียว
	log.Printf("=== All jobs queued (N:%d, A:%d, U:%d, M:%d, S:%d), waiting for completion... ===", totalN, totalA, totalU, totalM, totalS)
	workerPool.WaitForCompletion()
	log.Println("=== All processing completed! ===")
}

// เก็บ method เดิมไว้เพื่อ backward compatibility
func (bp *BatchProcessor) ProcessStatusSequentially() {
	// เชื่อมต่อ database
	db, err := connection.ConnectDB()
	if err != nil {
		log.Printf("Error connecting to database: %v", err)
		return
	}
	defer db.Close()

	bp.ProcessStatusSequentiallyWithDB(db)
}

// ประมวลผล status หนึ่งๆ ให้เสร็จสิ้นทั้งหมด
func (bp *BatchProcessor) processStatusCompletely(db *sql.DB, status string, workerPool *service.WorkerPool) int {
	offset := 0
	totalProcessed := 0
	batchCount := 0

	log.Printf("Starting processing status: %s", status)

	for {
		batchCount++
		log.Printf("Processing batch %d for status %s (offset: %d)", batchCount, status, offset)

		// ดึงข้อมูลแบบ batch
		data, err := repository.GetInfo(db, status, bp.batchSize, offset)
		if err != nil {
			log.Printf("Error getting data for status %s at offset %d: %v", status, offset, err)
			break
		}

		if len(data) == 0 {
			log.Printf("No more data found for status %s", status)
			break // ไม่มีข้อมูลแล้ว
		}

		log.Printf("Found %d records in batch %d for status %s", len(data), batchCount, status)

		// ✅ ส่งงานไปยัง worker pool แบบ async (ไม่รอ)
		bp.processAndWaitForBatch(data, status, workerPool)

		totalProcessed += len(data)
		offset += bp.batchSize

		log.Printf("Queued batch %d for status %s: %d records (total queued: %d)",
			batchCount, status, len(data), totalProcessed)

		// ✅ ลดเวลา sleep ลง
		// time.Sleep(100 * time.Millisecond) // ลดจาก 500ms เป็น 100ms

		// ถ้าได้ข้อมูลน้อยกว่า batch size แสดงว่าเป็น batch สุดท้าย
		if len(data) < bp.batchSize {
			log.Printf("Last batch detected for status %s (got %d < %d)", status, len(data), bp.batchSize)
			break
		}
	}

	// ✅ รอให้งานทั้งหมดเสร็จเมื่อส่งครบแล้ว
	// log.Printf("All batches queued for status %s, waiting for completion...", status)
	// workerPool.WaitForCompletion()
	// log.Printf("Finished processing status %s: total %d records in %d batches", status, totalProcessed, batchCount)

	return totalProcessed
}

// ประมวลผล batch และรอให้เสร็จสิ้น
func (bp *BatchProcessor) processAndWaitForBatch(data []model_get_info.GET_UFX_INFO_MODEL, status string, workerPool *service.WorkerPool) {
	jobCount := 0

	// ส่งงานทั้งหมดใน batch นี้ไปยัง worker pool
	for _, item := range data {
		jobType := bp.getJobType(status, item)
		if jobType != "" {
			workerPool.AddJob(service.Job{
				Data:    item,
				JobType: jobType,
			})
			jobCount++
		}
	}

	// ✅ Log แค่ count เท่านั้น - ไม่ต้อง check frequency
	if jobCount > 0 {
		log.Printf("Queued %d jobs for status %s", jobCount, status)
	}
}

func (bp *BatchProcessor) getJobType(status string, item model_get_info.GET_UFX_INFO_MODEL) string {
	switch status {
	case "N":
		if getStringValue(item.ACCOUNT_NO) != "" && len(getStringValue(item.ACCOUNT_NO)) == 17 {
			return "addFull"
		}
	case "A":
		return "addAccount"
	case "U":
		return "addCIF"
	case "M":
		return "UpdateMember"
	case "S":
		return "UpdateShortName"
	default:
		log.Printf("Unknown status: %s", status)
	}
	return ""
}

func getStringValue(value interface{}) string {
	if value == nil {
		return ""
	}
	return value.(string)
}
