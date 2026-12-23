package game

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/auth"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/config"
	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

type userMeta struct {
	ID       int64
	Username string
	Role     int
}

func loadUserMeta(ctx context.Context, dbpool *pgxpool.Pool, userID int64) (userMeta, error) {
	var m userMeta
	err := dbpool.QueryRow(ctx, `SELECT id, username, auth_level FROM users WHERE id = $1`, userID).
		Scan(&m.ID, &m.Username, &m.Role)
	return m, err
}

// ChatHandler: GET /api/chat?channel=1 devuelve los últimos mensajes del chat
// global; POST publica uno nuevo (ShowChatPage).
func ChatHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, _ := auth.GetUserIDFromContext(r.Context())
		s := config.SettingsSnapshot()
		meta0, _ := loadUserMeta(r.Context(), dbpool, userID)
		isStaff := meta0.Role >= 2
		if s.ChatClosed && !isStaff {
			http.Error(w, "El chat está cerrado por administración", http.StatusForbidden)
			return
		}
		switch r.Method {
		case http.MethodGet:
			channel, _ := strconv.Atoi(r.URL.Query().Get("channel"))
			if channel < 1 || channel > 10 {
				channel = 1
			}
			if !s.ChatAllowChan && channel != 1 && !isStaff {
				http.Error(w, "Los canales privados están desactivados", http.StatusForbidden)
				return
			}
			if channel < 1 || channel > 10 {
				channel = 1
			}
			if meta, err := loadUserMeta(r.Context(), dbpool, userID); err == nil {
				touchChatOnline(r.Context(), dbpool, meta, channel, r)
			}
			limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
			if limit < 1 || limit > 200 {
				limit = 100
			}
			rows, err := dbpool.Query(r.Context(), `SELECT id, user_id, username, role, channel, text, created_at
				FROM chat_messages WHERE channel = $1 ORDER BY id DESC LIMIT $2`, channel, limit)
			if err != nil {
				http.Error(w, "Error al consultar el chat", http.StatusInternalServerError)
				return
			}
			defer rows.Close()
			type msg struct {
				ID        int64     `json:"id"`
				UserID    int64     `json:"user_id"`
				Username  string    `json:"username"`
				Role      int       `json:"role"`
				Channel   int       `json:"channel"`
				Text      string    `json:"text"`
				CreatedAt time.Time `json:"created_at"`
			}
			list := make([]msg, 0)
			for rows.Next() {
				var m msg
				if err := rows.Scan(&m.ID, &m.UserID, &m.Username, &m.Role, &m.Channel, &m.Text, &m.CreatedAt); err != nil {
					http.Error(w, "Error al leer el chat", http.StatusInternalServerError)
					return
				}
				list = append(list, m)
			}
			// Devolver en orden cronológico.
			for i, j := 0, len(list)-1; i < j; i, j = i+1, j-1 {
				list[i], list[j] = list[j], list[i]
			}
			writeJSON(w, http.StatusOK, list)
		case http.MethodPost:
			meta, err := loadUserMeta(r.Context(), dbpool, userID)
			if err != nil {
				http.Error(w, "Usuario no encontrado", http.StatusNotFound)
				return
			}
			var req struct {
				Channel int    `json:"channel"`
				Text    string `json:"text"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, "Cuerpo inválido", http.StatusBadRequest)
				return
			}
			req.Text = strings.TrimSpace(req.Text)
			if len(req.Text) < 1 || len(req.Text) > 500 {
				http.Error(w, "Mensaje inválido (1-500 caracteres)", http.StatusBadRequest)
				return
			}
			if req.Channel < 1 || req.Channel > 10 {
				req.Channel = 1
			}
			if !s.ChatAllowMes && !isStaff {
				http.Error(w, "El envío de mensajes está desactivado", http.StatusForbidden)
				return
			}
			if !s.ChatLogMessage {
				http.Error(w, "El registro de mensajes del chat está desactivado", http.StatusForbidden)
				return
			}
			if chatIsBanned(r.Context(), dbpool, userID) {
				http.Error(w, "Estás baneado del chat", http.StatusForbidden)
				return
			}
			if !chatCanAccessChannel(r.Context(), dbpool, userID, req.Channel, meta.Role) {
				http.Error(w, "Necesitas una invitación para este canal", http.StatusForbidden)
				return
			}
			touchChatOnline(r.Context(), dbpool, meta, req.Channel, r)
			var id int64
			var created time.Time
			if err := dbpool.QueryRow(r.Context(), `INSERT INTO chat_messages
				(user_id, username, role, channel, text) VALUES ($1,$2,$3,$4,$5) RETURNING id, created_at`,
				meta.ID, meta.Username, meta.Role, req.Channel, req.Text).Scan(&id, &created); err != nil {
				http.Error(w, "Error al publicar el mensaje", http.StatusInternalServerError)
				return
			}
			writeJSON(w, http.StatusCreated, map[string]any{
				"id": id, "user_id": meta.ID, "username": meta.Username, "role": meta.Role,
				"channel": req.Channel, "text": req.Text, "created_at": created,
			})
		}
	}
}

// BuddiesHandler: GET lista amigos/solicitudes; POST envía (o acepta si hay
// una solicitud recíproca) una solicitud de amistad (ShowBuddyListPage).
func BuddiesHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, _ := auth.GetUserIDFromContext(r.Context())
		if r.Method == http.MethodGet {
			rows, err := dbpool.Query(r.Context(), `SELECT b.id, b.sender, b.owner, b.status,
				s.username, o.username
				FROM buddy b
				JOIN users s ON s.id = b.sender
				JOIN users o ON o.id = b.owner
				WHERE b.sender = $1 OR b.owner = $1
				ORDER BY b.id DESC LIMIT 200`, userID)
			if err != nil {
				http.Error(w, "Error al consultar amigos", http.StatusInternalServerError)
				return
			}
			defer rows.Close()
			type entry struct {
				ID        int64  `json:"id"`
				UserID    int64  `json:"user_id"`
				Username  string `json:"username"`
				Status    string `json:"status"`
				Direction string `json:"direction"`
			}
			friends := make([]entry, 0)
			incoming := make([]entry, 0)
			outgoing := make([]entry, 0)
			for rows.Next() {
				var id, sender, owner int64
				var status, senderName, ownerName string
				if err := rows.Scan(&id, &sender, &owner, &status, &senderName, &ownerName); err != nil {
					http.Error(w, "Error al leer amigos", http.StatusInternalServerError)
					return
				}
				if status == "accepted" {
					otherID, otherName := owner, ownerName
					if owner == userID {
						otherID, otherName = sender, senderName
					}
					friends = append(friends, entry{id, otherID, otherName, status, "friend"})
				} else if owner == userID {
					incoming = append(incoming, entry{id, sender, senderName, status, "incoming"})
				} else {
					outgoing = append(outgoing, entry{id, owner, ownerName, status, "outgoing"})
				}
			}
			writeJSON(w, http.StatusOK, map[string]any{
				"friends": friends, "incoming": incoming, "outgoing": outgoing,
			})
			return
		}
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			UserID int64 `json:"user_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.UserID <= 0 {
			http.Error(w, "Cuerpo inválido", http.StatusBadRequest)
			return
		}
		if req.UserID == userID {
			http.Error(w, "No puedes añadirte a ti mismo", http.StatusBadRequest)
			return
		}
		var targetName string
		if err := dbpool.QueryRow(r.Context(), `SELECT username FROM users WHERE id = $1`, req.UserID).Scan(&targetName); err != nil {
			http.Error(w, "Usuario no encontrado", http.StatusNotFound)
			return
		}
		// ¿Existe ya una relación en cualquier dirección?
		var existingID int64
		var sender int64
		var status string
		err := dbpool.QueryRow(r.Context(), `SELECT id, sender, status FROM buddy
			WHERE (sender = $1 AND owner = $2) OR (sender = $2 AND owner = $1)
			ORDER BY id LIMIT 1`, userID, req.UserID).Scan(&existingID, &sender, &status)
		if err == nil {
			if status == "accepted" {
				writeJSON(w, http.StatusOK, map[string]any{"id": existingID, "status": "accepted", "user_id": req.UserID})
				return
			}
			// Solicitud recíproca: se acepta automáticamente.
			if sender == req.UserID {
				if _, err := dbpool.Exec(r.Context(), `UPDATE buddy SET status = 'accepted' WHERE id = $1`, existingID); err != nil {
					http.Error(w, "Error al aceptar la solicitud", http.StatusInternalServerError)
					return
				}
				writeJSON(w, http.StatusOK, map[string]any{"id": existingID, "status": "accepted", "user_id": req.UserID})
				return
			}
			http.Error(w, "Ya existe una solicitud pendiente", http.StatusConflict)
			return
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "Error al consultar amigos", http.StatusInternalServerError)
			return
		}
		var id int64
		if err := dbpool.QueryRow(r.Context(), `INSERT INTO buddy (sender, owner, status)
			VALUES ($1, $2, 'pending') RETURNING id`, userID, req.UserID).Scan(&id); err != nil {
			http.Error(w, "Error al crear la solicitud", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{
			"id": id, "status": "pending", "user_id": req.UserID, "username": targetName,
		})
	}
}

