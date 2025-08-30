package logger

import (
	"log"
	"os"
)

// Logger levels
type Level int

const (
	DEBUG Level = iota
	INFO
	WARN
	ERROR
)

var (
	debugLogger *log.Logger
	infoLogger  *log.Logger
	warnLogger  *log.Logger
	errorLogger *log.Logger
	currentLevel Level = INFO
)

// Initialize sets up the logging system (Point 9)
func Initialize() {
	// Ensure all logs go to stderr to not interfere with MCP protocol on stdout
	debugLogger = log.New(os.Stderr, "[DEBUG] [youtube-transcript-mcp] ", log.LstdFlags)
	infoLogger = log.New(os.Stderr, "[INFO] [youtube-transcript-mcp] ", log.LstdFlags)
	warnLogger = log.New(os.Stderr, "[WARN] [youtube-transcript-mcp] ", log.LstdFlags)
	errorLogger = log.New(os.Stderr, "[ERROR] [youtube-transcript-mcp] ", log.LstdFlags)
	
	// Set log level based on environment variable
	if os.Getenv("LOG_LEVEL") == "DEBUG" {
		currentLevel = DEBUG
	}
}

// Debug logs debug messages
func Debug(v ...interface{}) {
	if currentLevel <= DEBUG {
		debugLogger.Println(v...)
	}
}

// Debugf logs formatted debug messages
func Debugf(format string, v ...interface{}) {
	if currentLevel <= DEBUG {
		debugLogger.Printf(format, v...)
	}
}

// Info logs info messages
func Info(v ...interface{}) {
	if currentLevel <= INFO {
		infoLogger.Println(v...)
	}
}

// Infof logs formatted info messages
func Infof(format string, v ...interface{}) {
	if currentLevel <= INFO {
		infoLogger.Printf(format, v...)
	}
}

// Warn logs warning messages
func Warn(v ...interface{}) {
	if currentLevel <= WARN {
		warnLogger.Println(v...)
	}
}

// Warnf logs formatted warning messages
func Warnf(format string, v ...interface{}) {
	if currentLevel <= WARN {
		warnLogger.Printf(format, v...)
	}
}

// Error logs error messages
func Error(v ...interface{}) {
	if currentLevel <= ERROR {
		errorLogger.Println(v...)
	}
}

// Errorf logs formatted error messages
func Errorf(format string, v ...interface{}) {
	if currentLevel <= ERROR {
		errorLogger.Printf(format, v...)
	}
}