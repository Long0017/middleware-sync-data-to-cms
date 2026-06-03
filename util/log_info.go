package util

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	model_log "jdbbank/cms_middleware_generate_ufx/model/log"
)

// KibanaLogService struct สำหรับ log service
type KibanaLogService struct {
	client    *http.Client
	kibanaURL string
}

// Global instance
var logService *KibanaLogService

func init() {
	// อย่า initialize ที่นี่ รอให้โหลด config ก่อน
	log.Printf("Log service module loaded")
}

// InitializeLogService initializes log service after config is loaded
func InitializeLogService() {
	logService = NewKibanaLogService()
	logURL := os.Getenv("LOG_URL")
	if logURL == "" {
		log.Printf("WARNING: LOG_URL not configured")
	} else {
		log.Printf("Log service initialized with URL: %s", logURL)
	}
}

// NewKibanaLogService creates a new Kibana logging service
func NewKibanaLogService() *KibanaLogService {
	return &KibanaLogService{
		client: &http.Client{
			Timeout: 10 * time.Second, // เพิ่ม timeout เป็น 10 วินาที
		},
		kibanaURL: os.Getenv("LOG_URL"),
	}
}

// SendLogFireAndForget sends log information to Kibana without waiting for response
// This is truly async and will not block or log errors to avoid spam
func (k *KibanaLogService) SendLogFireAndForget(logInfo *model_log.LogInfo) {
	go func() {
		// Send as single object, not array (เหมือนโปรเจ็คที่ทำงานได้)
		jsonData, err := json.Marshal(logInfo)
		if err != nil {
			log.Printf("Log: Marshal error: %v", err)
			return
		}

		// Skip if URL not configured
		if k.kibanaURL == "" {
			log.Printf("Log: URL not configured")
			return
		}

		log.Printf("Log: Sending to %s", k.kibanaURL)

		// Create HTTP request
		req, err := http.NewRequest("POST", k.kibanaURL, bytes.NewBuffer(jsonData))
		if err != nil {
			log.Printf("Log: Request creation error: %v", err)
			return
		}

		// Set headers
		req.Header.Set("Content-Type", "application/json")

		// Send request
		resp, err := k.client.Do(req)
		if err != nil {
			log.Printf("Log: Send error: %v", err)
			return
		}

		if resp != nil {
			log.Printf("Log: Response status: %d", resp.StatusCode)
			if resp.Body != nil {
				resp.Body.Close()
			}
		}
	}()
}

// SetLogInfo - main function for logging (compatible with existing code)
func SetLogInfo(logInfo *model_log.LogInfo) error {
	// Initialize if not done yet
	if logService == nil {
		InitializeLogService()
	}

	if logInfo == nil {
		return fmt.Errorf("log info cannot be nil")
	}

	// เพิ่ม timestamp ถ้ายังไม่มี (ใช้ format เหมือนโปรเจ็คที่ทำงานได้)
	now := time.Now()
	if logInfo.TransDate == "" {
		logInfo.TransDate = now.Format("2006-01-02")
	}
	if logInfo.TransTime == "" {
		logInfo.TransTime = now.Format("15:04:05 0001")
	}

	// ส่ง log แบบ fire-and-forget
	logService.SendLogFireAndForget(logInfo)
	return nil
} // Backward compatibility functions
func ForceFlushLogs() error {
	log.Printf("Using async API logging - no flush needed")
	return nil
}

func CleanupOldLogFiles(daysToKeep int) error {
	log.Printf("Using async API logging - no files to cleanup")
	return nil
}

// Stats function for monitoring
func GetLogStats() map[string]interface{} {
	return map[string]interface{}{
		"mode":    "async_api_logging",
		"log_url": os.Getenv("LOG_URL"),
		"status":  "active",
	}
}

// Helper function for string conversion
func getStringValue(value interface{}) string {
	if value == nil {
		return ""
	}
	if str, ok := value.(string); ok {
		return str
	}
	return fmt.Sprintf("%v", value)
}
