package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	redisclient "github.com/redis/go-redis/v9"
)

// TryAcquireLock attempts to acquire a lock for a lead race condition.
// Returns true if acquired, false otherwise.
func TryAcquireLock(ctx context.Context, client *redisclient.Client, leadID uuid.UUID, winner string) (bool, error) {
	key := fmt.Sprintf("lock:lead:%s", leadID.String())
	
	// NX = Only set the key if it does not already exist
	// EX = Set the specified expire time, in seconds
	acquired, err := client.SetNX(ctx, key, winner, 10*time.Second).Result()
	if err != nil {
		return false, err
	}
	
	return acquired, nil
}
