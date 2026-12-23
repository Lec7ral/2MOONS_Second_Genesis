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
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func allianceMemberCount(ctx context.Context, q rowQuerier, allianceID int64) (int, error) {
	var count int
	err := q.QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE alliance_id = $1`, allianceID).Scan(&count)
	return count, err
}

// AllianceApplyHandler envía una solicitud de ingreso (tabla alliance_request del original).
func AllianceApplyHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID, _ := auth.GetUserIDFromContext(ctx)
		allianceID, err := pathID(r, "id")
		if err != nil {
			http.Error(w, "ID inválido", http.StatusBadRequest)
			return
		}
		var req struct {
			Text string `json:"text"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			req.Text = ""
		}
		if len(req.Text) > 1000 {
			req.Text = req.Text[:1000]
		}
		tx, err := dbpool.Begin(ctx)
		if err != nil {
			http.Error(w, "Error al iniciar transacción", http.StatusInternalServerError)
			return
		}
		defer tx.Rollback(ctx)

		m, err := loadMembership(ctx, tx, userID)
		if err != nil {
			http.Error(w, "Error al consultar alianza", http.StatusInternalServerError)
			return
		}
		if m.AllianceID != 0 {
			http.Error(w, "Ya perteneces a una alianza", http.StatusConflict)
			return
		}
		var requestText string
		var notAllow bool
		var minPoints int64
		var maxMembers int
		err = tx.QueryRow(ctx, `SELECT ally_request, ally_request_notallow, ally_request_min_points, ally_max_members
			FROM alliances WHERE id = $1`, allianceID).
			Scan(&requestText, &notAllow, &minPoints, &maxMembers)
		if err == pgx.ErrNoRows {
			http.Error(w, "Alianza no encontrada", http.StatusNotFound)
			return
		}
		if err != nil {
			http.Error(w, "Error al consultar la alianza", http.StatusInternalServerError)
			return
		}
		if notAllow {
			http.Error(w, "Esta alianza no acepta solicitudes", http.StatusForbidden)
			return
		}
		count, err := allianceMemberCount(ctx, tx, allianceID)
		if err != nil {
			http.Error(w, "Error al contar miembros", http.StatusInternalServerError)
			return
		}
		if count >= maxMembers {
			http.Error(w, "La alianza está llena", http.StatusConflict)
			return
		}
		if minPoints > 0 {
			points, err := userPoints(ctx, dbpool, userID)
			if err != nil || points < minPoints {
				http.Error(w, "No alcanzas los puntos mínimos de esta alianza", http.StatusForbidden)
				return
			}
		}
		var id int64
		var createdAt time.Time
		err = tx.QueryRow(ctx, `INSERT INTO alliance_request (text, user_id, alliance_id)
			VALUES ($1,$2,$3) ON CONFLICT (alliance_id, user_id) DO UPDATE SET created_at = NOW(), text = EXCLUDED.text
			RETURNING id, created_at`, req.Text, userID, allianceID).Scan(&id, &createdAt)
		if err != nil {
			http.Error(w, "Error al enviar solicitud", http.StatusInternalServerError)
			return
		}
		ownerID, err := allianceOwner(ctx, tx, allianceID)
		if err == nil {
			_, _ = tx.Exec(ctx, `INSERT INTO messages (owner_id, sender_id, subject, body)
				VALUES ($1,$2,'Solicitud de ingreso a la alianza',$3)`, ownerID, userID, req.Text)
		}
		if err := tx.Commit(ctx); err != nil {
			http.Error(w, "Error al confirmar", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{
			"id": id, "alliance_id": allianceID, "text": req.Text, "created_at": createdAt,
		})
	}
}

func allianceOwner(ctx context.Context, q rowQuerier, allianceID int64) (int64, error) {
	var ownerID int64
	err := q.QueryRow(ctx, `SELECT owner_id FROM alliances WHERE id = $1`, allianceID).Scan(&ownerID)
	return ownerID, err
}

