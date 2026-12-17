package logger

import (
	"fmt"
	"os"
	"strconv"

	"go.uber.org/zap"
)

func New(opts ...Options) (*zap.Logger, error) {
	isDebug, _ := strconv.ParseBool(os.Getenv("DEBUG"))

	logConfig := zap.NewProductionConfig()
	if isDebug {
		logConfig = zap.NewDevelopmentConfig()
	}

	for _, opt := range opts {
		if opt.configure != nil {
			opt.configure(&logConfig)
		}
	}

	l, err := logConfig.Build()
	if err != nil {
		return nil, fmt.Errorf("failed to create logger: %w", err)
	}

	return l, nil
}
