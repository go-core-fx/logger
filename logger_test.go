package logger_test

import (
	"testing"

	"github.com/go-core-fx/logger"
	"go.uber.org/fx"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func TestNewWithoutOptions(t *testing.T) {
	t.Setenv("DEBUG", "")

	l, err := logger.New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if !l.Core().Enabled(zapcore.InfoLevel) {
		t.Error("default production logger should enable Info level")
	}
}

func TestNewWithZapConfigOption(t *testing.T) {
	t.Setenv("DEBUG", "")

	opts := logger.Options{}
	opts.WithZapConfig(func(cfg *zap.Config) {
		cfg.Level = zap.NewAtomicLevelAt(zapcore.WarnLevel)
	})

	l, err := logger.New(opts)
	if err != nil {
		t.Fatalf("New(opts) error = %v", err)
	}
	if l.Core().Enabled(zapcore.InfoLevel) {
		t.Error("Info level should be disabled after WithZapConfig raises the level")
	}
	if !l.Core().Enabled(zapcore.WarnLevel) {
		t.Error("Warn level should be enabled after WithZapConfig raises the level")
	}
}

func TestModuleWithZapConfigOption(t *testing.T) {
	t.Setenv("DEBUG", "")

	opts := logger.Options{}
	opts.WithZapConfig(func(cfg *zap.Config) {
		cfg.Level = zap.NewAtomicLevelAt(zapcore.ErrorLevel)
	})

	var l *zap.Logger
	app := fx.New(
		logger.Module(opts),
		fx.Populate(&l),
		fx.NopLogger,
	)
	if err := app.Err(); err != nil {
		t.Fatalf("fx.New() error = %v", err)
	}

	if l.Core().Enabled(zapcore.WarnLevel) {
		t.Error("Warn level should be disabled after WithZapConfig raises the level to Error")
	}
	if !l.Core().Enabled(zapcore.ErrorLevel) {
		t.Error("Error level should be enabled after WithZapConfig raises the level to Error")
	}
}
