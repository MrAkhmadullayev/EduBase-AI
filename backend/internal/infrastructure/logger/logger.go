package logger

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"
)

type LogLevel string

const (
	DEBUG   LogLevel = "DEBUG"
	INFO    LogLevel = "INFO"
	WARNING LogLevel = "WARNING"
	ERROR   LogLevel = "ERROR"
)

type Logger struct {
	level LogLevel
}

type Fields map[string]interface{}

var defaultLogger *Logger

func init() {
	defaultLogger = &Logger{level: INFO}
}

func NewLogger(level LogLevel) *Logger {
	return &Logger{level: level}
}

func (l *Logger) canLog(level LogLevel) bool {
	levels := map[LogLevel]int{
		DEBUG:   0,
		INFO:    1,
		WARNING: 2,
		ERROR:   3,
	}
	return levels[level] >= levels[l.level]
}

func (l *Logger) log(level LogLevel, message string, fields Fields) {
	if !l.canLog(level) {
		return
	}

	timestamp := time.Now().Format("2006-01-02 15:04:05.000")
	fieldStr := ""
	if len(fields) > 0 {
		for k, v := range fields {
			fieldStr += fmt.Sprintf(" %s=%v", k, v)
		}
	}

	logMsg := fmt.Sprintf("[%s] [%s] %s%s", timestamp, level, message, fieldStr)
	log.Println(logMsg)

	// Also write to file for persistence
	writeToFile(logMsg)
}

func writeToFile(message string) {
	file, err := os.OpenFile("./backend.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening log file: %v\n", err)
		return
	}
	defer file.Close()

	_, err = file.WriteString(message + "\n")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error writing to log file: %v\n", err)
	}
}

// Global level methods
func Debug(message string, fields Fields) {
	if fields == nil {
		fields = Fields{}
	}
	defaultLogger.log(DEBUG, message, fields)
}

func Info(message string, fields Fields) {
	if fields == nil {
		fields = Fields{}
	}
	defaultLogger.log(INFO, message, fields)
}

func Warning(message string, fields Fields) {
	if fields == nil {
		fields = Fields{}
	}
	defaultLogger.log(WARNING, message, fields)
}

func Error(message string, fields Fields) {
	if fields == nil {
		fields = Fields{}
	}
	defaultLogger.log(ERROR, message, fields)
}

// Context-aware logging
func DebugCtx(ctx context.Context, message string, fields Fields) {
	if fields == nil {
		fields = Fields{}
	}
	addContextInfo(fields, ctx)
	defaultLogger.log(DEBUG, message, fields)
}

func InfoCtx(ctx context.Context, message string, fields Fields) {
	if fields == nil {
		fields = Fields{}
	}
	addContextInfo(fields, ctx)
	defaultLogger.log(INFO, message, fields)
}

func WarningCtx(ctx context.Context, message string, fields Fields) {
	if fields == nil {
		fields = Fields{}
	}
	addContextInfo(fields, ctx)
	defaultLogger.log(WARNING, message, fields)
}

func ErrorCtx(ctx context.Context, message string, fields Fields) {
	if fields == nil {
		fields = Fields{}
	}
	addContextInfo(fields, ctx)
	defaultLogger.log(ERROR, message, fields)
}

func addContextInfo(fields Fields, ctx context.Context) {
	if deadline, ok := ctx.Deadline(); ok {
		fields["deadline"] = deadline
	}
}
