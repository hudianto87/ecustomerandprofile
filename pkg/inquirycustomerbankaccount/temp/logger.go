package v2inquirycustomerbankaccounttemp

import (
	"fmt"
	"time"
)

type ConsoleLogger struct{}

func NewConsoleLogger() *ConsoleLogger {
	return &ConsoleLogger{}
}

func (l *ConsoleLogger) Info(process string, correlationid string, step string, key string, val any) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	fmt.Printf("[INFO] [%s] Process: %s, CorrelationID: %s, Step: %s, %s: %v\n",
		timestamp, process, correlationid, step, key, val)
}

func (l *ConsoleLogger) Error(process string, correlationid string, step string, key string, val any) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	fmt.Printf("[ERROR] [%s] Process: %s, CorrelationID: %s, Step: %s, %s: %v\n",
		timestamp, process, correlationid, step, key, val)
}
