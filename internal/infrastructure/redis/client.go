package redis

import (
	"context"
	"time"

	redisclient "github.com/redis/go-redis/v9"
)

func Open(ctx context.Context, redisURL string) (*redisclient.Client, error) {
	options, err := redisclient.ParseURL(redisURL)
	if err != nil {
		return nil, err
	}

	client := redisclient.NewClient(options)
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := client.Ping(pingCtx).Err(); err != nil {
		client.Close()
		return nil, err
	}
	return client, nil
}
