package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	Monitoring *Monitoring
}

func New(env *config.Env, app *laravel.App) Services {
	monitoring := newMonitoring(env)

	return Services{Monitoring: monitoring}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
