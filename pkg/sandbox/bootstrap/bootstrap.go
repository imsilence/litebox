package bootstrap

import (
	"context"
)

type Bootstrap interface {
	RunUtil(context.Context) error
}

type bootstrap struct {
	config *Config
}

func NewBootstrap(config Config) Bootstrap {
	return &bootstrap{
		config: &config,
	}
}

func (r *bootstrap) RunUtil(ctx context.Context) error {
	return nil
}
