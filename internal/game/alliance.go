package game

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/alliance"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/auth"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/config"
	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// rowQuerier permite usar tanto *pgxpool.Pool como pgx.Tx.
type rowQuerier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// membership es la pertenencia de un usuario a una alianza.
type membership struct {
	AllianceID int64
	RankID     int64
	IsOwner    bool
	Permission alliance.Permission
}

// loadMembership consulta la alianza, el rango y los permisos de un usuario.
func loadMembership(ctx context.Context, q rowQuerier, userID int64) (membership, error) {
	var (
		m           membership
		allianceID  *int64
		rankID      *int64
		permissions int
	)
	err := q.QueryRow(ctx, `SELECT u.alliance_id, u.alliance_rank_id,
		COALESCE(a.owner_id = u.id, FALSE), COALESCE(r.permissions, 0)
		FROM users u
		LEFT JOIN alliance_ranks r ON r.id = u.alliance_rank_id
		LEFT JOIN alliances a ON a.id = u.alliance_id
		WHERE u.id = $1`, userID).Scan(&allianceID, &rankID, &m.IsOwner, &permissions)
	if err != nil {
		return m, err
	}
	if allianceID != nil {
		m.AllianceID = *allianceID
	}
	if rankID != nil {
		m.RankID = *rankID
	}
	m.Permission = alliance.Permission(permissions)
	return m, nil
}

// requireMembership carga la pertenencia o responde 403.
func requireMembership(w http.ResponseWriter, r *http.Request, dbpool *pgxpool.Pool, userID int64) (membership, bool) {
	m, err := loadMembership(r.Context(), dbpool, userID)
	if err != nil {
		http.Error(w, "Error al consultar la alianza", http.StatusInternalServerError)
		return m, false
	}
	if m.AllianceID == 0 {
		http.Error(w, "No perteneces a ninguna alianza", http.StatusForbidden)
		return m, false
	}
	return m, true
}

func pathID(r *http.Request, name string) (int64, error) {
	return strconv.ParseInt(mux.Vars(r)[name], 10, 64)
}

