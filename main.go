package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"time"

	"jdbbank/cms_middleware_generate_ufx/controller"
	"jdbbank/cms_middleware_generate_ufx/util"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables with fallback paths
	envPaths := []string{
		"config/.env",
		".env",
		"/app/config/.env", // สำหรับ Docker container
	}

	envLoaded := false
	for _, path := range envPaths {
		if err := godotenv.Load(path); err == nil {
			log.Printf("Environment loaded from: %s", path)
			envLoaded = true
			break
		}
	}

	if !envLoaded {
		log.Println("Warning: No .env file found, using system environment variables")
	}

	// Initialize log service after config is loaded
	util.InitializeLogService()

	// Initialize optimized logger
	_ = util.GetOptimizedLogger()

	// Initialize Fiber app with optimized settings
	app := fiber.New(fiber.Config{
		Prefork:                  false, // ไม่ใช้ prefork เพื่อ simplicity
		DisableKeepalive:         false, // เปิด keepalive
		DisableDefaultDate:       true,  // ปิด default date header
		DisableHeaderNormalizing: true,  // ลด overhead
		ReadTimeout:              30 * time.Second,
		WriteTimeout:             30 * time.Second,
		IdleTimeout:              60 * time.Second,
		ReduceMemoryUsage:        true, // ลดการใช้ memory
	})

	// เพิ่ม endpoint สำหรับ metrics
	app.Get("/metrics", func(c *fiber.Ctx) error {
		stats := util.AppMetrics.GetStats()
		return c.JSON(stats)
	})

	// เพิ่ม endpoint สำหรับ performance monitoring
	app.Get("/performance", func(c *fiber.Ctx) error {
		stats := util.PerfMonitor.GetStats()
		return c.JSON(stats)
	})

	// เพิ่ม endpoint สำหรับ force GC
	app.Post("/performance/gc", func(c *fiber.Ctx) error {
		util.PerfMonitor.ForceGC()
		return c.JSON(fiber.Map{
			"message": "Garbage collection triggered",
			"time":    time.Now(),
		})
	})

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "healthy",
			"time":   time.Now(),
		})
	})

	// เพิ่ม endpoint สำหรับ manual trigger
	app.Post("/trigger-batch", func(c *fiber.Ctx) error {
		log.Println("Manual batch processing triggered...")
		go controller.BatchController()
		return c.JSON(fiber.Map{
			"message": "Batch processing started",
			"time":    time.Now(),
		})
	})

	// เพิ่ม endpoint สำหรับตรวจสอบ worker pool stats
	app.Get("/worker-stats", func(c *fiber.Ctx) error {
		// ต้องเก็บ reference ของ workerPool ไว้
		return c.JSON(fiber.Map{
			"worker_count": 100,
			"message":      "Worker pool stats endpoint - implement in BatchProcessor",
		})
	})

	// เพิ่ม endpoint สำหรับตรวจสอบ log stats
	app.Get("/log-stats", func(c *fiber.Ctx) error {
		stats := util.GetLogStats()
		return c.JSON(stats)
	})

	app.Post("/flush-logs", func(c *fiber.Ctx) error {
		err := util.ForceFlushLogs()
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(fiber.Map{"message": "Logs flushed successfully"})
	})

	app.Delete("/cleanup-logs/:days", func(c *fiber.Ctx) error {
		days, err := strconv.Atoi(c.Params("days"))
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid days parameter"})
		}

		err = util.CleanupOldLogFiles(days)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(fiber.Map{"message": fmt.Sprintf("Cleaned up log files older than %d days", days)})
	})
	// เพิ่ม endpoint สำหรับตรวจสอบ circuit breaker
	app.Get("/circuit-breaker-stats", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"state": "Check circuit breaker state",
		})
	})

	// Initialize and start cron job
	// startCronJob()
	startCronJobWithImmediateRun()

	// Start Fiber app in a separate goroutine
	go func() {
		if err := app.Listen(":8885"); err != nil {
			log.Println("Error starting Fiber app: ", err)
		}
	}()

	// Graceful shutdown
	gracefulShutdown(app)
}

// func startCronJob() {
// 	c := cron.New()

// 	// ประมวลผลทุก 10 นาที (เพิ่มเวลาขึ้นเพื่อให้แต่ละรอบทำงานเสร็จ)
// 	_, err := c.AddFunc("*/10 * * * *", func() {
// 		log.Println("=== Start scheduled batch processing ===")
// 		controller.BatchController()
// 		log.Println("=== Completed scheduled batch processing ===")
// 	})

// 	if err != nil {
// 		log.Println("Error scheduling cron job: ", err)
// 	}

//		c.Start()
//		log.Println("Cron job started - will run every 10 minutes")
//	}
func startCronJobWithImmediateRun() {
	// สร้าง channel สำหรับการหยุดทำงาน
	quit := make(chan bool)

	// รันรอบแรกทันที
	log.Println("=== Initial batch processing run (startup) ===")
	controller.BatchController()
	log.Println("=== Completed initial batch processing run ===")

	// เริ่ม goroutine สำหรับการรันต่อไป
	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				log.Println("=== Start scheduled batch processing ===")
				controller.BatchController()
				log.Println("=== Completed scheduled batch processing ===")
			case <-quit:
				log.Println("Stopping batch processing scheduler...")
				return
			}
		}
	}()

	log.Println("Batch processing started - ran immediately on startup, will run every 10 minutes")
}

func gracefulShutdown(app *fiber.App) {
	// Create a channel to listen for OS signals
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)

	// Block until we receive an OS signal
	<-quit

	log.Println("Shutting down server...")

	// Create a deadline to wait for server to shutdown gracefully
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := app.ShutdownWithContext(ctx); err != nil {
		log.Println("Server forced to shutdown: ", err)
	}

	log.Println("Server exiting")
}