// AllianceRequestsHandler lista las solicitudes pendientes (permiso Invitar).
func AllianceRequestsHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID, _ := auth.GetUserIDFromContext(ctx)
		allianceID, err := pathID(r, "id")
		if err != nil {
			http.Error(w, "ID inválido", http.StatusBadRequest)
			return
		}
		m, ok := requireMembership(w, r, dbpool, userID)
		if !ok || m.AllianceID != allianceID || (!m.IsOwner && !m.Permission.Has(alliance.PermissionInvite)) {
			http.Error(w, "Sin permiso para gestionar solicitudes", http.StatusForbidden)
			return
		}
		rows, err := dbpool.Query(ctx, `SELECT r.id, r.user_id, u.username, r.text, r.created_at
			FROM alliance_request r JOIN users u ON u.id = r.user_id
			WHERE r.alliance_id = $1 ORDER BY r.created_at`, allianceID)
		if err != nil {
			http.Error(w, "Error al consultar solicitudes", http.StatusInternalServerError)
			return
		}
		defer rows.Close()
		list := []map[string]any{}
		for rows.Next() {
			var id, uid int64
			var name, text string
			var at time.Time
			if err := rows.Scan(&id, &uid, &name, &text, &at); err != nil {
				http.Error(w, "Error al leer solicitudes", http.StatusInternalServerError)
				return
			}
			list = append(list, map[string]any{
				"id": id, "user_id": uid, "username": name, "text": text, "created_at": at,
			})
		}
		writeJSON(w, http.StatusOK, list)
	}
}

func allianceRequestAction(w http.ResponseWriter, r *http.Request, dbpool *pgxpool.Pool, accept bool) {
	ctx := r.Context()
	userID, _ := auth.GetUserIDFromContext(ctx)
	allianceID, err := pathID(r, "id")
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}
	requestID, err := strconv.ParseInt(mux.Vars(r)["requestID"], 10, 64)
	if err != nil {
		http.Error(w, "ID de solicitud inválido", http.StatusBadRequest)
		return
	}
	tx, err := dbpool.Begin(ctx)
	if err != nil {
		http.Error(w, "Error al iniciar transacción", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback(ctx)

	m, err := loadMembership(ctx, tx, userID)
	if err != nil || m.AllianceID != allianceID || (!m.IsOwner && !m.Permission.Has(alliance.PermissionInvite)) {
		http.Error(w, "Sin permiso para gestionar solicitudes", http.StatusForbidden)
		return
	}
	var applicantID int64
	if err := tx.QueryRow(ctx, `SELECT user_id FROM alliance_request WHERE id = $1 AND alliance_id = $2`,
		requestID, allianceID).Scan(&applicantID); err != nil {
		http.Error(w, "Solicitud no encontrada", http.StatusNotFound)
		return
	}
	if accept {
		var rankID int64
		if err := tx.QueryRow(ctx, `SELECT id FROM alliance_ranks WHERE alliance_id = $1
			ORDER BY permissions ASC, id ASC LIMIT 1`, allianceID).Scan(&rankID); err != nil {
			http.Error(w, "Rango no encontrado", http.StatusInternalServerError)
			return
		}
		var maxMembers int
		if err := tx.QueryRow(ctx, `SELECT ally_max_members FROM alliances WHERE id = $1`, allianceID).
			Scan(&maxMembers); err != nil {
			http.Error(w, "Alianza no encontrada", http.StatusInternalServerError)
			return
		}
		count, err := allianceMemberCount(ctx, tx, allianceID)
		if err != nil || count >= maxMembers {
			http.Error(w, "La alianza está llena", http.StatusConflict)
			return
		}
		if _, err := tx.Exec(ctx, `UPDATE users SET alliance_id = $1, alliance_rank_id = $2 WHERE id = $3`,
			allianceID, rankID, applicantID); err != nil {
			http.Error(w, "Error al aceptar al comandante", http.StatusInternalServerError)
			return
		}
	}
	if _, err := tx.Exec(ctx, `DELETE FROM alliance_request WHERE id = $1`, requestID); err != nil {
		http.Error(w, "Error al eliminar solicitud", http.StatusInternalServerError)
		return
	}
	status := "rechazada"
	if accept {
		status = "aceptada"
	}
	_, _ = tx.Exec(ctx, `INSERT INTO messages (owner_id, sender_id, subject, body)
		VALUES ($1,$2,'Solicitud de alianza',$3)`, applicantID, userID, "Tu solicitud de ingreso ha sido "+status+".")
	if err := tx.Commit(ctx); err != nil {
		http.Error(w, "Error al confirmar", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": requestID, "accepted": accept})
}

// AllianceRequestAcceptHandler acepta una solicitud de ingreso.
func AllianceRequestAcceptHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		allianceRequestAction(w, r, dbpool, true)
	}
}

// AllianceRequestRejectHandler rechaza una solicitud de ingreso.
func AllianceRequestRejectHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		allianceRequestAction(w, r, dbpool, false)
	}
}

