// Package redemptions is « Échanger »: buy a reward with points.
package redemptions

import (
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/brain"
	"app/handlers/writes"
	"app/services"
)

type StoreRedemption struct {
	File string `json:"file"`
	N    int    `json:"n"`
	Item string `json:"item"`
}

func (f *StoreRedemption) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.File, rule.Required, rule.Max(512)),
		rule.Field(&f.Item, rule.Required, rule.Max(400)),
	)
}

// Store ticks the reward and logs its price in the Points Log, one commit, with « Annuler ».
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreRedemption]()
	if err != nil {
		return web.Fail(err)
	}
	red, err := services.From(r).Brain.Redeem(r, form.File, form.N, form.Item, brain.Today(date.Now(r)))
	return writes.Done(r, red.Commit, err, fmt.Sprintf("Échangé : %s (-%d pts)", red.Text, red.Price))
}
