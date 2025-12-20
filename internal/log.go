package internal

import (
	"log"
	"os"
)

// ILogger is an interface for internal logging.
type ILogger interface {
	Printf(format string, v ...any)
}

// Logger is the internal logger used by otelx.
var Logger ILogger = log.New(os.Stderr, "otelx: ", log.LstdFlags)