// AllianceSettingsHandler edita los ajustes de solicitudes del original (solo fundador).
func AllianceSettingsHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID, _ := auth.GetUserIDFromContext(ctx)
		allianceID, err := pathID(r, "id")
		if err != nil {
			http.Error(w, "ID inválido", http.StatusBadRequest)
			return
		}
		var ownerID int64
		if err := dbpool.QueryRow(ctx, `SELECT owner_id FROM alliances WHERE id = $1`, allianceID).
			Scan(&ownerID); err != nil {
			http.Error(w, "Alianza no encontrada", http.StatusNotFound)
			return
		}
		if ownerID != userID {
			http.Error(w, "Solo el fundador puede editar los ajustes", http.StatusForbidden)
			return
		}
		var req struct {
			AllyRequest          *string `json:"ally_request"`
			AllyRequestNotAllow  *bool   `json:"ally_request_notallow"`
			AllyRequestMinPoints *int64  `json:"ally_request_min_points"`
			AllyMaxMembers       *int    `json:"ally_max_members"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Cuerpo inválido", http.StatusBadRequest)
			return
		}
		if req.AllyRequest != nil && len(*req.AllyRequest) > 1000 {
			http.Error(w, "Texto demasiado largo", http.StatusBadRequest)
			return
		}
		if req.AllyRequestMinPoints != nil && *req.AllyRequestMinPoints < 0 {
			http.Error(w, "Puntos mínimos inválidos", http.StatusBadRequest)
			return
		}
		if req.AllyMaxMembers != nil && (*req.AllyMaxMembers < 1 || *req.AllyMaxMembers > 500) {
			http.Error(w, "Límite de miembros inválido", http.StatusBadRequest)
			return
		}
		var requestText string
		var notAllow bool
		var minPoints int64
		var maxMembers int
		if err := dbpool.QueryRow(ctx, `UPDATE alliances SET
			ally_request = COALESCE($1, ally_request),
			ally_request_notallow = COALESCE($2, ally_request_notallow),
			ally_request_min_points = COALESCE($3, ally_request_min_points),
			ally_max_members = COALESCE($4, ally_max_members)
			WHERE id = $5
			RETURNING ally_request, ally_request_notallow, ally_request_min_points, ally_max_members`,
			req.AllyRequest, req.AllyRequestNotAllow, req.AllyRequestMinPoints, req.AllyMaxMembers, allianceID).
			Scan(&requestText, &notAllow, &minPoints, &maxMembers); err != nil {
			http.Error(w, "Error al guardar ajustes", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"ally_request": requestText, "ally_request_notallow": notAllow,
			"ally_request_min_points": minPoints, "ally_max_members": maxMembers,
		})
	}
}
