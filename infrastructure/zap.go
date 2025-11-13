package infrastructure

import (
	infrastructureconfiguration "E-CustomerAndProfile-Service/infrastructure/configuration"
	"fmt"
	"os"
	"strings"

	gelf "github.com/snovichkov/zap-gelf"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var ZAPLOGGER *zap.Logger

func InitializeZap() {

	var host string
	var err error
	var coreAll zapcore.Core

	if host, err = os.Hostname(); err != nil {
		panic(err)
	}

	// if core, err = gelf.NewCore(
	// 	gelf.Addr(infrastructureconfiguration.GelfAddr),
	// 	gelf.Host(host),
	// ); err != nil {
	// 	panic(err)
	// }

	config := zap.NewProductionEncoderConfig()
	config.EncodeTime = zapcore.ISO8601TimeEncoder
	consoleEncoder := zapcore.NewConsoleEncoder(config)
	defaultLogLevel := zapcore.DebugLevel
	coreAll = zapcore.NewTee(
		zapcore.NewCore(consoleEncoder, zapcore.AddSync(os.Stdout), defaultLogLevel),
	)

	if strings.Contains(infrastructureconfiguration.LoggingTool, "STDOUT") && strings.Contains(infrastructureconfiguration.LoggingTool, "GRAYLOG") {
		coreGraylog, err := gelf.NewCore(
			gelf.Addr(infrastructureconfiguration.GelfAddr),
			gelf.Host(host),
		)

		if err != nil {
			panic(err)
		} else {
			coreAll = zapcore.NewTee(
				zapcore.NewCore(consoleEncoder, zapcore.AddSync(os.Stdout), defaultLogLevel),
				coreGraylog,
			)
		}
	}

	var zapLogger = zap.New(
		coreAll,
		zap.AddCaller(),
		zap.AddStacktrace(zap.LevelEnablerFunc(func(l zapcore.Level) bool {
			return coreAll.Enabled(l)
		})),
	)
	//zapLogger, err := zap.NewProduction(zap.AddCaller(), zap.AddCallerSkip(1))
	ZAPLOGGER = zapLogger

	if err != nil {
		fmt.Println("=== Load Logger Zap ===")
		fmt.Println("error InitializeZap() : ", err)
		fmt.Println("=== End Load Logger Zap ===")
	} else {
		fmt.Println("=== Load Logger Zap ===")
		fmt.Printf("Zap Logger Is Ready : %+v\n", ZAPLOGGER)
		fmt.Println("=== End Load Logger Zap ===")
	}
}
