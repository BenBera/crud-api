package redis

import (
	"context"
	"fmt"
	"log"
	"strconv"

	"github.com/redis/go-redis/v9"
	"github.com/benbera/crud-api/pkg/config"
)

func NewClient(cfg *config.Config) (*redis.Client, error) {
	db, _ := strconv.Atoi(cfg.RedisDB)
	
	rdb := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", cfg.RedisHost, cfg.RedisPort),
		Password: cfg.RedisPassword,
		DB:       db,
	})

	if err := rdb.Ping(context.Background()).Err(); err != nil {
		return nil, fmt.Errorf("error connecting to redis: %w", err)
	}

	log.Println("Successfully connected to Redis")
	return rdb, nil
}
