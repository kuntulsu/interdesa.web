package commands

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/schedule"
	"time"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	wib := time.FixedZone("WIB", 7*60*60)
	s.Command("billing:generate-monthly-invoices").DailyAt("17:05").When(func(ctx context.Context) (bool, error) {
		return date.Now(ctx).In(wib).Day() == 1, nil
	})
}
