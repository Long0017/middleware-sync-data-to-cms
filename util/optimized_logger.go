package util

import (
"bufio"
"fmt"
"log"
"os"
"path/filepath"
"sync"
"time"
)

type OptimizedLogger struct {
file       *os.File
writer     *bufio.Writer
buffer     chan string
quit       chan bool
wg         sync.WaitGroup
mu         sync.Mutex
isRunning  bool
logCount   int64
}

var (
optimizedLogger *OptimizedLogger
loggerOnce      sync.Once
)

func GetOptimizedLogger() *OptimizedLogger {
loggerOnce.Do(func() {
logger, err := NewOptimizedLogger("logs/app.log", 1000)
if err != nil {
log.Printf("Failed to create optimized logger: %v", err)
return
}
optimizedLogger = logger
log.Println("Optimized logging initialized")
})
return optimizedLogger
}

func NewOptimizedLogger(filename string, bufferSize int) (*OptimizedLogger, error) {
dir := filepath.Dir(filename)
if err := os.MkdirAll(dir, 0755); err != nil {
return nil, fmt.Errorf("failed to create log directory: %v", err)
}

file, err := os.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
if err != nil {
return nil, fmt.Errorf("failed to open log file: %v", err)
}

logger := &OptimizedLogger{
file:      file,
writer:    bufio.NewWriter(file),
buffer:    make(chan string, bufferSize),
quit:      make(chan bool),
isRunning: true,
}

logger.wg.Add(1)
go logger.processLogs()

return logger, nil
}

func (l *OptimizedLogger) processLogs() {
defer l.wg.Done()
ticker := time.NewTicker(1 * time.Second)
defer ticker.Stop()

for {
select {
case logMsg := <-l.buffer:
l.mu.Lock()
l.writer.WriteString(logMsg)
l.logCount++
l.mu.Unlock()

case <-ticker.C:
l.mu.Lock()
l.writer.Flush()
l.mu.Unlock()

case <-l.quit:
for {
select {
case logMsg := <-l.buffer:
l.writer.WriteString(logMsg)
default:
l.writer.Flush()
l.file.Close()
return
}
}
}
}
}

func (l *OptimizedLogger) GetStats() map[string]interface{} {
if l == nil {
return map[string]interface{}{
"error": "logger not initialized",
}
}

l.mu.Lock()
defer l.mu.Unlock()

return map[string]interface{}{
"buffer_size":     len(l.buffer),
"is_running":      l.isRunning,
"processed_count": l.logCount,
}
}
