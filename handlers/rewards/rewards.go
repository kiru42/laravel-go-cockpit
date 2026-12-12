package rewards

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/brain"
	"app/services"
)

type tier struct {
	Text     string `json:"text"`
	Karma    int    `json:"karma"`
	Horizon  string `json:"horizon"`
	List     string `json:"list"`
	Unlocked bool   `json:"unlocked"`
}

// Index is « Récompenses »: the balance, Karma, the reward lists' items with their price, the Karma tiers.
func Index(r *web.Request) *web.Response {
	b := services.From(r).Brain
	today := brain.Today(date.Now(r))
	wallet, err := b.Wallet(today)
	if err != nil {
		return web.Fail(err)
	}
	all, err := b.Lists()
	if err != nil {
		return web.Fail(err)
	}
	lists, tiers := []brain.List{}, []tier{}
	for _, l := range all {
		if !l.Rewards {
			continue
		}
		var items []brain.ListItem
		for _, it := range l.Items {
			if it.Karma != nil {
				tiers = append(tiers, tier{Text: it.Text, Karma: *it.Karma, Horizon: it.Horizon, List: l.Name, Unlocked: it.Done})
			} else if !it.Done {
				items = append(items, it)
			}
		}
		if len(items) > 0 {
			l.Items = items
			lists = append(lists, l)
		}
	}
	return inertia.Render("Rewards/Index", inertia.Props{"wallet": wallet, "lists": lists, "tiers": tiers})
}
