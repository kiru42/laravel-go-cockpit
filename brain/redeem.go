package brain

import (
	"context"
	"errors"
	"fmt"
	"path"
	"strings"

	"go.laravel.com/date"
)

// ErrNotEnoughPoints: the balance is lower than the reward's price.
var ErrNotEnoughPoints = errors.New("brain: not enough points")

const pointsLogHeader = "# Points Log\n\nPoints spent on the items of reward lists (`rewards: true`) from the cockpit's « Récompenses » view, one line per redemption, newest last: `- YYYY-MM-DD · -N · <list> · <item>`. Points are earned from the brain itself (done todos, routine check-ins, focus blocks) and never written here; a hand-written `+N` line is a bonus.\n\n"

// Redemption is what « Échanger » did.
type Redemption struct {
	Commit
	Text  string
	Price int
}

// Redeem buys item n of a reward list with points: the item ticked and a `-N` Points Log line, one commit
// (one « Annuler » gives both back). Refused when the balance is lower than its price, for a Karma tier, an item
// already ticked or without a price.
func (b *Brain) Redeem(ctx context.Context, file string, n int, item string, today date.Date) (Redemption, error) {
	if path.Dir(file) != ListsDir || !strings.HasSuffix(file, ".md") || file == PointsLog {
		return Redemption{}, ErrInvalid
	}
	var r Redemption
	c, err := b.Apply(ctx, func(tx *Tx) (Change, error) {
		src, err := tx.Read(file)
		if err != nil {
			return Change{}, err
		}
		list := parseList(file, src)
		if !list.Rewards {
			return Change{}, ErrBadInput
		}
		if n < 0 || n >= len(list.Items) || list.Items[n].Text != item {
			return Change{}, ErrStale
		}
		it := list.Items[n]
		if it.Karma != nil || it.Done || it.Price == nil || *it.Price <= 0 {
			return Change{}, ErrBadInput
		}
		w, err := b.Wallet(today)
		if err != nil {
			return Change{}, err
		}
		if w.Balance < *it.Price {
			return Change{}, ErrNotEnoughPoints
		}
		tick, err := changeList(tx, file, ListOp{Action: "toggle", N: n, Item: item}, today)
		if err != nil {
			return Change{}, err
		}
		log, err := tx.Read(PointsLog)
		if err != nil {
			return Change{}, err
		}
		if !tx.Exists(PointsLog) {
			log = pointsLogHeader
		}
		if log != "" && !strings.HasSuffix(log, "\n") {
			log += "\n"
		}
		log += fmt.Sprintf("- %s · -%d · %s · %s\n", today, *it.Price, list.Name, it.Text)
		if err := tx.Write(PointsLog, log); err != nil {
			return Change{}, err
		}
		r.Text, r.Price = it.Text, *it.Price
		return Change{Files: append(tick.Files, PointsLog), Project: "lists", Action: "redeem",
			Summary: fmt.Sprintf("%s (-%d pts)", it.Text, *it.Price)}, nil
	})
	r.Commit = c
	return r, err
}
