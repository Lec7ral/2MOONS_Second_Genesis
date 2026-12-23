package game

import (
	"net/http"
	"runtime"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var adminServerStartedAt = time.Now().UTC()

// AdminMetricsHandler devuelve telemetría agregada del universo y del proceso Go
// para la consola de administración. Nunca expone credenciales ni password_hash.
func AdminMetricsHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		var (
			totalUsers, npcUsers, onlineUsers, bannedUsers int64
			totalDM, totalAlloys                           float64
			researchQueues                                 int64
		)
		if err := dbpool.QueryRow(ctx, `SELECT
			COUNT(*),
			COUNT(*) FILTER (WHERE username = 'Renegados'),
			COUNT(*) FILTER (WHERE last_login >= NOW() - INTERVAL '15 minutes' AND username <> 'Renegados'),
			COUNT(*) FILTER (WHERE banned = TRUE),
			COALESCE(SUM(darkmatter), 0),
			COALESCE(SUM(alloys), 0),
			COUNT(*) FILTER (WHERE research_queue IS NOT NULL AND research_queue <> '' AND research_queue <> 'null')
			FROM users`).Scan(
			&totalUsers, &npcUsers, &onlineUsers, &bannedUsers,
			&totalDM, &totalAlloys, &researchQueues,
		); err != nil {
			http.Error(w, "Error al consultar métricas de usuarios", http.StatusInternalServerError)
			return
		}

		var (
			planetCount, moonCount                                int64
			totalMetal, totalCrystal, totalDeut                   float64
			metalPerHour, crystalPerHour, deutPerHour             float64
			debrisMetal, debrisCrystal                            float64
			buildingQueues, shipyardQueues                        int64
		)
		if err := dbpool.QueryRow(ctx, `SELECT
			COUNT(*) FILTER (WHERE is_moon = FALSE),
			COUNT(*) FILTER (WHERE is_moon = TRUE),
			COALESCE(SUM(metal), 0),
			COALESCE(SUM(crystal), 0),
			COALESCE(SUM(deuterium), 0),
			COALESCE(SUM(metal_perhour), 0),
			COALESCE(SUM(crystal_perhour), 0),
			COALESCE(SUM(deuterium_perhour), 0),
			COALESCE(SUM(debris_metal), 0),
			COALESCE(SUM(debris_crystal), 0),
			COUNT(*) FILTER (WHERE building_queue IS NOT NULL AND building_queue <> '' AND building_queue <> '[]' AND building_queue <> 'null'),
			COUNT(*) FILTER (WHERE hangar_queue IS NOT NULL AND hangar_queue <> '' AND hangar_queue <> '[]' AND hangar_queue <> 'null')
			FROM planets`).Scan(
			&planetCount, &moonCount,
			&totalMetal, &totalCrystal, &totalDeut,
			&metalPerHour, &crystalPerHour, &deutPerHour,
			&debrisMetal, &debrisCrystal,
			&buildingQueues, &shipyardQueues,
		); err != nil {
			http.Error(w, "Error al consultar métricas de planetas", http.StatusInternalServerError)
			return
		}

		var totalShips, totalDefenses int64
		_ = dbpool.QueryRow(ctx, `SELECT COALESCE(SUM(floor(v::double precision)::bigint), 0)
			FROM planets, jsonb_each_text(ships) AS e(k, v)
			WHERE v ~ '^[0-9]+(\.[0-9]+)?$'`).Scan(&totalShips)
		_ = dbpool.QueryRow(ctx, `SELECT COALESCE(SUM(floor(v::double precision)::bigint), 0)
			FROM planets, jsonb_each_text(defenses) AS e(k, v)
			WHERE v ~ '^[0-9]+(\.[0-9]+)?$'`).Scan(&totalDefenses)

		var allianceCount, messageCount, reportCount, battleHallCount, chatCount, openTickets, pendingEvents int64
		_ = dbpool.QueryRow(ctx, `SELECT COUNT(*) FROM alliances`).Scan(&allianceCount)
		_ = dbpool.QueryRow(ctx, `SELECT COUNT(*) FROM messages`).Scan(&messageCount)
		_ = dbpool.QueryRow(ctx, `SELECT COUNT(*) FROM reports`).Scan(&reportCount)
		_ = dbpool.QueryRow(ctx, `SELECT COUNT(*) FROM battle_hall`).Scan(&battleHallCount)
		_ = dbpool.QueryRow(ctx, `SELECT COUNT(*) FROM chat_messages`).Scan(&chatCount)
		_ = dbpool.QueryRow(ctx, `SELECT COUNT(*) FROM tickets WHERE status = 'open'`).Scan(&openTickets)
		_ = dbpool.QueryRow(ctx, `SELECT COUNT(*) FROM events WHERE processed_at IS NULL`).Scan(&pendingEvents)

		// Flotas activas por misión
		var activeFleets int64
		missionCounts := map[int]int64{}
		fleetRows, err := dbpool.Query(ctx, `SELECT mission, COUNT(*) FROM fleets WHERE status <> 'done' GROUP BY mission`)
		if err == nil {
			for fleetRows.Next() {
				var mission int
				var count int64
				if scanErr := fleetRows.Scan(&mission, &count); scanErr == nil {
					missionCounts[mission] = count
					activeFleets += count
				}
			}
			fleetRows.Close()
		}

		// Población por galaxia (1-9)
		galaxyPop := make([]map[string]int64, 0, 9)
		galMap := map[int64][2]int64{}
		galRows, err := dbpool.Query(ctx, `SELECT galaxy,
			COUNT(*) FILTER (WHERE is_moon = FALSE),
			COUNT(*) FILTER (WHERE is_moon = TRUE)
			FROM planets WHERE galaxy BETWEEN 1 AND 9 GROUP BY galaxy ORDER BY galaxy`)
		if err == nil {
			for galRows.Next() {
				var g, pCnt, mCnt int64
				if scanErr := galRows.Scan(&g, &pCnt, &mCnt); scanErr == nil {
					galMap[g] = [2]int64{pCnt, mCnt}
				}
			}
			galRows.Close()
		}
		for g := int64(1); g <= 9; g++ {
			pair := galMap[g]
			galaxyPop = append(galaxyPop, map[string]int64{
				"galaxy":  g,
				"planets": pair[0],
				"moons":   pair[1],
			})
		}

		var mem runtime.MemStats
		runtime.ReadMemStats(&mem)

		writeJSON(w, http.StatusOK, map[string]any{
			"system": map[string]any{
				"started_at":     adminServerStartedAt,
				"uptime_seconds": int64(time.Since(adminServerStartedAt).Seconds()),
				"go_version":     runtime.Version(),
				"goroutines":     runtime.NumGoroutine(),
				"heap_alloc_mb":  float64(mem.HeapAlloc) / (1024 * 1024),
				"sys_mem_mb":     float64(mem.Sys) / (1024 * 1024),
			},
			"users": map[string]any{
				"total":  totalUsers,
				"humans": totalUsers - npcUsers,
				"npcs":   npcUsers,
				"online": onlineUsers,
				"banned": bannedUsers,
			},
			"world": map[string]any{
				"planets":        planetCount,
				"moons":          moonCount,
				"alliances":      allianceCount,
				"debris_metal":   debrisMetal,
				"debris_crystal": debrisCrystal,
				"ships_total":    totalShips,
				"defenses_total": totalDefenses,
				"galaxies":       galaxyPop,
			},
			"fleets": map[string]any{
				"active":      activeFleets,
				"by_mission":  missionCounts,
			},
			"queues": map[string]any{
				"buildings":      buildingQueues,
				"research":       researchQueues,
				"shipyard":       shipyardQueues,
				"pending_events": pendingEvents,
			},
			"economy": map[string]any{
				"metal":              totalMetal,
				"crystal":            totalCrystal,
				"deuterium":          totalDeut,
				"darkmatter":         totalDM,
				"alloys":             totalAlloys,
				"metal_per_hour":     metalPerHour,
				"crystal_per_hour":   crystalPerHour,
				"deuterium_per_hour": deutPerHour,
			},
			"social": map[string]any{
				"messages":       messageCount,
				"reports":        reportCount,
				"battle_hall":    battleHallCount,
				"chat_messages":  chatCount,
				"open_tickets":   openTickets,
			},
		})
	}
}
