package helper

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

var (
	mu      sync.Mutex
	counter int64
)

func generateUniqueID() (string, error) {
	now := time.Now()
	timestamp := now.UnixNano() / int64(time.Millisecond) // Millisecond precision

	mu.Lock()
	counter++
	suffix := counter
	mu.Unlock()

	return fmt.Sprintf("%d-%d", timestamp, suffix), nil
}

// generateUniqueID generates a random unique identifier
// func generateUniqueID() (string, error) {
// 	bytes := make([]byte, 16)
// 	if _, err := rand.Read(bytes); err != nil {
// 		return "", fmt.Errorf("error generating unique ID: %w", err)
// 	}
// 	return hex.EncodeToString(bytes), nil
// }

// getStringValue safely extracts a string value from an interface.
func getStringValue(value interface{}) string {
	if value == nil {
		return ""
	}
	return strings.TrimSpace(value.(string))
}

// getFormattedDate safely formats a time.Time value from an interface.
func getFormattedDate(value interface{}) string {
	if value == nil {
		return ""
	}
	if t, ok := value.(time.Time); ok {
		return t.Format("2006-01-02")
	}
	return ""
}
