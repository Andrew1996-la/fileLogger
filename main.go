package main

import (
	"files/logger"
)

func main() {
	fileLogger := logger.NewFileLogger("data", "logStarted")
	fileLogger.SetLog()
}
