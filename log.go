package lprlib

import (
	"fmt"
	"log"
	"sync/atomic"
)

type Logger func(...any)

// The loggers may be replaced while daemon goroutines are logging, so they have to be accessed atomically.
var (
	debugLog atomic.Pointer[Logger]
	errorLog atomic.Pointer[Logger]
)

func init() {
	SetErrorLogger(log.Print)
}

// SetDebugLogger sets logger as debug logging function.
// A nil logger disables debug logging. It is safe for concurrent use.
func SetDebugLogger(logger Logger) {
	debugLog.Store(&logger)
}

// SetErrorLogger sets logger as error logging function.
// A nil logger disables error logging. It is safe for concurrent use.
func SetErrorLogger(logger Logger) {
	errorLog.Store(&logger)
}

func logDebug(v ...any) {
	if logger := debugLog.Load(); logger != nil && *logger != nil {
		(*logger)(v...)
	}
}

func logDebugf(format string, v ...any) {
	if logger := debugLog.Load(); logger != nil && *logger != nil {
		(*logger)(fmt.Sprintf(format, v...))
	}
}

func logError(v ...any) {
	if logger := errorLog.Load(); logger != nil && *logger != nil {
		(*logger)(v...)
	}
}

func logErrorf(format string, v ...any) {
	if logger := errorLog.Load(); logger != nil && *logger != nil {
		(*logger)(fmt.Sprintf(format, v...))
	}
}
