// Package utils provides shared helpers, including the leveled loggers.
package utils

import (
	"log"
	"os"
)

var (
	// Info is the logger for informational messages, written to stdout.
	Info = log.New(os.Stdout, "INFO:  ", log.Ldate|log.Ltime|log.Lshortfile)
	// Warn is the logger for warning messages, written to stdout.
	Warn = log.New(os.Stdout, "WARN:  ", log.Ldate|log.Ltime|log.Lshortfile)
	// Error is the logger for error messages, written to stderr.
	Error = log.New(os.Stderr, "ERROR: ", log.Ldate|log.Ltime|log.Lshortfile)
)
