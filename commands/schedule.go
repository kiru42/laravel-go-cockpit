package commands

import (
	"context"

	"go.laravel.com/schedule"
)

// Schedule: the scheduler counts in UTC; 21:00 in Paris is 20:00 UTC in winter, 19:00 in summer.
func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("notify:recap").TwiceDaily(19, 20).When(AtParis(21))
}
