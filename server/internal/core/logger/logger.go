package logger

import (
	"fmt"
	"log"
	"os"
	"time"
)

type AppLogger interface {
	Debug(msg string)
	Info(msg string)
	Warn(msg string)
	Error(msg string, err error)
	Fatal(msg string, err error)
}

type StdLogger struct {
	logger *log.Logger
}

func NewLogger() AppLogger {
	// disable default timestamp
	return &StdLogger{
		logger: log.New(os.Stdout, "", 0),
	}
}

// helper to format log line with full color
func format(level, color, msg string) string {
	timestamp := time.Now().Format("2006/01/02 15:04:05")
	// wrap the entire line in the color
	return fmt.Sprintf("%s%s - [%s] - %s%s", color, timestamp, level, msg, "\033[0m")
}

func (l *StdLogger) Debug(msg string) {
	l.logger.Println(format("DEBUG", "\033[36m", msg))
}

func (l *StdLogger) Info(msg string) {
	l.logger.Println(format("INFO", "\033[32m", msg))
}

func (l *StdLogger) Warn(msg string) {
	l.logger.Println(format("WARN", "\033[33m", msg))
}

func (l *StdLogger) Error(msg string, err error) {
	l.logger.Println(format("ERROR", "\033[31m", fmt.Sprintf("%s: %v", msg, err)))
}

func (l *StdLogger) Fatal(msg string, err error) {
	l.logger.Fatal(format("FATAL", "\033[31m", fmt.Sprintf("%s: %v", msg, err)))
}