// CreateAllianceHandler crea una alianza y deja al usuario como fundador.
func CreateAllianceHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID, ok := auth.GetUserIDFromContext(ctx)
		if !ok {
			http.Error(w, "No se pudo obtener el ID de usuario del token", http.StatusInternalServerError)
			return
		}

		var req struct {
			Tag  string `json:"tag"`
			Name string `json:"name"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Cuerpo de la petición inválido", http.StatusBadRequest)
			return
		}
		tag := strings.ToUpper(strings.TrimSpace(req.Tag))
		name := strings.TrimSpace(req.Name)
		if err := alliance.ValidateTag(tag); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err := alliance.ValidateName(name); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		s := config.SettingsSnapshot()
		if s.AllianceCreateMinPoints > 0 {
			points, err := userPoints(ctx, dbpool, userID)
			if err != nil || points < s.AllianceCreateMinPoints {
				http.Error(w, "No alcanzas los puntos mínimos para fundar una alianza", http.StatusForbidden)
				return
			}
		}

		tx, err := dbpool.Begin(ctx)
		if err != nil {
			http.Error(w, "Error al iniciar la transacción", http.StatusInternalServerError)
			return
		}
		defer tx.Rollback(ctx)

		m, err := loadMembership(ctx, tx, userID)
		if err != nil {
			http.Error(w, "Error al consultar la alianza", http.StatusInternalServerError)
			return
		}
		if m.AllianceID != 0 {
			http.Error(w, "Ya perteneces a una alianza", http.StatusConflict)
			return
		}

		var allianceID int64
		err = tx.QueryRow(ctx, `INSERT INTO alliances (tag, name, owner_id) VALUES ($1, $2, $3) RETURNING id`,
			tag, name, userID).Scan(&allianceID)
		if err != nil {
			http.Error(w, "La etiqueta o el nombre ya están en uso", http.StatusConflict)
			return
		}

		var founderRank int64
		err = tx.QueryRow(ctx, `INSERT INTO alliance_ranks (alliance_id, name, permissions)
			VALUES ($1, 'Fundador', $2) RETURNING id`, allianceID, int(alliance.AllPermissions)).Scan(&founderRank)
		if err != nil {
			http.Error(w, "Error al crear el rango de fundador", http.StatusInternalServerError)
			return
		}
		if _, err := tx.Exec(ctx, `INSERT INTO alliance_ranks (alliance_id, name, permissions)
			VALUES ($1, 'Miembro', $2)`, allianceID, int(alliance.PermissionChat)); err != nil {
			http.Error(w, "Error al crear el rango de miembro", http.StatusInternalServerError)
			return
		}
		if _, err := tx.Exec(ctx, `UPDATE users SET alliance_id = $1, alliance_rank_id = $2 WHERE id = $3`,
			allianceID, founderRank, userID); err != nil {
			http.Error(w, "Error al asignar la alianza al usuario", http.StatusInternalServerError)
			return
		}

		if err := tx.Commit(ctx); err != nil {
			http.Error(w, "Error al confirmar la alianza", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]interface{}{"alliance_id": allianceID, "tag": tag, "name": name})
	}
}

// ListAlliancesHandler lista todas las alianzas con su número de miembros.
func ListAlliancesHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rows, err := dbpool.Query(r.Context(), `SELECT a.id, a.tag, a.name, a.owner_id, u.username, COUNT(m.id),
			a.ally_request, a.ally_request_notallow, a.ally_max_members
			FROM alliances a
			JOIN users u ON u.id = a.owner_id
			LEFT JOIN users m ON m.alliance_id = a.id
			GROUP BY a.id, a.tag, a.name, a.owner_id, u.username,
				a.ally_request, a.ally_request_notallow, a.ally_max_members
			ORDER BY a.id`)
		if err != nil {
			http.Error(w, "Error al consultar las alianzas", http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		type allianceView struct {
			ID                  int64  `json:"id"`
			Tag                 string `json:"tag"`
			Name                string `json:"name"`
			OwnerID             int64  `json:"owner_id"`
			OwnerName           string `json:"owner_name"`
			MemberCount         int64  `json:"member_count"`
			AllyRequest         string `json:"ally_request"`
			AllyRequestNotAllow bool   `json:"ally_request_notallow"`
			AllyMaxMembers      int    `json:"ally_max_members"`
		}

		list := make([]allianceView, 0)
		for rows.Next() {
			var a allianceView
			if err := rows.Scan(&a.ID, &a.Tag, &a.Name, &a.OwnerID, &a.OwnerName, &a.MemberCount,
				&a.AllyRequest, &a.AllyRequestNotAllow, &a.AllyMaxMembers); err != nil {
				http.Error(w, "Error al leer las alianzas", http.StatusInternalServerError)
				return
			}
			list = append(list, a)
		}
		if err := rows.Err(); err != nil {
			http.Error(w, "Error al leer las alianzas", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(list)
	}
}

// AllianceDetailHandler devuelve la alianza con sus rangos y miembros.
func AllianceDetailHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		allianceID, err := pathID(r, "id")
		if err != nil {
			http.Error(w, "ID de alianza inválido", http.StatusBadRequest)
			return
		}

		var info struct {
			ID                    int64  `json:"id"`
			Tag                   string `json:"tag"`
			Name                  string `json:"name"`
			OwnerID               int64  `json:"owner_id"`
			OwnerName             string `json:"owner_name"`
			AllyRequest           string `json:"ally_request"`
			AllyRequestNotAllow   bool   `json:"ally_request_notallow"`
			AllyRequestMinPoints  int64  `json:"ally_request_min_points"`
			AllyMaxMembers        int    `json:"ally_max_members"`
		}
		err = dbpool.QueryRow(ctx, `SELECT a.id, a.tag, a.name, a.owner_id, u.username,
			a.ally_request, a.ally_request_notallow, a.ally_request_min_points, a.ally_max_members
			FROM alliances a JOIN users u ON u.id = a.owner_id WHERE a.id = $1`, allianceID).
			Scan(&info.ID, &info.Tag, &info.Name, &info.OwnerID, &info.OwnerName,
				&info.AllyRequest, &info.AllyRequestNotAllow, &info.AllyRequestMinPoints, &info.AllyMaxMembers)
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "Alianza no encontrada", http.StatusNotFound)
			return
		}
		if err != nil {
			http.Error(w, "Error al consultar la alianza", http.StatusInternalServerError)
			return
		}

		type rankView struct {
			ID          int64  `json:"id"`
			Name        string `json:"name"`
			Permissions int    `json:"permissions"`
		}
		rankRows, err := dbpool.Query(ctx, `SELECT id, name, permissions FROM alliance_ranks
			WHERE alliance_id = $1 ORDER BY id`, allianceID)
		if err != nil {
			http.Error(w, "Error al consultar los rangos", http.StatusInternalServerError)
			return
		}
		ranks := make([]rankView, 0)
		for rankRows.Next() {
			var rank rankView
			if err := rankRows.Scan(&rank.ID, &rank.Name, &rank.Permissions); err != nil {
				rankRows.Close()
				http.Error(w, "Error al leer los rangos", http.StatusInternalServerError)
				return
			}
			ranks = append(ranks, rank)
		}
		rankRows.Close()
		if err := rankRows.Err(); err != nil {
			http.Error(w, "Error al leer los rangos", http.StatusInternalServerError)
			return
		}

		type memberView struct {
			UserID   int64  `json:"user_id"`
			Username string `json:"username"`
			RankID   int64  `json:"rank_id"`
			RankName string `json:"rank_name"`
		}
		memberRows, err := dbpool.Query(ctx, `SELECT u.id, u.username, COALESCE(r.id, 0), COALESCE(r.name, '')
			FROM users u LEFT JOIN alliance_ranks r ON r.id = u.alliance_rank_id
			WHERE u.alliance_id = $1 ORDER BY u.username`, allianceID)
		if err != nil {
			http.Error(w, "Error al consultar los miembros", http.StatusInternalServerError)
			return
		}
		members := make([]memberView, 0)
		for memberRows.Next() {
			var member memberView
			if err := memberRows.Scan(&member.UserID, &member.Username, &member.RankID, &member.RankName); err != nil {
				memberRows.Close()
				http.Error(w, "Error al leer los miembros", http.StatusInternalServerError)
				return
			}
			members = append(members, member)
		}
		memberRows.Close()
		if err := memberRows.Err(); err != nil {
			http.Error(w, "Error al leer los miembros", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":         info.ID,
			"tag":        info.Tag,
			"name":       info.Name,
			"owner_id":   info.OwnerID,
			"owner_name": info.OwnerName,
			"ally_request": info.AllyRequest,
			"ally_request_notallow": info.AllyRequestNotAllow,
			"ally_request_min_points": info.AllyRequestMinPoints,
			"ally_max_members": info.AllyMaxMembers,
			"ranks":      ranks,
			"members":    members,
		})
	}
}

// JoinAllianceHandler une al usuario a una alianza con el rango más básico.
func JoinAllianceHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID, ok := auth.GetUserIDFromContext(ctx)
		if !ok {
			http.Error(w, "No se pudo obtener el ID de usuario del token", http.StatusInternalServerError)
			return
		}
		allianceID, err := pathID(r, "id")
		if err != nil {
			http.Error(w, "ID de alianza inválido", http.StatusBadRequest)
			return
		}

		tx, err := dbpool.Begin(ctx)
		if err != nil {
			http.Error(w, "Error al iniciar la transacción", http.StatusInternalServerError)
			return
		}
		defer tx.Rollback(ctx)

		m, err := loadMembership(ctx, tx, userID)
		if err != nil {
			http.Error(w, "Error al consultar la alianza", http.StatusInternalServerError)
			return
		}
		if m.AllianceID != 0 {
			http.Error(w, "Ya perteneces a una alianza", http.StatusConflict)
			return
		}

		var rankID int64
		err = tx.QueryRow(ctx, `SELECT id FROM alliance_ranks WHERE alliance_id = $1
			ORDER BY permissions ASC, id ASC LIMIT 1`, allianceID).Scan(&rankID)
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "Alianza no encontrada", http.StatusNotFound)
			return
		}
		if err != nil {
			http.Error(w, "Error al consultar los rangos", http.StatusInternalServerError)
			return
		}

		if _, err := tx.Exec(ctx, `UPDATE users SET alliance_id = $1, alliance_rank_id = $2 WHERE id = $3`,
			allianceID, rankID, userID); err != nil {
			http.Error(w, "Error al unirse a la alianza", http.StatusInternalServerError)
			return
		}
		if err := tx.Commit(ctx); err != nil {
			http.Error(w, "Error al confirmar la unión", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{"alliance_id": allianceID, "rank_id": rankID})
	}
}

// LeaveAllianceHandler saca al usuario de su alianza (el fundador no puede).
func LeaveAllianceHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID, ok := auth.GetUserIDFromContext(ctx)
		if !ok {
			http.Error(w, "No se pudo obtener el ID de usuario del token", http.StatusInternalServerError)
			return
		}

		m, ok := requireMembership(w, r, dbpool, userID)
		if !ok {
			return
		}
		if m.IsOwner {
			http.Error(w, "El fundador no puede abandonar la alianza", http.StatusConflict)
			return
		}

		if _, err := dbpool.Exec(ctx, `UPDATE users SET alliance_id = NULL, alliance_rank_id = 0 WHERE id = $1`, userID); err != nil {
			http.Error(w, "Error al abandonar la alianza", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

// CreateAllianceRankHandler crea un rango dentro de la alianza.
func CreateAllianceRankHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID, ok := auth.GetUserIDFromContext(ctx)
		if !ok {
			http.Error(w, "No se pudo obtener el ID de usuario del token", http.StatusInternalServerError)
			return
		}
		allianceID, err := pathID(r, "id")
		if err != nil {
			http.Error(w, "ID de alianza inválido", http.StatusBadRequest)
			return
		}

		var req struct {
			Name        string `json:"name"`
			Permissions int    `json:"permissions"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Cuerpo de la petición inválido", http.StatusBadRequest)
			return
		}
		req.Name = strings.TrimSpace(req.Name)
		if req.Name == "" || len(req.Name) > 32 {
			http.Error(w, "Nombre de rango inválido", http.StatusBadRequest)
			return
		}

		m, ok := requireMembership(w, r, dbpool, userID)
		if !ok {
			return
		}
		if m.AllianceID != allianceID {
			http.Error(w, "No perteneces a esa alianza", http.StatusForbidden)
			return
		}
		if !(m.IsOwner || m.Permission.Has(alliance.PermissionManageRanks)) {
			http.Error(w, "No tienes permiso para gestionar rangos", http.StatusForbidden)
			return
		}

		var rankID int64
		err = dbpool.QueryRow(ctx, `INSERT INTO alliance_ranks (alliance_id, name, permissions)
			VALUES ($1, $2, $3) RETURNING id`, allianceID, req.Name, req.Permissions).Scan(&rankID)
		if err != nil {
			http.Error(w, "Ya existe un rango con ese nombre", http.StatusConflict)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]interface{}{"rank_id": rankID})
	}
}

