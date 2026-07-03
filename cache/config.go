package cache

import (
	"context"
	"time"

	"github.com/SINAU-Team/sinau/libs/config"
	"github.com/redis/go-redis/v9"
)

type Implement struct {
	rdb *redis.Client
}

func NewCache(cfg *config.Config) (*Implement, error) {
	cfgRedis := cfg.Redis
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfgRedis.Host,
		Password: cfgRedis.Password,
		DB:       cfgRedis.DB,
		Username: cfgRedis.Username,
	})

	var err error
	for i := 0; i < 3; i++ {
		_, err = rdb.Ping(context.Background()).Result()
		if err == nil {
			break
		}
		time.Sleep(time.Second * 2)
	}

	if err != nil {
		return nil, err
	}

	return &Implement{
		rdb: rdb,
	}, nil
}

func (c *Implement) RDB() *redis.Client {
	return c.rdb
}
