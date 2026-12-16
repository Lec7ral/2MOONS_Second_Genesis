package universe

import (
	"context"
	"fmt"
	"math/rand"

	"github.com/jackc/pgx/v5"
)

const (
	MaxGalaxy = 9
	MaxSystem = 400
	MaxPlanet = 15
)

// Querier es cualquier cosa capaz de ejecutar una consulta: *pgxpool.Pool o pgx.Tx.
type Querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// FindFreePosition busca una coordenada (galaxia, sistema, posición) libre.
func FindFreePosition(q Querier) (galaxy, system, position int, err error) {
	ctx := context.Background()

	for i := 0; i < 100; i++ {
		galaxy = rand.Intn(MaxGalaxy) + 1
		system = rand.Intn(MaxSystem) + 1
		position = rand.Intn(MaxPlanet) + 1

		var isOccupied bool
		err = q.QueryRow(ctx,
			`SELECT EXISTS(SELECT 1 FROM planets WHERE galaxy = $1 AND system = $2 AND position = $3)`,
			galaxy, system, position).Scan(&isOccupied)
		if err != nil {
			return 0, 0, 0, fmt.Errorf("error al verificar la posición del planeta: %w", err)
		}

		if !isOccupied {
			return galaxy, system, position, nil
		}
	}

	return 0, 0, 0, fmt.Errorf("no se pudo encontrar una posición libre después de 100 intentos")
}
