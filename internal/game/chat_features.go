package game

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/auth"
	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const chatOnlineTTL = 5 * time.Minute

func chatIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func chatIsStaff(ctx context.Context, dbpool *pgxpool.Pool, userID int64) bool {
	var role int
	if err := dbpool.QueryRow(ctx, `SELECT auth_level FROM users WHERE id = $1`, userID).Scan(&role); err != nil {
		return false
	}
	return role >= 2
}

func chatIsBanned(ctx context.Context, q rowQuerier, userID int64) bool {
	var exists bool
	_ = q.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM chat_bans WHERE user_id = $1)`, userID).Scan(&exists)
	return exists
}

func chatCanAccessChannel(ctx context.Context, q rowQuerier, userID int64, channel int, role int) bool {
	if channel == 1 || role >= 2 {
		return true
	}
	var exists bool
	_ = q.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM chat_invitations WHERE user_id = $1 AND channel = $2)`,
		userID, channel).Scan(&exists)
	return exists
}

// touchChatOnline limpia conexiones caducadas y registra la actividad del usuario
// en el canal (tabla chat_online del original).
func touchChatOnline(ctx context.Context, dbpool *pgxpool.Pool, meta userMeta, channel int, r *http.Request) {
	_, _ = dbpool.Exec(ctx, `DELETE FROM chat_online WHERE date_time < NOW() - INTERVAL '5 minutes'`)
	_, _ = dbpool.Exec(ctx, `INSERT INTO chat_online (user_id, user_name, role, channel, ip)
		VALUES ($1,$2,$3,$4,$5)
		ON CONFLICT (user_id, channel) DO UPDATE
		SET user_name = EXCLUDED.user_name, role = EXCLUDED.role, date_time = NOW(), ip = EXCLUDED.ip`,
		meta.ID, meta.Username, meta.Role, channel, chatIP(r))
}

// ChatOnlineHandler devuelve quién está conectado en un canal (chat_online).
func ChatOnlineHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		channel, _ := strconv.Atoi(r.URL.Query().Get("channel"))
		if channel < 1 || channel > 10 {
			channel = 1
		}
		_, _ = dbpool.Exec(ctx, `DELETE FROM chat_online WHERE date_time < NOW() - INTERVAL '5 minutes'`)
		rows, err := dbpool.Query(ctx, `SELECT user_id, user_name, role, channel, date_time
			FROM chat_online WHERE channel = $1 ORDER BY date_time DESC`, channel)
		if err != nil {
			http.Error(w, "Error al consultar usuarios conectados", http.StatusInternalServerError)
			return
		}
		defer rows.Close()
		list := []map[string]any{}
		for rows.Next() {
			var userID int64
			var name string
			var role, ch int
			var at time.Time
			if err := rows.Scan(&userID, &name, &role, &ch, &at); err != nil {
				http.Error(w, "Error al leer usuarios conectados", http.StatusInternalServerError)
				return
			}
			list = append(list, map[string]any{
				"user_id": userID, "username": name, "role": role, "channel": ch, "date_time": at,
			})
		}
		writeJSON(w, http.StatusOK, list)
	}
}

