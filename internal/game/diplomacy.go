package game

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/alliance"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/auth"
	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Niveles de pacto de la tabla diplo del original.
var diplomacyLevels = map[int]string{
	1: "Ala",
	2: "Alianza",
	3: "Pacto comercial",
	4: "Pacto de no agresión",
	5: "Guerra",
	6: "Alianza secreta",
}

func canManageDiplomacy(m membership) bool {
	return m.IsOwner || m.Permission.Has(alliance.PermissionDiplomacy)
}

// allianceDiplomacyBlocksAttack indica si existe un pacto pacífico aceptado entre dos alianzas.
func allianceDiplomacyBlocksAttack(ctx context.Context, q rowQuerier, a, b int64) (bool, error) {
	var exists bool
	err := q.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM alliance_diplomacy
		WHERE accept = TRUE AND level <> 5
		AND ((owner_1 = $1 AND owner_2 = $2) OR (owner_1 = $2 AND owner_2 = $1)))`, a, b).Scan(&exists)
	return exists, err
}

func diplomacyOwner(ctx context.Context, q rowQuerier, allianceID int64) (int64, error) {
	var ownerID int64
	err := q.QueryRow(ctx, `SELECT owner_id FROM alliances WHERE id = $1`, allianceID).Scan(&ownerID)
	return ownerID, err
}

// DiplomacyListHandler lista los pactos de una alianza.
func DiplomacyListHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID, _ := auth.GetUserIDFromContext(ctx)
		id, err := pathID(r, "id")
		if err != nil {
			http.Error(w, "ID inválido", http.StatusBadRequest)
			return
		}
		m, ok := requireMembership(w, r, dbpool, userID)
		if !ok || m.AllianceID != id {
			http.Error(w, "No tienes permiso para ver esta diplomacia", http.StatusForbidden)
			return
		}
		rows, err := dbpool.Query(ctx, `SELECT d.id, d.owner_1, d.owner_2, a.id, a.name, a.tag,
			d.level, d.accept, d.accept_text, d.created_at
			FROM alliance_diplomacy d
			JOIN alliances a ON a.id = CASE WHEN d.owner_1 = $1 THEN d.owner_2 ELSE d.owner_1 END
			WHERE d.owner_1 = $1 OR d.owner_2 = $1
			ORDER BY d.created_at DESC`, id)
		if err != nil {
			http.Error(w, "Error al consultar diplomacia", http.StatusInternalServerError)
			return
		}
		defer rows.Close()
		list := []map[string]interface{}{}
		for rows.Next() {
			var rowID, owner1, owner2, otherID int64
			var otherName, otherTag, text string
			var level int
			var accepted bool
			var createdAt time.Time
			if err := rows.Scan(&rowID, &owner1, &owner2, &otherID, &otherName, &otherTag,
				&level, &accepted, &text, &createdAt); err != nil {
				http.Error(w, "Error al leer diplomacia", http.StatusInternalServerError)
				return
			}
			list = append(list, map[string]interface{}{
				"id": rowID, "alliance_id": otherID, "alliance_name": otherName, "alliance_tag": otherTag,
				"level": level, "level_name": diplomacyLevels[level], "accept": accepted,
				"outgoing": owner1 == id, "text": text, "created_at": createdAt,
			})
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"levels": diplomacyLevels, "pacts": list,
		})
	}
}

// DiplomacyCreateHandler propone un pacto a otra alianza (guerra se activa al instante).
func DiplomacyCreateHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID, _ := auth.GetUserIDFromContext(ctx)
		id, err := pathID(r, "id")
		if err != nil {
			http.Error(w, "ID inválido", http.StatusBadRequest)
			return
		}
		m, ok := requireMembership(w, r, dbpool, userID)
		if !ok || m.AllianceID != id || !canManageDiplomacy(m) {
			http.Error(w, "Sin permiso diplomático", http.StatusForbidden)
			return
		}
		var req struct {
			TargetAllianceID int64  `json:"target_alliance_id"`
			Level            int    `json:"level"`
			Text             string `json:"text"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Cuerpo inválido", http.StatusBadRequest)
			return
		}
		if _, valid := diplomacyLevels[req.Level]; !valid {
			http.Error(w, "Tipo de pacto inválido", http.StatusBadRequest)
			return
		}
		if req.TargetAllianceID <= 0 || req.TargetAllianceID == id {
			http.Error(w, "Alianza destino inválida", http.StatusBadRequest)
			return
		}
		if len(req.Text) > 500 {
			req.Text = req.Text[:500]
		}
		var targetName string
		if err := dbpool.QueryRow(ctx, `SELECT name FROM alliances WHERE id = $1`, req.TargetAllianceID).
			Scan(&targetName); err != nil {
			http.Error(w, "Alianza destino no encontrada", http.StatusNotFound)
			return
		}
		var exists bool
		if err := dbpool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM alliance_diplomacy
			WHERE (owner_1 = $1 AND owner_2 = $2) OR (owner_1 = $2 AND owner_2 = $1))`, id, req.TargetAllianceID).
			Scan(&exists); err != nil {
			http.Error(w, "Error al verificar pactos", http.StatusInternalServerError)
			return
		}
		if exists {
			http.Error(w, "Ya existe una relación diplomática con esa alianza", http.StatusConflict)
			return
		}
		accepted := req.Level == 5 // El original activa la guerra sin aceptación.
		var pactID int64
		if err := dbpool.QueryRow(ctx, `INSERT INTO alliance_diplomacy (owner_1, owner_2, level, accept, accept_text)
			VALUES ($1,$2,$3,$4,$5) RETURNING id`, id, req.TargetAllianceID, req.Level, accepted, req.Text).
			Scan(&pactID); err != nil {
			http.Error(w, "Error al crear pacto", http.StatusInternalServerError)
			return
		}
		ownerID, err := diplomacyOwner(ctx, dbpool, req.TargetAllianceID)
		if err == nil {
			subject := "Propuesta diplomática"
			body := "Pacto: " + diplomacyLevels[req.Level] + ". " + req.Text
			if accepted {
				subject = "Declaración de guerra"
			}
			_, _ = dbpool.Exec(ctx, `INSERT INTO messages (owner_id, sender_id, subject, body)
				VALUES ($1,$2,$3,$4)`, ownerID, userID, subject, body)
		}
		writeJSON(w, http.StatusCreated, map[string]interface{}{
			"id": pactID, "level": req.Level, "level_name": diplomacyLevels[req.Level], "accept": accepted,
		})
	}
}

func diplomacyAction(w http.ResponseWriter, r *http.Request, dbpool *pgxpool.Pool, accept bool) {
	ctx := r.Context()
	userID, _ := auth.GetUserIDFromContext(ctx)
	id, err := pathID(r, "id")
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}
	var owner1, owner2 int64
	if err := dbpool.QueryRow(ctx, `SELECT owner_1, owner_2 FROM alliance_diplomacy WHERE id = $1`, id).
		Scan(&owner1, &owner2); err != nil {
		http.Error(w, "Pacto no encontrado", http.StatusNotFound)
		return
	}
	m, ok := requireMembership(w, r, dbpool, userID)
	if !ok || m.AllianceID != owner2 || !canManageDiplomacy(m) {
		http.Error(w, "Solo la alianza receptora puede gestionar esta propuesta", http.StatusForbidden)
		return
	}
	if accept {
		if _, err := dbpool.Exec(ctx, `UPDATE alliance_diplomacy SET accept = TRUE WHERE id = $1`, id); err != nil {
			http.Error(w, "Error al aceptar pacto", http.StatusInternalServerError)
			return
		}
	} else {
		if _, err := dbpool.Exec(ctx, `DELETE FROM alliance_diplomacy WHERE id = $1`, id); err != nil {
			http.Error(w, "Error al rechazar pacto", http.StatusInternalServerError)
			return
		}
	}
	ownerID, err := diplomacyOwner(ctx, dbpool, owner1)
	if err == nil {
		status := "rechazado"
		if accept {
			status = "aceptado"
		}
		_, _ = dbpool.Exec(ctx, `INSERT INTO messages (owner_id, sender_id, subject, body)
			VALUES ($1,$2,'Pacto diplomático',$3)`, ownerID, userID, "Tu propuesta diplomática ha sido "+status+".")
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"id": id, "accept": accept})
}

// DiplomacyAcceptHandler acepta una propuesta recibida.
func DiplomacyAcceptHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		diplomacyAction(w, r, dbpool, true)
	}
}

// DiplomacyRejectHandler rechaza una propuesta recibida.
func DiplomacyRejectHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		diplomacyAction(w, r, dbpool, false)
	}
}

// DiplomacyDeleteHandler elimina un pacto activo (cualquiera de las dos alianzas con permiso).
func DiplomacyDeleteHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID, _ := auth.GetUserIDFromContext(ctx)
		id, err := strconv.ParseInt(mux.Vars(r)["id"], 10, 64)
		if err != nil {
			http.Error(w, "ID inválido", http.StatusBadRequest)
			return
		}
		var owner1, owner2 int64
		if err := dbpool.QueryRow(ctx, `SELECT owner_1, owner_2 FROM alliance_diplomacy WHERE id = $1`, id).
			Scan(&owner1, &owner2); err != nil {
			http.Error(w, "Pacto no encontrado", http.StatusNotFound)
			return
		}
		m, ok := requireMembership(w, r, dbpool, userID)
		if !ok || (m.AllianceID != owner1 && m.AllianceID != owner2) || !canManageDiplomacy(m) {
			http.Error(w, "Sin permiso diplomático", http.StatusForbidden)
			return
		}
		if _, err := dbpool.Exec(ctx, `DELETE FROM alliance_diplomacy WHERE id = $1`, id); err != nil {
			http.Error(w, "Error al eliminar pacto", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"deleted": id})
	}
}
