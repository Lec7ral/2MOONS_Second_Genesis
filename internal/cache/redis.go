package cache

import (
	"context"
	"fmt"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/config"
	"github.com/redis/go-redis/v9"
)

// Connect establece y verifica una conexión con el servidor Redis.
func Connect(ctx context.Context, cfg config.Config) (*redis.Client, error) {
	fmt.Println("Iniciando conexión con Redis...")

	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	})

	pong, err := rdb.Ping(ctx).Result()
	if err != nil {
		fmt.Printf("Error al conectar con Redis: %v\n", err)
		return nil, err
	}

	fmt.Printf("Conexión con Redis exitosa. Respuesta: %s\n", pong)
	return rdb, nil
}
