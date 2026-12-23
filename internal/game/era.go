package game

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

// EraInfo describe la era galáctica actual del servidor (GDD 2.1).
type EraInfo struct {
	Enabled               bool   `json:"enabled"`
	Era                   int    `json:"era"`
	Name                  string `json:"name"`
	Day                   int    `json:"day"`
	DaysToNext            int    `json:"days_to_next"`
	NextUnlock            string `json:"next_unlock"`
	GlobalPoints          int64  `json:"global_points"`
	GlobalPointsThreshold int64  `json:"global_points_threshold"`
	MineCap               int    `json:"mine_cap"`
}

var eraNames = map[int]string{1: "Despertar", 2: "Conflicto", 3: "Supremacía"}

// EraFor calcula la era y el día del servidor a partir de la fecha de inicio.
func EraFor(start, now time.Time, era2Day, era3Day int, globalPoints, globalThreshold int64) (int, int) {
	day := int(now.Sub(start).Hours()/24) + 1
	if day < 1 {
		day = 1
	}
	if day >= era3Day {
		return 3, day
	}
	if day >= era2Day || (globalThreshold > 0 && globalPoints >= globalThreshold) {
		return 2, day
	}
	return 1, day
}

// eraAllowsElement indica si una nave/defensa está desbloqueada en la era dada.
func eraAllowsElement(era, elementID int) (bool, string) {
	if era >= 3 {
		return true, ""
	}
	if era == 2 {
		switch elementID {
		case 214, 216, 218, 411:
			return false, "disponible en la Era 3 (Supremacía)"
		}
		return true, ""
	}
	// Era 1: solo cargueros, colonizadores, recicladores, sondas, cazas y satélites.
	switch elementID {
	case 206, 207, 211, 213, 214, 215, 216, 217, 218, 219, 408, 409, 410, 411:
		return false, "disponible a partir de la Era 2 (Conflicto)"
	}
	return true, ""
}

// eraAllowsBuilding aplica el tope de minas de la Era 1.
func eraAllowsBuilding(era, elementID, targetLevel, mineCap int) (bool, string) {
	if era == 1 && mineCap > 0 && (elementID == 1 || elementID == 2 || elementID == 3) && targetLevel > mineCap {
		return false, "las minas están limitadas al nivel " + strconv.Itoa(mineCap) + " durante la Era 1"
	}
	return true, ""
}

func eraStartTime(s config.Settings) time.Time {
	if s.EraStart != "" {
		if t, err := time.Parse(time.RFC3339, s.EraStart); err == nil {
			return t
		}
	}
	return time.Now()
}

func globalPoints(ctx context.Context, dbpool *pgxpool.Pool) int64 {
	var points int64
	_ = dbpool.QueryRow(ctx, `SELECT
		(SELECT COUNT(*) FROM planets WHERE is_moon = FALSE) * 1000
		+ COALESCE((SELECT SUM(metal_mine+crystal_mine+deuterium_synthesizer+solar_plant+fusion_plant+
			robot_factory+nano_factory+hangar+metal_storage+crystal_storage+deuterium_storage+
			laboratory+terraformer+university+alliance_depot+missile_silo+moon_base+phalanx+jump_gate)
			FROM planets WHERE is_moon = FALSE), 0) * 100
		+ COALESCE((SELECT SUM(spy_tech+computer_tech+military_tech+defence_tech+shield_tech+energy_tech+
			hyperspace_tech+combustion_tech+impulse_motor_tech+hyperspace_motor_tech+laser_tech+ionic_tech+
			buster_tech+intergalactic_tech+expedition_tech+graviton_tech) FROM users), 0) * 150`).Scan(&points)
	return points * 1000 / int64(config.SettingsSnapshot().StatSettings)
}

func currentEra(ctx context.Context, dbpool *pgxpool.Pool) (int, int, config.Settings) {
	s := config.SettingsSnapshot()
	var gp int64
	if s.EraEnabled && s.EraGlobalPoints > 0 {
		gp = globalPoints(ctx, dbpool)
	}
	era, day := EraFor(eraStartTime(s), time.Now(), s.Era2Day, s.Era3Day, gp, int64(s.EraGlobalPoints))
	return era, day, s
}

// EraHandler devuelve el estado de la era galáctica actual.
func EraHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s := config.SettingsSnapshot()
		era, day, _ := currentEra(r.Context(), dbpool)
		info := EraInfo{
			Enabled:               s.EraEnabled,
			Era:                   era,
			Name:                  eraNames[era],
			Day:                   day,
			GlobalPointsThreshold: int64(s.EraGlobalPoints),
			MineCap:               s.EraMineCap,
		}
		if s.EraEnabled {
			info.GlobalPoints = globalPoints(r.Context(), dbpool)
		}
		switch era {
		case 1:
			info.DaysToNext = max(0, s.Era2Day-day)
			info.NextUnlock = "Naves de línea y escudos pesados"
		case 2:
			info.DaysToNext = max(0, s.Era3Day-day)
			info.NextUnlock = "Estrellas de la Muerte y megaestructuras"
		default:
			info.NextUnlock = "Sector Cero (endgame)"
		}
		writeJSON(w, http.StatusOK, info)
	}
}
