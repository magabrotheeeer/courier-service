package logger

import (
	"log"

	"go.uber.org/zap"
)

func Init() *zap.Logger {
	logger, err := zap.NewProduction()
	if err != nil {
		log.Fatal("Failed to create logger: ", err)
	}
	zap.ReplaceGlobals(logger)
	return logger
}