// AcceptBuddyHandler acepta una solicitud de amistad recibida.
func AcceptBuddyHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, _ := auth.GetUserIDFromContext(r.Context())
		id, err := strconv.ParseInt(mux.Vars(r)["id"], 10, 64)
		if err != nil {
			http.Error(w, "ID inválido", http.StatusBadRequest)
			return
		}
		tag, err := dbpool.Exec(r.Context(), `UPDATE buddy SET status = 'accepted'
			WHERE id = $1 AND owner = $2 AND status = 'pending'`, id, userID)
		if err != nil {
			http.Error(w, "Error al aceptar la solicitud", http.StatusInternalServerError)
			return
		}
		if tag.RowsAffected() == 0 {
			http.Error(w, "Solicitud no encontrada", http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// DeleteBuddyHandler elimina un amigo o rechaza/cancela una solicitud.
func DeleteBuddyHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, _ := auth.GetUserIDFromContext(r.Context())
		id, err := strconv.ParseInt(mux.Vars(r)["id"], 10, 64)
		if err != nil {
			http.Error(w, "ID inválido", http.StatusBadRequest)
			return
		}
		tag, err := dbpool.Exec(r.Context(), `DELETE FROM buddy
			WHERE id = $1 AND (sender = $2 OR owner = $2)`, id, userID)
		if err != nil {
			http.Error(w, "Error al eliminar", http.StatusInternalServerError)
			return
		}
		if tag.RowsAffected() == 0 {
			http.Error(w, "Registro no encontrado", http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// TicketsHandler lista (GET) y crea (POST) tickets de soporte.
func TicketsHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, _ := auth.GetUserIDFromContext(r.Context())
		meta, err := loadUserMeta(r.Context(), dbpool, userID)
		if err != nil {
			http.Error(w, "Usuario no encontrado", http.StatusNotFound)
			return
		}
		if r.Method == http.MethodGet {
			rows, err := dbpool.Query(r.Context(), `SELECT t.id, t.owner_id, u.username, t.category, t.subject,
				t.status, t.created_at, t.updated_at,
				(SELECT COUNT(*) FROM ticket_answers a WHERE a.ticket_id = t.id)
				FROM tickets t JOIN users u ON u.id = t.owner_id
				WHERE ($1 >= 2 OR t.owner_id = $2)
				ORDER BY t.updated_at DESC LIMIT 200`, meta.Role, userID)
			if err != nil {
				http.Error(w, "Error al consultar tickets", http.StatusInternalServerError)
				return
			}
			defer rows.Close()
			type ticket struct {
				ID          int64     `json:"id"`
				OwnerID     int64     `json:"owner_id"`
				OwnerName   string    `json:"owner_name"`
				Category    string    `json:"category"`
				Subject     string    `json:"subject"`
				Status      string    `json:"status"`
				CreatedAt   time.Time `json:"created_at"`
				UpdatedAt   time.Time `json:"updated_at"`
				AnswerCount int64     `json:"answer_count"`
			}
			list := make([]ticket, 0)
			for rows.Next() {
				var t ticket
				if err := rows.Scan(&t.ID, &t.OwnerID, &t.OwnerName, &t.Category, &t.Subject,
					&t.Status, &t.CreatedAt, &t.UpdatedAt, &t.AnswerCount); err != nil {
					http.Error(w, "Error al leer tickets", http.StatusInternalServerError)
					return
				}
				list = append(list, t)
			}
			writeJSON(w, http.StatusOK, list)
			return
		}
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			Category string `json:"category"`
			Subject  string `json:"subject"`
			Message  string `json:"message"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Cuerpo inválido", http.StatusBadRequest)
			return
		}
		req.Subject = strings.TrimSpace(req.Subject)
		req.Message = strings.TrimSpace(req.Message)
		req.Category = strings.TrimSpace(req.Category)
		if req.Category == "" {
			req.Category = "general"
		}
		if len(req.Subject) < 1 || len(req.Subject) > 200 || len(req.Message) < 1 || len(req.Message) > 5000 {
			http.Error(w, "Asunto (1-200) y mensaje (1-5000) obligatorios", http.StatusBadRequest)
			return
		}
		tx, err := dbpool.Begin(r.Context())
		if err != nil {
			http.Error(w, "Error al iniciar la transacción", http.StatusInternalServerError)
			return
		}
		defer tx.Rollback(r.Context())
		var ticketID int64
		if err := tx.QueryRow(r.Context(), `INSERT INTO tickets (owner_id, category, subject)
			VALUES ($1, $2, $3) RETURNING id`, userID, req.Category, req.Subject).Scan(&ticketID); err != nil {
			http.Error(w, "Error al crear el ticket", http.StatusInternalServerError)
			return
		}
		if _, err := tx.Exec(r.Context(), `INSERT INTO ticket_answers (ticket_id, owner_id, owner_name, message, is_staff)
			VALUES ($1, $2, $3, $4, FALSE)`, ticketID, userID, meta.Username, req.Message); err != nil {
			http.Error(w, "Error al guardar el mensaje", http.StatusInternalServerError)
			return
		}
		if err := tx.Commit(r.Context()); err != nil {
			http.Error(w, "Error al guardar el ticket", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{
			"id": ticketID, "category": req.Category, "subject": req.Subject, "status": "open",
		})
	}
}

// ticketAccess devuelve el ticket si el usuario es propietario o admin.
func ticketAccess(ctx context.Context, dbpool *pgxpool.Pool, ticketID, userID int64, role int) (string, bool, error) {
	var status string
	var ownerID int64
	err := dbpool.QueryRow(ctx, `SELECT owner_id, status FROM tickets WHERE id = $1`, ticketID).Scan(&ownerID, &status)
	if err != nil {
		return "", false, err
	}
	if ownerID != userID && role < 2 {
		return "", false, nil
	}
	return status, true, nil
}

// TicketDetailHandler devuelve un ticket con sus respuestas.
func TicketDetailHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, _ := auth.GetUserIDFromContext(r.Context())
		meta, err := loadUserMeta(r.Context(), dbpool, userID)
		if err != nil {
			http.Error(w, "Usuario no encontrado", http.StatusNotFound)
			return
		}
		ticketID, err := strconv.ParseInt(mux.Vars(r)["id"], 10, 64)
		if err != nil {
			http.Error(w, "ID inválido", http.StatusBadRequest)
			return
		}
		status, ok, err := ticketAccess(r.Context(), dbpool, ticketID, userID, meta.Role)
		if err != nil {
			http.Error(w, "Ticket no encontrado", http.StatusNotFound)
			return
		}
		if !ok {
			http.Error(w, "Sin permiso", http.StatusForbidden)
			return
		}
		var t struct {
			ID        int64     `json:"id"`
			OwnerID   int64     `json:"owner_id"`
			OwnerName string    `json:"owner_name"`
			Category  string    `json:"category"`
			Subject   string    `json:"subject"`
			Status    string    `json:"status"`
			CreatedAt time.Time `json:"created_at"`
			UpdatedAt time.Time `json:"updated_at"`
		}
		if err := dbpool.QueryRow(r.Context(), `SELECT t.id, t.owner_id, u.username, t.category, t.subject,
			t.status, t.created_at, t.updated_at
			FROM tickets t JOIN users u ON u.id = t.owner_id WHERE t.id = $1`, ticketID).
			Scan(&t.ID, &t.OwnerID, &t.OwnerName, &t.Category, &t.Subject, &t.Status, &t.CreatedAt, &t.UpdatedAt); err != nil {
			http.Error(w, "Ticket no encontrado", http.StatusNotFound)
			return
		}
		t.Status = status
		rows, err := dbpool.Query(r.Context(), `SELECT id, owner_id, owner_name, message, is_staff, created_at
			FROM ticket_answers WHERE ticket_id = $1 ORDER BY id`, ticketID)
		if err != nil {
			http.Error(w, "Error al consultar respuestas", http.StatusInternalServerError)
			return
		}
		defer rows.Close()
		type answer struct {
			ID        int64     `json:"id"`
			OwnerID   int64     `json:"owner_id"`
			OwnerName string    `json:"owner_name"`
			Message   string    `json:"message"`
			IsStaff   bool      `json:"is_staff"`
			CreatedAt time.Time `json:"created_at"`
		}
		answers := make([]answer, 0)
		for rows.Next() {
			var a answer
			if err := rows.Scan(&a.ID, &a.OwnerID, &a.OwnerName, &a.Message, &a.IsStaff, &a.CreatedAt); err != nil {
				http.Error(w, "Error al leer respuestas", http.StatusInternalServerError)
				return
			}
			answers = append(answers, a)
		}
		writeJSON(w, http.StatusOK, map[string]any{"ticket": t, "answers": answers})
	}
}

// TicketAnswerHandler añade una respuesta a un ticket.
func TicketAnswerHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, _ := auth.GetUserIDFromContext(r.Context())
		meta, err := loadUserMeta(r.Context(), dbpool, userID)
		if err != nil {
			http.Error(w, "Usuario no encontrado", http.StatusNotFound)
			return
		}
		ticketID, err := strconv.ParseInt(mux.Vars(r)["id"], 10, 64)
		if err != nil {
			http.Error(w, "ID inválido", http.StatusBadRequest)
			return
		}
		status, ok, err := ticketAccess(r.Context(), dbpool, ticketID, userID, meta.Role)
		if err != nil {
			http.Error(w, "Ticket no encontrado", http.StatusNotFound)
			return
		}
		if !ok {
			http.Error(w, "Sin permiso", http.StatusForbidden)
			return
		}
		if status == "closed" {
			http.Error(w, "El ticket está cerrado", http.StatusBadRequest)
			return
		}
		var req struct {
			Message string `json:"message"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Cuerpo inválido", http.StatusBadRequest)
			return
		}
		req.Message = strings.TrimSpace(req.Message)
		if len(req.Message) < 1 || len(req.Message) > 5000 {
			http.Error(w, "Mensaje inválido", http.StatusBadRequest)
			return
		}
		var id int64
		if err := dbpool.QueryRow(r.Context(), `INSERT INTO ticket_answers
			(ticket_id, owner_id, owner_name, message, is_staff) VALUES ($1,$2,$3,$4,$5) RETURNING id`,
			ticketID, meta.ID, meta.Username, req.Message, meta.Role >= 1).Scan(&id); err != nil {
			http.Error(w, "Error al responder", http.StatusInternalServerError)
			return
		}
		dbpool.Exec(r.Context(), `UPDATE tickets SET updated_at = NOW() WHERE id = $1`, ticketID)
		writeJSON(w, http.StatusCreated, map[string]any{"id": id, "is_staff": meta.Role >= 1})
	}
}

// TicketCloseHandler cierra un ticket (propietario o admin).
func TicketCloseHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, _ := auth.GetUserIDFromContext(r.Context())
		meta, err := loadUserMeta(r.Context(), dbpool, userID)
		if err != nil {
			http.Error(w, "Usuario no encontrado", http.StatusNotFound)
			return
		}
		ticketID, err := strconv.ParseInt(mux.Vars(r)["id"], 10, 64)
		if err != nil {
			http.Error(w, "ID inválido", http.StatusBadRequest)
			return
		}
		_, ok, err := ticketAccess(r.Context(), dbpool, ticketID, userID, meta.Role)
		if err != nil {
			http.Error(w, "Ticket no encontrado", http.StatusNotFound)
			return
		}
		if !ok {
			http.Error(w, "Sin permiso", http.StatusForbidden)
			return
		}
		if _, err := dbpool.Exec(r.Context(), `UPDATE tickets SET status = 'closed', updated_at = NOW() WHERE id = $1`, ticketID); err != nil {
			http.Error(w, "Error al cerrar el ticket", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// upsertRecord guarda el récord histórico de nivel/unidades de un usuario.
func upsertRecord(ctx context.Context, tx pgx.Tx, userID int64, elementID int, level int64) error {
	_, err := tx.Exec(ctx, `INSERT INTO records (user_id, element_id, level, updated_at)
		VALUES ($1, $2, $3, NOW())
		ON CONFLICT (user_id, element_id) DO UPDATE
		SET level = GREATEST(records.level, EXCLUDED.level), updated_at = NOW()`,
		userID, elementID, level)
	return err
}

// RecordsHandler devuelve el top 10 de récords por elemento (ShowRecordsPage).
func RecordsHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rows, err := dbpool.Query(r.Context(), `SELECT element_id, user_id, username, level FROM (
			SELECT r.element_id, r.user_id, u.username, r.level,
				ROW_NUMBER() OVER (PARTITION BY r.element_id ORDER BY r.level DESC, r.updated_at ASC) AS rn
			FROM records r JOIN users u ON u.id = r.user_id
		) ranked WHERE rn <= 10 ORDER BY element_id, rn`)
		if err != nil {
			http.Error(w, "Error al consultar récords", http.StatusInternalServerError)
			return
		}
		defer rows.Close()
		type record struct {
			ElementID int    `json:"element_id"`
			UserID    int64  `json:"user_id"`
			Username  string `json:"username"`
			Level     int64  `json:"level"`
		}
		list := make([]record, 0)
		for rows.Next() {
			var rec record
			if err := rows.Scan(&rec.ElementID, &rec.UserID, &rec.Username, &rec.Level); err != nil {
				http.Error(w, "Error al leer récords", http.StatusInternalServerError)
				return
			}
			list = append(list, rec)
		}
		writeJSON(w, http.StatusOK, list)
	}
}

// ShortcutsHandler lista (GET) y crea (POST) coordenadas favoritas.
func ShortcutsHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, _ := auth.GetUserIDFromContext(r.Context())
		if r.Method == http.MethodGet {
			rows, err := dbpool.Query(r.Context(), `SELECT id, name, galaxy, system, position, planet_type
				FROM shortcuts WHERE owner_id = $1 ORDER BY id`, userID)
			if err != nil {
				http.Error(w, "Error al consultar atajos", http.StatusInternalServerError)
				return
			}
			defer rows.Close()
			type shortcut struct {
				ID         int64  `json:"id"`
				Name       string `json:"name"`
				Galaxy     int    `json:"galaxy"`
				System     int    `json:"system"`
				Position   int    `json:"position"`
				PlanetType int    `json:"planet_type"`
			}
			list := make([]shortcut, 0)
			for rows.Next() {
				var s shortcut
				if err := rows.Scan(&s.ID, &s.Name, &s.Galaxy, &s.System, &s.Position, &s.PlanetType); err != nil {
					http.Error(w, "Error al leer atajos", http.StatusInternalServerError)
					return
				}
				list = append(list, s)
			}
			writeJSON(w, http.StatusOK, list)
			return
		}
		var req struct {
			Name       string `json:"name"`
			Galaxy     int    `json:"galaxy"`
			System     int    `json:"system"`
			Position   int    `json:"position"`
			PlanetType int    `json:"planet_type"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Cuerpo inválido", http.StatusBadRequest)
			return
		}
		req.Name = strings.TrimSpace(req.Name)
		if len(req.Name) < 1 || len(req.Name) > 64 || req.Galaxy < 1 || req.Galaxy > 9 ||
			req.System < 1 || req.System > 400 || req.Position < 1 || req.Position > 15 {
			http.Error(w, "Atajo inválido", http.StatusBadRequest)
			return
		}
		if req.PlanetType != 1 && req.PlanetType != 3 {
			req.PlanetType = 1
		}
		var id int64
		if err := dbpool.QueryRow(r.Context(), `INSERT INTO shortcuts
			(owner_id, name, galaxy, system, position, planet_type)
			VALUES ($1,$2,$3,$4,$5,$6) RETURNING id`,
			userID, req.Name, req.Galaxy, req.System, req.Position, req.PlanetType).Scan(&id); err != nil {
			http.Error(w, "Error al crear el atajo", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{"id": id, "name": req.Name})
	}
}

// DeleteShortcutHandler borra un atajo propio.
func DeleteShortcutHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, _ := auth.GetUserIDFromContext(r.Context())
		id, err := strconv.ParseInt(mux.Vars(r)["id"], 10, 64)
		if err != nil {
			http.Error(w, "ID inválido", http.StatusBadRequest)
			return
		}
		tag, err := dbpool.Exec(r.Context(), `DELETE FROM shortcuts WHERE id = $1 AND owner_id = $2`, id, userID)
		if err != nil {
			http.Error(w, "Error al borrar el atajo", http.StatusInternalServerError)
			return
		}
		if tag.RowsAffected() == 0 {
			http.Error(w, "Atajo no encontrado", http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// SearchHandler busca jugadores, planetas y alianzas por nombre (ShowSearchPage).
func SearchHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := strings.TrimSpace(r.URL.Query().Get("q"))
		if len(q) < 2 || len(q) > 64 {
			http.Error(w, "Consulta inválida (2-64 caracteres)", http.StatusBadRequest)
			return
		}
		pattern := "%" + q + "%"
		type player struct {
			ID       int64  `json:"id"`
			Username string `json:"username"`
			Alliance string `json:"alliance"`
		}
		type planet struct {
			ID       int64  `json:"id"`
			Name     string `json:"name"`
			Galaxy   int    `json:"galaxy"`
			System   int    `json:"system"`
			Position int    `json:"position"`
			IsMoon   bool   `json:"is_moon"`
		}
		players := make([]player, 0)
		rows, err := dbpool.Query(r.Context(), `SELECT u.id, u.username, COALESCE(a.tag, '')
			FROM users u LEFT JOIN alliances a ON a.id = u.alliance_id
			WHERE u.username ILIKE $1 AND u.username <> 'Renegados' ORDER BY u.id LIMIT 25`, pattern)
		if err != nil {
			http.Error(w, "Error en la búsqueda", http.StatusInternalServerError)
			return
		}
		for rows.Next() {
			var p player
			if err := rows.Scan(&p.ID, &p.Username, &p.Alliance); err != nil {
				rows.Close()
				http.Error(w, "Error en la búsqueda", http.StatusInternalServerError)
				return
			}
			players = append(players, p)
		}
		rows.Close()

		planets := make([]planet, 0)
		rows, err = dbpool.Query(r.Context(), `SELECT id, name, galaxy, system, position, is_moon
			FROM planets WHERE name ILIKE $1 ORDER BY id LIMIT 25`, pattern)
		if err != nil {
			http.Error(w, "Error en la búsqueda", http.StatusInternalServerError)
			return
		}
		for rows.Next() {
			var p planet
			if err := rows.Scan(&p.ID, &p.Name, &p.Galaxy, &p.System, &p.Position, &p.IsMoon); err != nil {
				rows.Close()
				http.Error(w, "Error en la búsqueda", http.StatusInternalServerError)
				return
			}
			planets = append(planets, p)
		}
		rows.Close()
		type allianceResult struct {
			ID      int64  `json:"id"`
			Name    string `json:"name"`
			Tag     string `json:"tag"`
			Members int    `json:"members"`
		}
		alliances := make([]allianceResult, 0)
		rows, err = dbpool.Query(r.Context(), `SELECT id, name, tag,
			(SELECT COUNT(*) FROM users u WHERE u.alliance_id = alliances.id)
			FROM alliances WHERE name ILIKE $1 OR tag ILIKE $1 ORDER BY id LIMIT 25`, pattern)
		if err != nil {
			http.Error(w, "Error en la búsqueda", http.StatusInternalServerError)
			return
		}
		for rows.Next() {
			var a allianceResult
			if err := rows.Scan(&a.ID, &a.Name, &a.Tag, &a.Members); err != nil {
				rows.Close()
				http.Error(w, "Error en la búsqueda", http.StatusInternalServerError)
				return
			}
			alliances = append(alliances, a)
		}
		rows.Close()
		writeJSON(w, http.StatusOK, map[string]any{"players": players, "planets": planets, "alliances": alliances})
	}
}

// PlayerCardHandler devuelve la ficha pública de un comandante (ShowPlayerCardPage).
func PlayerCardHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(mux.Vars(r)["id"], 10, 64)
		if err != nil {
			http.Error(w, "ID inválido", http.StatusBadRequest)
			return
		}
		var card struct {
			ID           int64     `json:"id"`
			Username     string    `json:"username"`
			AllianceID   *int64    `json:"alliance_id"`
			AllianceTag  string    `json:"alliance_tag"`
			AllianceName string    `json:"alliance_name"`
			Planets      int64     `json:"planets"`
			Moons        int64     `json:"moons"`
			CreatedAt    time.Time `json:"created_at"`
			LastLogin    time.Time `json:"last_login"`
			VacationMode bool      `json:"vacation_mode"`
		}
		err = dbpool.QueryRow(r.Context(), `SELECT u.id, u.username, u.alliance_id,
			COALESCE(a.tag, ''), COALESCE(a.name, ''), u.created_at, u.last_login, u.vacation_mode,
			(SELECT COUNT(*) FROM planets p WHERE p.user_id = u.id AND p.planet_type = 1),
			(SELECT COUNT(*) FROM planets p WHERE p.user_id = u.id AND p.planet_type = 3)
			FROM users u LEFT JOIN alliances a ON a.id = u.alliance_id
			WHERE u.id = $1 AND u.username <> 'Renegados'`, id).
			Scan(&card.ID, &card.Username, &card.AllianceID, &card.AllianceTag, &card.AllianceName,
				&card.CreatedAt, &card.LastLogin, &card.VacationMode, &card.Planets, &card.Moons)
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "Comandante no encontrado", http.StatusNotFound)
			return
		}
		if err != nil {
			http.Error(w, "Error al consultar el comandante", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, card)
	}
}

// AccountSettingsHandler lee o actualiza las preferencias de cuenta.
func AccountSettingsHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, _ := auth.GetUserIDFromContext(r.Context())
		if r.Method == http.MethodGet {
			var s struct {
				Username    string  `json:"username"`
				Email       string  `json:"email"`
				Lang        string  `json:"lang"`
				Theme       string  `json:"theme"`
				SpyCount    int     `json:"spy_count"`
				Vacation    bool    `json:"vacation_mode"`
				VacationEnd *string `json:"vacation_until"`
			}
			if err := dbpool.QueryRow(r.Context(), `SELECT username, email, lang, theme, spy_count,
				vacation_mode, vacation_until::text FROM users WHERE id = $1`, userID).
				Scan(&s.Username, &s.Email, &s.Lang, &s.Theme, &s.SpyCount, &s.Vacation, &s.VacationEnd); err != nil {
				http.Error(w, "Usuario no encontrado", http.StatusNotFound)
				return
			}
			writeJSON(w, http.StatusOK, s)
			return
		}
		if r.Method != http.MethodPut {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			Email    *string `json:"email"`
			Lang     *string `json:"lang"`
			Theme    *string `json:"theme"`
			SpyCount *int    `json:"spy_count"`
			Vacation *bool   `json:"vacation_mode"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Cuerpo inválido", http.StatusBadRequest)
			return
		}
		if req.Email != nil {
			email := strings.TrimSpace(*req.Email)
			if len(email) < 5 || len(email) > 64 || !strings.Contains(email, "@") {
				http.Error(w, "Email inválido", http.StatusBadRequest)
				return
			}
			req.Email = &email
		}
		if req.Lang != nil && len(*req.Lang) > 8 {
			http.Error(w, "Idioma inválido", http.StatusBadRequest)
			return
		}
		if req.Theme != nil && len(*req.Theme) > 32 {
			http.Error(w, "Tema inválido", http.StatusBadRequest)
			return
		}
		if req.SpyCount != nil && (*req.SpyCount < 1 || *req.SpyCount > 1000) {
			http.Error(w, "Número de sondas inválido", http.StatusBadRequest)
			return
		}
		tx, err := dbpool.Begin(r.Context())
		if err != nil {
			http.Error(w, "Error al actualizar", http.StatusInternalServerError)
			return
		}
		defer tx.Rollback(r.Context())
		if _, err := tx.Exec(r.Context(), `UPDATE users SET
			email = COALESCE($1, email), lang = COALESCE($2, lang), theme = COALESCE($3, theme),
			spy_count = COALESCE($4, spy_count) WHERE id = $5`,
			req.Email, req.Lang, req.Theme, req.SpyCount, userID); err != nil {
			http.Error(w, "Error al actualizar (¿email duplicado?)", http.StatusConflict)
			return
		}
		if req.Vacation != nil {
			if *req.Vacation {
				var activeFleets int
				tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM fleets WHERE user_id = $1 AND status <> 'done'`, userID).Scan(&activeFleets)
				if activeFleets > 0 {
					http.Error(w, "No puedes activar el modo vacaciones con flotas en vuelo", http.StatusBadRequest)
					return
				}
				if _, err := tx.Exec(r.Context(), `UPDATE users SET vacation_mode = TRUE,
					vacation_until = NOW() + ($1 * INTERVAL '1 second') WHERE id = $2`,
					config.SettingsSnapshot().VmodeMinTime, userID); err != nil {
					http.Error(w, "Error al activar vacaciones", http.StatusInternalServerError)
					return
				}
			} else {
				if _, err := tx.Exec(r.Context(), `UPDATE users SET vacation_mode = FALSE,
					vacation_until = NULL WHERE id = $1`, userID); err != nil {
					http.Error(w, "Error al desactivar vacaciones", http.StatusInternalServerError)
					return
				}
			}
		}
		if err := tx.Commit(r.Context()); err != nil {
			http.Error(w, "Error al actualizar", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"message": "Preferencias actualizadas"})
	}
}

// ChangePasswordHandler cambia la contraseña verificando la actual.
func ChangePasswordHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, _ := auth.GetUserIDFromContext(r.Context())
		var req struct {
			CurrentPassword string `json:"current_password"`
			NewPassword     string `json:"new_password"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Cuerpo inválido", http.StatusBadRequest)
			return
		}
		if len(req.NewPassword) < 8 || len(req.NewPassword) > 72 {
			http.Error(w, "La nueva contraseña debe tener entre 8 y 72 caracteres", http.StatusBadRequest)
			return
		}
		var hash string
		if err := dbpool.QueryRow(r.Context(), `SELECT password_hash FROM users WHERE id = $1`, userID).Scan(&hash); err != nil {
			http.Error(w, "Usuario no encontrado", http.StatusNotFound)
			return
		}
		if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.CurrentPassword)); err != nil {
			http.Error(w, "Contraseña actual incorrecta", http.StatusUnauthorized)
			return
		}
		newHash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
		if err != nil {
			http.Error(w, "Error al cambiar la contraseña", http.StatusInternalServerError)
			return
		}
		if _, err := dbpool.Exec(r.Context(), `UPDATE users SET password_hash = $1 WHERE id = $2`,
			string(newHash), userID); err != nil {
			http.Error(w, "Error al cambiar la contraseña", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"message": "Contraseña actualizada"})
	}
}
