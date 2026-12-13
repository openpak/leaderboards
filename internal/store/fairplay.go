package store

import (
	"context"
	"time"

	"github.com/openpak/leaderboards/internal/fairplay"
)

// Replace the read-side exclusions atomically. An outage retains the previous
// snapshot until its original expiry. Restoring a player never rewrites scores.
func (s *Store) WatchFairPlay(ctx context.Context) {
	if !fairplay.Enabled() {
		return
	}
	tick := time.NewTicker(30 * time.Second)
	defer tick.Stop()
	for {
		if out, ok := fairplay.Check(ctx, fairplay.Request{Op: "excluded"}); ok {
			c, cancel := context.WithTimeout(ctx, 5*time.Second)
			tx, err := s.DB.Begin(c)
			if err == nil {
				_, err = tx.Exec(c, "DELETE FROM fairplay_exclusions")
				for _, row := range out.Cases {
					if err != nil {
						break
					}
					_, err = tx.Exec(c, `INSERT INTO fairplay_exclusions VALUES ($1,$2) ON CONFLICT(account) DO UPDATE SET expires=greatest(fairplay_exclusions.expires,excluded.expires)`, row.Account, row.Until)
				}
				if err == nil {
					err = tx.Commit(c)
				}
				if err != nil {
					tx.Rollback(c)
				}
			}
			cancel()
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}
