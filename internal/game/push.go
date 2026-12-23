package game

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/auth"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/push"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type pushRow struct {
	ID       int64
	Endpoint string
	P256DH   string
	Auth     string
}

func loadPushSubscriptions(ctx context.Context, q interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}, userID int64) ([]pushRow, error) {
	rows, err := q.Query(ctx, `SELECT id, endpoint, p256dh, auth FROM push_subscriptions WHERE user_id = $1`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []pushRow{}
	for rows.Next() {
		var r pushRow
		if err := rows.Scan(&r.ID, &r.Endpoint, &r.P256DH, &r.Auth); err != nil {
			return nil, err
		}
		list = append(list, r)
	}
	return list, rows.Err()
}

// NotifyUser envía una alerta push VAPID a todos los dispositivos suscritos del
// usuario y limpia los endpoints caducados.
func NotifyUser(ctx context.Context, dbpool *pgxpool.Pool, pm *push.Manager, userID int64, title, body string) {
	if pm == nil {
		return
	}
	subs, err := loadPushSubscriptions(ctx, dbpool, userID)
	if err != nil || len(subs) == 0 {
		return
	}
	payload, err := json.Marshal(map[string]string{
		"title": title, "body": body, "icon": "/images/resources/darkmatter.png",
	})
	if err != nil {
		return
	}
	for _, sub := range subs {
		err := pm.Send(ctx, push.Subscription{Endpoint: sub.Endpoint, P256DH: sub.P256DH, Auth: sub.Auth}, payload)
		if errors.Is(err, push.ErrGone) {
			_, _ = dbpool.Exec(ctx, `DELETE FROM push_subscriptions WHERE id = $1`, sub.ID)
		}
	}
}

// VAPIDPublicKeyHandler expone la clave pública para PushManager.subscribe().
func VAPIDPublicKeyHandler(pm *push.Manager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if pm == nil {
			writeJSON(w, http.StatusOK, map[string]any{"enabled": false, "public_key": ""})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"enabled": true, "public_key": pm.PublicKey(), "subject": "mailto:admin@local",
		})
	}
}

// PushSubscriptionsHandler da de alta, lista y da de baja suscripciones Web Push.
func PushSubscriptionsHandler(dbpool *pgxpool.Pool, pm *push.Manager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID, _ := auth.GetUserIDFromContext(ctx)
		if pm == nil {
			http.Error(w, "Web Push no está configurado", http.StatusServiceUnavailable)
			return
		}
		switch r.Method {
		case http.MethodGet:
			subs, err := loadPushSubscriptions(ctx, dbpool, userID)
			if err != nil {
				http.Error(w, "Error al consultar suscripciones", http.StatusInternalServerError)
				return
			}
			list := make([]map[string]any, 0, len(subs))
			for _, s := range subs {
				list = append(list, map[string]any{"id": s.ID, "endpoint": s.Endpoint})
			}
			writeJSON(w, http.StatusOK, list)
		case http.MethodPost:
			var req struct {
				Endpoint string `json:"endpoint"`
				Keys     struct {
					P256DH string `json:"p256dh"`
					Auth   string `json:"auth"`
				} `json:"keys"`
				P256DH string `json:"p256dh"`
				Auth   string `json:"auth"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, "Cuerpo inválido", http.StatusBadRequest)
				return
			}
			p256dh, authSecret := req.Keys.P256DH, req.Keys.Auth
			if p256dh == "" {
				p256dh = req.P256DH
			}
			if authSecret == "" {
				authSecret = req.Auth
			}
			if !strings.HasPrefix(req.Endpoint, "https://") && !strings.HasPrefix(req.Endpoint, "http://") {
				http.Error(w, "Endpoint inválido", http.StatusBadRequest)
				return
			}
			if p256dh == "" || authSecret == "" {
				http.Error(w, "Faltan claves p256dh/auth", http.StatusBadRequest)
				return
			}
			var id int64
			err := dbpool.QueryRow(ctx, `INSERT INTO push_subscriptions (user_id, endpoint, p256dh, auth)
				VALUES ($1,$2,$3,$4)
				ON CONFLICT (user_id, endpoint) DO UPDATE SET p256dh = EXCLUDED.p256dh, auth = EXCLUDED.auth
				RETURNING id`, userID, req.Endpoint, p256dh, authSecret).Scan(&id)
			if err != nil {
				http.Error(w, "Error al guardar suscripción", http.StatusInternalServerError)
				return
			}
			writeJSON(w, http.StatusCreated, map[string]any{"id": id, "endpoint": req.Endpoint})
		case http.MethodDelete:
			var req struct {
				Endpoint string `json:"endpoint"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			endpoint := req.Endpoint
			if endpoint == "" {
				endpoint = r.URL.Query().Get("endpoint")
			}
			if endpoint == "" {
				if _, err := dbpool.Exec(ctx, `DELETE FROM push_subscriptions WHERE user_id = $1`, userID); err != nil {
					http.Error(w, "Error al borrar suscripciones", http.StatusInternalServerError)
					return
				}
				writeJSON(w, http.StatusOK, map[string]any{"deleted": "all"})
				return
			}
			tag, err := dbpool.Exec(ctx, `DELETE FROM push_subscriptions WHERE user_id = $1 AND endpoint = $2`,
				userID, endpoint)
			if err != nil {
				http.Error(w, "Error al borrar suscripción", http.StatusInternalServerError)
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"deleted": tag.RowsAffected()})
		}
	}
}

// PushTestHandler envía una notificación de prueba a las suscripciones del usuario.
func PushTestHandler(dbpool *pgxpool.Pool, pm *push.Manager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID, _ := auth.GetUserIDFromContext(ctx)
		if pm == nil {
			http.Error(w, "Web Push no está configurado", http.StatusServiceUnavailable)
			return
		}
		subs, err := loadPushSubscriptions(ctx, dbpool, userID)
		if err != nil {
			http.Error(w, "Error al consultar suscripciones", http.StatusInternalServerError)
			return
		}
		if len(subs) == 0 {
			http.Error(w, "No tienes dispositivos suscritos", http.StatusBadRequest)
			return
		}
		payload, _ := json.Marshal(map[string]string{
			"title": "2MOONS: Second Genesis", "body": "Canal push VAPID operativo.",
		})
		sent := 0
		for _, sub := range subs {
			err := pm.Send(ctx, push.Subscription{Endpoint: sub.Endpoint, P256DH: sub.P256DH, Auth: sub.Auth}, payload)
			if errors.Is(err, push.ErrGone) {
				_, _ = dbpool.Exec(ctx, `DELETE FROM push_subscriptions WHERE id = $1`, sub.ID)
				continue
			}
			if err == nil {
				sent++
			}
		}
		writeJSON(w, http.StatusOK, map[string]any{"sent": sent, "subscriptions": len(subs)})
	}
}
