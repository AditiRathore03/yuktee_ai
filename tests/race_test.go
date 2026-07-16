package tests

import (
	"context"
	"testing"
	"time"

	"yuktee-lead-engine/redis"

	"github.com/google/uuid"
	redisclient "github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setupRedis creates a test redis client.
// Requires a local redis instance running on port 6379.
func setupRedis(t *testing.T) *redisclient.Client {
	client := redisclient.NewClient(&redisclient.Options{
		Addr: "localhost:6379",
	})
	
	err := client.Ping(context.Background()).Err()
	if err != nil {
		t.Skipf("Skipping redis tests, redis not available: %v", err)
	}
	return client
}

func TestRaceCondition_LockContention(t *testing.T) {
	client := setupRedis(t)
	defer client.Close()

	ctx := context.Background()
	leadID := uuid.New()
	
	// Ensure key is clean
	client.Del(ctx, "lock:lead:"+leadID.String())

	// Channel to collect results
	results := make(chan string, 2)

	// Simulate voice goroutine
	go func() {
		acquired, _ := redis.TryAcquireLock(ctx, client, leadID, "voice")
		if acquired {
			results <- "voice_won"
		} else {
			results <- "voice_lost"
		}
	}()

	// Simulate whatsapp goroutine
	go func() {
		acquired, _ := redis.TryAcquireLock(ctx, client, leadID, "whatsapp")
		if acquired {
			results <- "whatsapp_won"
		} else {
			results <- "whatsapp_lost"
		}
	}()

	// Collect results
	var allResults []string
	for i := 0; i < 2; i++ {
		select {
		case res := <-results:
			allResults = append(allResults, res)
		case <-time.After(1 * time.Second):
			t.Fatal("Timeout waiting for goroutines")
		}
	}

	// We expect exactly one winner and one loser
	winners := 0
	losers := 0
	for _, res := range allResults {
		if res == "voice_won" || res == "whatsapp_won" {
			winners++
		}
		if res == "voice_lost" || res == "whatsapp_lost" {
			losers++
		}
	}

	assert.Equal(t, 1, winners, "Exactly one goroutine should acquire the lock")
	assert.Equal(t, 1, losers, "Exactly one goroutine should fail to acquire the lock")

	// Cleanup
	client.Del(ctx, "lock:lead:"+leadID.String())
}

func TestRaceCondition_LockExpiry(t *testing.T) {
	client := setupRedis(t)
	defer client.Close()

	ctx := context.Background()
	leadID := uuid.New()
	key := "lock:lead:" + leadID.String()

	// Ensure key is clean
	client.Del(ctx, key)

	// First acquire
	acquired1, err := redis.TryAcquireLock(ctx, client, leadID, "voice")
	require.NoError(t, err)
	assert.True(t, acquired1)

	// Manually expire the key for testing
	client.Expire(ctx, key, 1*time.Millisecond)
	time.Sleep(10 * time.Millisecond)

	// Second acquire should now succeed
	acquired2, err := redis.TryAcquireLock(ctx, client, leadID, "whatsapp")
	require.NoError(t, err)
	assert.True(t, acquired2)
	
	client.Del(ctx, key)
}
