package game

import (
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/auth"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/config"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/construction"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/models"
	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// traderRate devuelve cuántas unidades del recurso origen cuesta 1 del destino.
// Replica ShowTraderPage::$Charge del 2Moons original.
var traderRate = map[string]map[string]float64{
	"metal":     {"crystal": 2, "deuterium": 4},
	"crystal":   {"metal": 0.5, "deuterium": 2},
	"deuterium": {"metal": 0.25, "crystal": 0.5},
}

// TraderHandler permite intercambiar recursos pagando materia oscura
// (ShowTraderPage).
func TraderHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, _ := auth.GetUserIDFromContext(r.Context())
		planetID, err := strconv.ParseInt(mux.Vars(r)["id"], 10, 64)
		if err != nil {
			http.Error(w, "ID inválido", http.StatusBadRequest)
			return
		}
		var req struct {
			From   string  `json:"from"`
			To     string  `json:"to"`
			Amount float64 `json:"amount"` // cantidad que se recibe del recurso destino
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Cuerpo inválido", http.StatusBadRequest)
			return
		}
		rate, ok := traderRate[req.From][req.To]
		if !ok || req.From == req.To || req.Amount <= 0 || math.IsNaN(req.Amount) || math.IsInf(req.Amount, 0) || req.Amount > 1e12 {
			http.Error(w, "Intercambio inválido", http.StatusBadRequest)
			return
		}
		cost := math.Round(req.Amount * rate)
		dmCost := float64(config.SettingsSnapshot().DarkmatterCostTrader)

		tx, err := dbpool.Begin(r.Context())
		if err != nil {
			http.Error(w, "Error al iniciar la transacción", http.StatusInternalServerError)
			return
		}
		defer tx.Rollback(r.Context())

		userRows, err := tx.Query(r.Context(), `SELECT `+models.UserColumns+` FROM users WHERE id = $1 FOR UPDATE`, userID)
		if err != nil {
			http.Error(w, "Error al consultar el usuario", http.StatusInternalServerError)
			return
		}
		user, err := pgx.CollectOneRow(userRows, pgx.RowToStructByName[models.User])
		if err != nil {
			http.Error(w, "Usuario no encontrado", http.StatusNotFound)
			return
		}
		if user.DarkMatter < dmCost {
			http.Error(w, "Materia oscura insuficiente", http.StatusBadRequest)
			return
		}

		rows, err := tx.Query(r.Context(), `SELECT `+models.PlanetColumns+` FROM planets WHERE id = $1 FOR UPDATE`, planetID)
		if err != nil {
			http.Error(w, "Error al consultar el planeta", http.StatusInternalServerError)
			return
		}
		planet, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[models.Planet])
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "Planeta no encontrado", http.StatusNotFound)
			return
		}
		if err != nil {
			http.Error(w, "Error al consultar el planeta", http.StatusInternalServerError)
			return
		}
		if planet.UserID != userID {
			http.Error(w, "No tienes permiso sobre este planeta", http.StatusForbidden)
			return
		}
		UpdatePlanetResources(&planet, UserTechs(&user))

		// Aplicar el intercambio.
		switch req.From {
		case "metal":
			if planet.Metal < cost {
				http.Error(w, "Recursos insuficientes", http.StatusBadRequest)
				return
			}
			planet.Metal -= cost
		case "crystal":
			if planet.Crystal < cost {
				http.Error(w, "Recursos insuficientes", http.StatusBadRequest)
				return
			}
			planet.Crystal -= cost
		case "deuterium":
			if planet.Deuterium < cost {
				http.Error(w, "Recursos insuficientes", http.StatusBadRequest)
				return
			}
			planet.Deuterium -= cost
		}
		switch req.To {
		case "metal":
			planet.Metal += req.Amount
		case "crystal":
			planet.Crystal += req.Amount
		case "deuterium":
			planet.Deuterium += req.Amount
		}
		if _, err := tx.Exec(r.Context(), `UPDATE planets SET metal = $1, crystal = $2, deuterium = $3 WHERE id = $4`,
			planet.Metal, planet.Crystal, planet.Deuterium, planet.ID); err != nil {
			http.Error(w, "Error al guardar el planeta", http.StatusInternalServerError)
			return
		}
		if _, err := tx.Exec(r.Context(), `UPDATE users SET darkmatter = darkmatter - $1 WHERE id = $2`, dmCost, userID); err != nil {
			http.Error(w, "Error al cobrar la materia oscura", http.StatusInternalServerError)
			return
		}
		if err := tx.Commit(r.Context()); err != nil {
			http.Error(w, "Error al guardar el intercambio", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"from": req.From, "to": req.To, "received": req.Amount,
			"spent": cost, "darkmatter_cost": dmCost,
			"metal": planet.Metal, "crystal": planet.Crystal, "deuterium": planet.Deuterium,
		})
	}
}

