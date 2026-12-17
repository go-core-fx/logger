package logger

import (
	"context"

	"go.uber.org/fx"
	"go.uber.org/zap"
)

// Module provides the application logger. Optional Options adjust the zap
// config after the defaults (production, or development when DEBUG is set)
// are assembled.
//
// The closure around New is required: dig resolves variadic constructors
// with zero arguments, so fx.Provide(New) would silently drop the options.
func Module(opts ...Options) fx.Option {
	return fx.Module(
		"logger",
		fx.Provide(func() (*zap.Logger, error) {
			return New(opts...)
		}),
		fx.Invoke(func(lc fx.Lifecycle, logger *zap.Logger) {
			lc.Append(fx.Hook{
				OnStart: func(_ context.Context) error { return nil },
				OnStop: func(_ context.Context) error {
					_ = logger.Sync()
					return nil
				},
			})
		}),
	)
}