// AssignAllianceRankHandler asigna un rango a un miembro.
func AssignAllianceRankHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID, ok := auth.GetUserIDFromContext(ctx)
		if !ok {
			http.Error(w, "No se pudo obtener el ID de usuario del token", http.StatusInternalServerError)
			return
		}
		allianceID, err := pathID(r, "id")
		if err != nil {
			http.Error(w, "ID de alianza inválido", http.StatusBadRequest)
			return
		}
		targetUserID, err := pathID(r, "userID")
		if err != nil {
			http.Error(w, "ID de usuario inválido", http.StatusBadRequest)
			return
		}

		var req struct {
			RankID int64 `json:"rank_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Cuerpo de la petición inválido", http.StatusBadRequest)
			return
		}

		actor, ok := requireMembership(w, r, dbpool, userID)
		if !ok {
			return
		}
		if actor.AllianceID != allianceID {
			http.Error(w, "No perteneces a esa alianza", http.StatusForbidden)
			return
		}

		// El rango debe pertenecer a la alianza.
		var rankExists bool
		if err := dbpool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM alliance_ranks WHERE id = $1 AND alliance_id = $2)`,
			req.RankID, allianceID).Scan(&rankExists); err != nil || !rankExists {
			http.Error(w, "Rango inválido", http.StatusBadRequest)
			return
		}

		var targetIsOwner bool
		err = dbpool.QueryRow(ctx, `SELECT COALESCE(a.owner_id = u.id, FALSE) FROM users u
			LEFT JOIN alliances a ON a.id = u.alliance_id
			WHERE u.id = $1 AND u.alliance_id = $2`, targetUserID, allianceID).Scan(&targetIsOwner)
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "El usuario no es miembro de la alianza", http.StatusNotFound)
			return
		}
		if err != nil {
			http.Error(w, "Error al consultar el miembro", http.StatusInternalServerError)
			return
		}

		if !alliance.CanManageRanks(actor.IsOwner, actor.Permission, targetIsOwner) {
			http.Error(w, "No tienes permiso para cambiar ese rango", http.StatusForbidden)
			return
		}

		if _, err := dbpool.Exec(ctx, `UPDATE users SET alliance_rank_id = $1 WHERE id = $2`, req.RankID, targetUserID); err != nil {
			http.Error(w, "Error al asignar el rango", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

// AllianceChatHandler lee (GET) y envía (POST) mensajes del chat de alianza.
func AllianceChatHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID, ok := auth.GetUserIDFromContext(ctx)
		if !ok {
			http.Error(w, "No se pudo obtener el ID de usuario del token", http.StatusInternalServerError)
			return
		}
		allianceID, err := pathID(r, "id")
		if err != nil {
			http.Error(w, "ID de alianza inválido", http.StatusBadRequest)
			return
		}

		m, ok := requireMembership(w, r, dbpool, userID)
		if !ok {
			return
		}
		if m.AllianceID != allianceID {
			http.Error(w, "No perteneces a esa alianza", http.StatusForbidden)
			return
		}

		if r.Method == http.MethodPost {
			if !(m.IsOwner || m.Permission.Has(alliance.PermissionChat)) {
				http.Error(w, "No tienes permiso para escribir en el chat", http.StatusForbidden)
				return
			}

			var req struct {
				Message string `json:"message"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, "Cuerpo de la petición inválido", http.StatusBadRequest)
				return
			}
			req.Message = strings.TrimSpace(req.Message)
			if req.Message == "" || len(req.Message) > 500 {
				http.Error(w, "Mensaje inválido (1-500 caracteres)", http.StatusBadRequest)
				return
			}

			if _, err := dbpool.Exec(ctx, `INSERT INTO alliance_chat (alliance_id, user_id, message)
				VALUES ($1, $2, $3)`, allianceID, userID, req.Message); err != nil {
				http.Error(w, "Error al enviar el mensaje", http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusCreated)
			return
		}

		rows, err := dbpool.Query(ctx, `SELECT c.id, c.user_id, u.username, c.message, c.created_at
			FROM alliance_chat c JOIN users u ON u.id = c.user_id
			WHERE c.alliance_id = $1 ORDER BY c.id DESC LIMIT 50`, allianceID)
		if err != nil {
			http.Error(w, "Error al consultar el chat", http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		type chatView struct {
			ID        int64     `json:"id"`
			UserID    int64     `json:"user_id"`
			Username  string    `json:"username"`
			Message   string    `json:"message"`
			CreatedAt time.Time `json:"created_at"`
		}

		messages := make([]chatView, 0)
		for rows.Next() {
			var message chatView
			if err := rows.Scan(&message.ID, &message.UserID, &message.Username, &message.Message, &message.CreatedAt); err != nil {
				http.Error(w, "Error al leer el chat", http.StatusInternalServerError)
				return
			}
			messages = append(messages, message)
		}
		if err := rows.Err(); err != nil {
			http.Error(w, "Error al leer el chat", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(messages)
	}
}