// FleetDealerHandler vende naves o defensas por recursos con una comisión
// (ShowFleetDealerPage).
func FleetDealerHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, _ := auth.GetUserIDFromContext(r.Context())
		planetID, err := strconv.ParseInt(mux.Vars(r)["id"], 10, 64)
		if err != nil {
			http.Error(w, "ID inválido", http.StatusBadRequest)
			return
		}
		var req struct {
			ElementID int   `json:"element_id"`
			Count     int64 `json:"count"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Count <= 0 || req.Count > 1000000 {
			http.Error(w, "Cuerpo inválido", http.StatusBadRequest)
			return
		}
		settings := config.SettingsSnapshot()
		allowed := false
		for _, part := range strings.Split(settings.TradeAllowedShips, ",") {
			if id, err := strconv.Atoi(strings.TrimSpace(part)); err == nil && id == req.ElementID {
				allowed = true
				break
			}
		}
		element, ok := construction.Get(req.ElementID)
		if !allowed || !ok || (element.Kind != construction.Ship && element.Kind != construction.Defense) {
			http.Error(w, "Elemento no permitido para venta", http.StatusBadRequest)
			return
		}

		tx, err := dbpool.Begin(r.Context())
		if err != nil {
			http.Error(w, "Error al iniciar la transacción", http.StatusInternalServerError)
			return
		}
		defer tx.Rollback(r.Context())

		rows, err := tx.Query(r.Context(), `SELECT `+models.PlanetColumns+` FROM planets WHERE id = $1 FOR UPDATE`, planetID)
		if err != nil {
			http.Error(w, "Error al consultar el planeta", http.StatusInternalServerError)
			return
		}
		planet, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[models.Planet])
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "Planeta no encontrado", http.StatusNotFound)
			return
		}
		if err != nil {
			http.Error(w, "Error al consultar el planeta", http.StatusInternalServerError)
			return
		}
		if planet.UserID != userID {
			http.Error(w, "No tienes permiso sobre este planeta", http.StatusForbidden)
			return
		}

		var counts map[int]int64
		if element.Kind == construction.Ship {
			counts, err = ParseCounts(planet.Ships)
		} else {
			counts, err = ParseCounts(planet.Defenses)
		}
		if err != nil {
			http.Error(w, "Error al leer las unidades", http.StatusInternalServerError)
			return
		}
		if counts[req.ElementID] < req.Count {
			http.Error(w, "No tienes suficientes unidades", http.StatusBadRequest)
			return
		}
		counts[req.ElementID] -= req.Count
		encoded, err := EncodeCounts(counts)
		if err != nil {
			http.Error(w, "Error al guardar las unidades", http.StatusInternalServerError)
			return
		}
		charge := 1 - settings.TradeCharge/100
		refundMetal := float64(req.Count) * element.Cost.Metal * charge
		refundCrystal := float64(req.Count) * element.Cost.Crystal * charge
		refundDeuterium := float64(req.Count) * element.Cost.Deuterium * charge

		if element.Kind == construction.Ship {
			_, err = tx.Exec(r.Context(), `UPDATE planets SET ships = $1, metal = metal + $2,
				crystal = crystal + $3, deuterium = deuterium + $4 WHERE id = $5`,
				encoded, refundMetal, refundCrystal, refundDeuterium, planet.ID)
		} else {
			_, err = tx.Exec(r.Context(), `UPDATE planets SET defenses = $1, metal = metal + $2,
				crystal = crystal + $3, deuterium = deuterium + $4 WHERE id = $5`,
				encoded, refundMetal, refundCrystal, refundDeuterium, planet.ID)
		}
		if err != nil {
			http.Error(w, "Error al vender las unidades", http.StatusInternalServerError)
			return
		}
		if err := tx.Commit(r.Context()); err != nil {
			http.Error(w, "Error al guardar la venta", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"element_id": req.ElementID, "count": req.Count,
			"refund": map[string]float64{"metal": refundMetal, "crystal": refundCrystal, "deuterium": refundDeuterium},
		})
	}
}
