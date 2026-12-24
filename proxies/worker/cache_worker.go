package worker

import (
	"context"
	"log"
	"time"
)

type ExpiredCleaner interface {
	DeleteExpired() int
}

func StartCacheCleanup(ctx context.Context, cleaner ExpiredCleaner, interval time.Duration) {
	ticker := time.NewTicker(interval)

	go func() {
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				if deleted := cleaner.DeleteExpired(); deleted > 0 {
					log.Printf("Cache cleanup: removed %d expired entries", deleted)
				}
			case <-ctx.Done():
				return
			}
		}
	}()
}