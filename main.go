package main

import (
	"files/ipLogCounter"
	"files/logger"
	"fmt"
)

func main() {
	fileLogger, err := logger.NewFileLogger("data", "logStarted")
	if err != nil {
		fmt.Println(err)
	}
	fileLogger.SetLog()

	ipLogStat, err := ipLogCounter.NewIpLogStat("access.log", "resultIP.txt")
	if err != nil {
		fmt.Println(err)
	}
	ipLogStat.WriteToFile()
}
