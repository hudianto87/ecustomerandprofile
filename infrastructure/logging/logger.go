package infrastructurelogging

import (
	infrastructureconfiguration "E-CustomerAndProfile-Service/infrastructure/configuration"
	"fmt"

	"go.uber.org/zap"
)

type Logger struct {
	logger *zap.Logger
}

func NewLogger(logger *zap.Logger) *Logger {
	return &Logger{logger}
}

func (l *Logger) Info(process string, correlationid string, step string, key string, val any) {
	l.logger.Info(infrastructureconfiguration.ModuleName+"."+process, zap.String("cid", correlationid), zap.String("step", step), zap.String("service", infrastructureconfiguration.ServiceName), zap.String(key, fmt.Sprint(val)))
}

func (l *Logger) Error(process string, correlationid string, step string, key string, val any) {
	l.logger.Error(infrastructureconfiguration.ModuleName+"."+process, zap.String("cid", correlationid), zap.String("step", step), zap.String("service", infrastructureconfiguration.ServiceName), zap.String(key, fmt.Sprint(val)))
}