// ChatBansHandler gestiona las prohibiciones del chat (chat_bans, solo staff).
func ChatBansHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		actorID, _ := auth.GetUserIDFromContext(ctx)
		if !chatIsStaff(ctx, dbpool, actorID) {
			http.Error(w, "Solo el equipo puede gestionar baneos de chat", http.StatusForbidden)
			return
		}
		switch r.Method {
		case http.MethodGet:
			rows, err := dbpool.Query(ctx, `SELECT user_id, user_name, date_time, ip FROM chat_bans ORDER BY date_time DESC`)
			if err != nil {
				http.Error(w, "Error al consultar baneos", http.StatusInternalServerError)
				return
			}
			defer rows.Close()
			list := []map[string]any{}
			for rows.Next() {
				var userID int64
				var name, ip string
				var at time.Time
				if err := rows.Scan(&userID, &name, &at, &ip); err != nil {
					http.Error(w, "Error al leer baneos", http.StatusInternalServerError)
					return
				}
				list = append(list, map[string]any{
					"user_id": userID, "username": name, "date_time": at, "ip": ip,
				})
			}
			writeJSON(w, http.StatusOK, list)
		case http.MethodPost:
			var req struct {
				UserID int64 `json:"user_id"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.UserID <= 0 {
				http.Error(w, "ID de usuario inválido", http.StatusBadRequest)
				return
			}
			var name string
			if err := dbpool.QueryRow(ctx, `SELECT username FROM users WHERE id = $1`, req.UserID).Scan(&name); err != nil {
				http.Error(w, "Usuario no encontrado", http.StatusNotFound)
				return
			}
			if _, err := dbpool.Exec(ctx, `INSERT INTO chat_bans (user_id, user_name, ip)
				VALUES ($1,$2,$3) ON CONFLICT (user_id) DO NOTHING`, req.UserID, name, chatIP(r)); err != nil {
				http.Error(w, "Error al banear del chat", http.StatusInternalServerError)
				return
			}
			_, _ = dbpool.Exec(ctx, `DELETE FROM chat_online WHERE user_id = $1`, req.UserID)
			writeJSON(w, http.StatusCreated, map[string]any{"user_id": req.UserID, "username": name})
		}
	}
}

// ChatUnbanHandler levanta un baneo de chat (solo staff).
func ChatUnbanHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		actorID, _ := auth.GetUserIDFromContext(ctx)
		if !chatIsStaff(ctx, dbpool, actorID) {
			http.Error(w, "Solo el equipo puede gestionar baneos de chat", http.StatusForbidden)
			return
		}
		userID, err := strconv.ParseInt(mux.Vars(r)["userID"], 10, 64)
		if err != nil {
			http.Error(w, "ID inválido", http.StatusBadRequest)
			return
		}
		if _, err := dbpool.Exec(ctx, `DELETE FROM chat_bans WHERE user_id = $1`, userID); err != nil {
			http.Error(w, "Error al levantar el baneo", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"unbanned": userID})
	}
}

// ChatInvitationsHandler gestiona invitaciones a canales privados (chat_invitations).
func ChatInvitationsHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID, _ := auth.GetUserIDFromContext(ctx)
		switch r.Method {
		case http.MethodGet:
			showAll := r.URL.Query().Get("all") == "1" && chatIsStaff(ctx, dbpool, userID)
			var rows pgx.Rows
			var err error
			if showAll {
				rows, err = dbpool.Query(ctx, `SELECT i.user_id, u.username, i.channel, i.date_time
					FROM chat_invitations i JOIN users u ON u.id = i.user_id ORDER BY i.date_time DESC`)
			} else {
				rows, err = dbpool.Query(ctx, `SELECT i.user_id, u.username, i.channel, i.date_time
					FROM chat_invitations i JOIN users u ON u.id = i.user_id WHERE i.user_id = $1`, userID)
			}
			if err != nil {
				http.Error(w, "Error al consultar invitaciones", http.StatusInternalServerError)
				return
			}
			defer rows.Close()
			list := []map[string]any{}
			for rows.Next() {
				var uid int64
				var name string
				var channel int
				var at time.Time
				if err := rows.Scan(&uid, &name, &channel, &at); err != nil {
					http.Error(w, "Error al leer invitaciones", http.StatusInternalServerError)
					return
				}
				list = append(list, map[string]any{
					"user_id": uid, "username": name, "channel": channel, "date_time": at,
				})
			}
			writeJSON(w, http.StatusOK, list)
		case http.MethodPost:
			if !chatIsStaff(ctx, dbpool, userID) {
				http.Error(w, "Solo el equipo puede invitar a canales", http.StatusForbidden)
				return
			}
			var req struct {
				UserID  int64 `json:"user_id"`
				Channel int   `json:"channel"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.UserID <= 0 || req.Channel < 2 || req.Channel > 10 {
				http.Error(w, "Usuario o canal inválido (canales privados 2-10)", http.StatusBadRequest)
				return
			}
			if _, err := dbpool.Exec(ctx, `INSERT INTO chat_invitations (user_id, channel) VALUES ($1,$2)
				ON CONFLICT (user_id, channel) DO UPDATE SET date_time = NOW()`, req.UserID, req.Channel); err != nil {
				http.Error(w, "Error al crear invitación", http.StatusInternalServerError)
				return
			}
			writeJSON(w, http.StatusCreated, map[string]any{"user_id": req.UserID, "channel": req.Channel})
		case http.MethodDelete:
			channel, _ := strconv.Atoi(mux.Vars(r)["channel"])
			target := userID
			if staff := r.URL.Query().Get("user_id"); staff != "" && chatIsStaff(ctx, dbpool, userID) {
				if parsed, err := strconv.ParseInt(staff, 10, 64); err == nil {
					target = parsed
				}
			}
			if channel < 1 {
				http.Error(w, "Canal inválido", http.StatusBadRequest)
				return
			}
			if _, err := dbpool.Exec(ctx, `DELETE FROM chat_invitations WHERE user_id = $1 AND channel = $2`, target, channel); err != nil {
				http.Error(w, "Error al eliminar invitación", http.StatusInternalServerError)
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"deleted": channel})
		}
	}
}
