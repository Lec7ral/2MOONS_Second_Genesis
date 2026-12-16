package db

import (
	"context"
	"fmt"
	"os"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Connect establece un pool de conexiones con la base de datos PostgreSQL.
func Connect(ctx context.Context, cfg config.Config) (*pgxpool.Pool, error) {
	fmt.Println("\nIniciando conexión con PostgreSQL...")

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "No se pudo crear el pool de conexiones: %v\n", err)
		return nil, err
	}

	// Ping para verificar la conexión
	if err := pool.Ping(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "No se pudo hacer ping a la base de datos: %v\n", err)
		pool.Close()
		return nil, err
	}

	fmt.Println("Pool de conexiones a PostgreSQL establecido exitosamente.")
	return pool, nil
}
