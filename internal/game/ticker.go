package game

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/economy"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/models"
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
		metal_proc_tech, crystal_proc_tech, deuterium_proc_tech
		FROM users WHERE id = ANY($1) AND main_planet_id IS NOT NULL`, userIDs)
	if err != nil {
		log.Printf("Ticker: error al consultar usuarios: %v", err)
		return
	}
	for rows.Next() {
		var id int64
		var u onlineUser
		if err := rows.Scan(&id, &u.planetID, &u.tech.Energy, &u.tech.Metal, &u.tech.Crystal, &u.tech.Deuterium); err != nil {
			log.Printf("Ticker: error al escanear usuario: %v", err)
			continue
		}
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

	// 3. Recalcular, guardar y notificar.
	for i := range planets {
		planet := &planets[i]
		u := users[planet.UserID]
		UpdatePlanetResources(planet, u.tech)

		if _, err := dbpool.Exec(ctx, planetEconomyUpdate, planetEconomyArgs(planet)...); err != nil {
			log.Printf("Ticker: error al guardar planeta %d: %v", planet.ID, err)
			continue
		}

		message, err := json.Marshal(WebSocketMessage{
			Type: "resource_update",
			Payload: map[string]interface{}{
				"planet_id":         planet.ID,
				"metal":             planet.Metal,
				"crystal":           planet.Crystal,
				"deuterium":         planet.Deuterium,
				"metal_max":         planet.MetalMax,
				"crystal_max":       planet.CrystalMax,
				"deuterium_max":     planet.DeuteriumMax,
				"metal_perhour":     planet.MetalPerHour,
				"crystal_perhour":   planet.CrystalPerHour,
				"deuterium_perhour": planet.DeuteriumPerHour,
				"energy":            planet.Energy,
				"energy_used":       planet.EnergyUsed,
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
