package game

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/economy"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/models"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/officier"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/ws"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type WebSocketMessage struct {
	Type    string      `json:"type"`
	Payload interface{} `json:"payload"`
}

func StartResourceTicker(dbpool *pgxpool.Pool, hub *ws.Hub) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		tickResources(context.Background(), dbpool, hub)
	}
}

// onlineUser agrupa el planeta principal y las tecnologías de un usuario conectado.
type onlineUser struct {
	planetID int64
	tech     economy.Techs
}

// tickResources actualiza en lote los planetas de todos los usuarios conectados
// y les envía el resultado por WebSocket.
func tickResources(ctx context.Context, dbpool *pgxpool.Pool, hub *ws.Hub) {
	clients := hub.Snapshot()
	if len(clients) == 0 {
		return
	}

	userIDs := make([]int64, 0, len(clients))
	seen := make(map[int64]bool, len(clients))
	for _, client := range clients {
		if !seen[client.UserID] {
			seen[client.UserID] = true
			userIDs = append(userIDs, client.UserID)
		}
	}

	// 1. Una sola consulta para los datos de todos los usuarios conectados.
	users := make(map[int64]onlineUser, len(userIDs))
	rows, err := dbpool.Query(ctx, `SELECT id, main_planet_id, energy_tech,
		metal_proc_tech, crystal_proc_tech, deuterium_proc_tech, officers,
		talent_faction, talent_active_until
		FROM users WHERE id = ANY($1) AND main_planet_id IS NOT NULL`, userIDs)
	if err != nil {
		log.Printf("Ticker: error al consultar usuarios: %v", err)
		return
	}
	for rows.Next() {
		var id int64
		var u onlineUser
		var officersRaw string
		var faction *string
		var activeUntil *time.Time
		if err := rows.Scan(&id, &u.planetID, &u.tech.Energy, &u.tech.Metal, &u.tech.Crystal, &u.tech.Deuterium, &officersRaw, &faction, &activeUntil); err != nil {
			log.Printf("Ticker: error al escanear usuario: %v", err)
			continue
		}
		bonos := officier.Compute(parseOfficers(officersRaw))
		u.tech.ResourceBonus = bonos.ResourceBonus + talentResourceBonus(faction, activeUntil)
		u.tech.StorageBonus = bonos.StorageBonus
		users[id] = u
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		log.Printf("Ticker: error leyendo usuarios: %v", err)
		return
	}

	planetIDs := make([]int64, 0, len(users))
	for _, u := range users {
		planetIDs = append(planetIDs, u.planetID)
	}
	if len(planetIDs) == 0 {
		return
	}

	// 2. Una sola consulta para todos los planetas principales.
	rows, err = dbpool.Query(ctx, `SELECT `+models.PlanetColumns+` FROM planets WHERE id = ANY($1)`, planetIDs)
	if err != nil {
		log.Printf("Ticker: error al consultar planetas: %v", err)
		return
	}
	planets, err := pgx.CollectRows(rows, pgx.RowToStructByName[models.Planet])
	if err != nil {
		log.Printf("Ticker: error al procesar planetas: %v", err)
		return
	}

	// 3. Aplicar la producción como delta atómico condicionado a last_update:
	// nunca se sobrescriben recursos gastados por acciones concurrentes, y un
	// tick que pierde la carrera se recalcula en el siguiente.
	// ponytail: max_overflow = 1 (config por defecto del original); si se
	// configura > 1, ajustar los topes del CASE.
	mods := EconomyModifiers()
	now := time.Now()
	for i := range planets {
		planet := &planets[i]
		u := users[planet.UserID]
		seconds := now.Sub(planet.LastUpdate).Seconds()
		if seconds <= 0 {
			continue
		}
		rates := economy.Compute(PlanetLevels(planet), u.tech, planet.TempMax, mods)
		metalDelta := rates.MetalPerHour * seconds / 3600
		crystalDelta := rates.CrystalPerHour * seconds / 3600
		deuteriumDelta := rates.DeuteriumPerHour * seconds / 3600

		tag, err := dbpool.Exec(ctx, `UPDATE planets SET
			metal = CASE WHEN metal <= $4 THEN GREATEST(0, LEAST(metal + $1, $4)) ELSE metal END,
			crystal = CASE WHEN crystal <= $5 THEN GREATEST(0, LEAST(crystal + $2, $5)) ELSE crystal END,
			deuterium = CASE WHEN deuterium <= $6 THEN GREATEST(0, LEAST(deuterium + $3, $6)) ELSE deuterium END,
			energy = $7, energy_used = $8,
			metal_perhour = $9, crystal_perhour = $10, deuterium_perhour = $11,
			metal_max = $12, crystal_max = $13, deuterium_max = $14, last_update = $15
			WHERE id = $16 AND last_update = $17`,
			metalDelta, crystalDelta, deuteriumDelta,
			rates.MetalMax, rates.CrystalMax, rates.DeuteriumMax,
			rates.Energy, rates.EnergyUsed,
			rates.MetalPerHour, rates.CrystalPerHour, rates.DeuteriumPerHour,
			rates.MetalMax, rates.CrystalMax, rates.DeuteriumMax,
			now, planet.ID, planet.LastUpdate)
		if err != nil {
			log.Printf("Ticker: error al guardar planeta %d: %v", planet.ID, err)
			continue
		}
		if tag.RowsAffected() == 0 {
			continue // otro proceso actualizó el planeta; se recalculará en el próximo tick
		}

		projected := economy.Advance(economy.Resources{
			Metal: planet.Metal, Crystal: planet.Crystal, Deuterium: planet.Deuterium,
		}, rates, seconds, mods)
		message, err := json.Marshal(WebSocketMessage{
			Type: "resource_update",
			Payload: map[string]interface{}{
				"planet_id":         planet.ID,
				"metal":             projected.Metal,
				"crystal":           projected.Crystal,
				"deuterium":         projected.Deuterium,
				"metal_max":         rates.MetalMax,
				"crystal_max":       rates.CrystalMax,
				"deuterium_max":     rates.DeuteriumMax,
				"metal_perhour":     rates.MetalPerHour,
				"crystal_perhour":   rates.CrystalPerHour,
				"deuterium_perhour": rates.DeuteriumPerHour,
				"energy":            rates.Energy,
				"energy_used":       rates.EnergyUsed,
			},
		})
		if err != nil {
			log.Printf("Ticker: error al serializar mensaje del planeta %d: %v", planet.ID, err)
			continue
		}

		for _, client := range clients {
			if client.UserID != planet.UserID {
				continue
			}
			if err := client.Send(message); err != nil {
				log.Printf("Ticker: error al enviar a usuario %d (probablemente desconectado): %v", client.UserID, err)
			}
		}
	}
}
