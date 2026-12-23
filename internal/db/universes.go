package db

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Universe describe un universo independiente con su propia base de datos.
type Universe struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	DBURL  string `json:"-"`
	Active bool   `json:"active"`
}

var (
	uniMu      sync.RWMutex
	universeDB = map[int]*pgxpool.Pool{}
)

// EnsureUniverses siembra el universo 1 con la BD principal lee el registro.
func EnsureUniverses(ctx context.Context, primaryPool *pgxpool.Pool, primaryURL string) ([]Universe, error) {
	if _, err := primaryPool.Exec(ctx, `INSERT INTO universes (id, name, db_url)
		VALUES (1, 'Universo 1', $1) ON CONFLICT (id) DO NOTHING`, primaryURL); err != nil {
		return nil, err
	}
	rows, err := primaryPool.Query(ctx, `SELECT id, name, db_url, active FROM universes WHERE active = TRUE ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []Universe{}
	for rows.Next() {
		var u Universe
		if err := rows.Scan(&u.ID, &u.Name, &u.DBURL, &u.Active); err != nil {
			return nil, err
		}
		list = append(list, u)
	}
	return list, rows.Err()
}

// OpenUniverses abre un pool por universo activo y devuelve los registrados.
func OpenUniverses(ctx context.Context, primaryPool *pgxpool.Pool, primaryURL string) ([]Universe, error) {
	list, err := EnsureUniverses(ctx, primaryPool, primaryURL)
	if err != nil {
		return nil, err
	}
	uniMu.Lock()
	defer uniMu.Unlock()
	for _, u := range list {
		if _, ok := universeDB[u.ID]; ok {
			continue
		}
		url := u.DBURL
		if u.ID == 1 {
			url = primaryURL
		}
		p, err := pgxpool.New(ctx, url)
		if err != nil {
			return nil, fmt.Errorf("universo %d: %w", u.ID, err)
		}
		universeDB[u.ID] = p
	}
	return list, nil
}

// Pool devuelve el pool aislado del universo indicado (o nil si no existe).
func Pool(id int) *pgxpool.Pool {
	uniMu.RLock()
	defer uniMu.RUnlock()
	return universeDB[id]
}

// DatabaseName extrae el nombre de BD de una URL postgres para crear universos.
func DatabaseName(url string) string {
	parts := strings.Split(url, "/")
	if len(parts) == 0 {
		return ""
	}
	return strings.Split(parts[len(parts)-1], "?")[0]
}
