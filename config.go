package logger

import "go.uber.org/zap"

// Options customizes the default zap configuration assembled by New.
type Options struct {
	configure func(*zap.Config)
}

// WithZapConfig applies changes after the default config is assembled
// (production, or development when DEBUG is set), so the callback can
// override any field, including level, encoding and output paths.
func (o *Options) WithZapConfig(configure func(*zap.Config)) *Options {
	o.configure = configure
	return o
}
