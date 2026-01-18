package logger

import (
	"fmt"
	"os"
	"sync"
	"time"
)

type Logger struct {
	file *os.File
	mu   sync.Mutex
}

var logInstance *Logger
var once sync.Once

// Initialize creates a new logger with a timestamped log file
func Initialize() (*Logger, error) {
	var err error
	once.Do(func() {
		timestamp := time.Now().Format("20060102_150405")
		filename := fmt.Sprintf("log_file_%s.txt", timestamp)

		file, openErr := os.OpenFile(filename, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if openErr != nil {
			err = fmt.Errorf("failed to create log file: %w", openErr)
			return
		}

		logInstance = &Logger{
			file: file,
		}
	})

	return logInstance, err
}

// Log writes a log entry in a thread-safe manner
func (l *Logger) Log(level, message string) {
	if l == nil {
		return
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	logEntry := fmt.Sprintf("[%s] [%s] %s\n", timestamp, level, message)

	if _, err := l.file.WriteString(logEntry); err != nil {
		// Fallback to stderr if file write fails
		fmt.Fprintf(os.Stderr, "Failed to write to log file: %v\n", err)
	}
}

// Info logs an info message
func (l *Logger) Info(message string) {
	l.Log("INFO", message)
}

// Error logs an error message
func (l *Logger) Error(message string) {
	l.Log("ERROR", message)
}

// Close closes the log file
func (l *Logger) Close() error {
	if l.file != nil {
		return l.file.Close()
	}
	return nil
}

// GetInstance returns the singleton logger instance
func GetInstance() *Logger {
	return logInstance
}
