package utils

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

var Ctx = context.Background()
var Redis = redis.NewClient(&redis.Options{
	Addr:     "localhost:6379",
	Password: "",
	DB:       0,
})

// Increment Login Attempts Atomically
var loginAttemptScript = redis.NewScript(`
	local attempts = redis.call("INCR", KEYS[1])

	if attempts == 1 then
		redis.call("EXPIRE", KEYS[1], ARGV[1])
	end

	return attempts
`)

func IncrementLoginAttempts(
	ctx context.Context,
	key string,
	expiration time.Duration,
) (int64, error) {

	return loginAttemptScript.Run(
		ctx,
		Redis,
		[]string{key},
		int64(expiration.Seconds()),
	).Int64()
}
