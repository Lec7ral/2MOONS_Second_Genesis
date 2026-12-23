package server

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"strconv"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/auth"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/config"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/db"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/game"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/push"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/ws"
	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
	"github.com/jackc/pgx/v5/pgxpool"
)

func originAllowed(origin string, allowed []string) bool {
	if origin == "" {
		return true // peticiones no-navegador (tests, herramientas)
	}
	for _, candidate := range allowed {
		if origin == candidate {
			return true
		}
	}
	return false
}

func newUpgrader(allowedOrigins []string) websocket.Upgrader {
	return websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			return originAllowed(r.Header.Get("Origin"), allowedOrigins)
		},
	}
}

func handleWebSocket(hub *ws.Hub, upgrader websocket.Upgrader, w http.ResponseWriter, r *http.Request) {
	tokenString := r.URL.Query().Get("token")
	if tokenString == "" {
		http.Error(w, "token requerido", http.StatusUnauthorized)
		return
	}

	claims := &auth.Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return auth.JwtKey, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))

	if err != nil || !token.Valid {
		http.Error(w, "token inválido", http.StatusUnauthorized)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("Error al actualizar a websocket: %v", err)
		return
	}

	client := &ws.Client{Conn: conn, UserID: claims.UserID}
	hub.Register(client)
	defer hub.Unregister(client)

	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			break
		}
	}
}

// jsonCharset fija charset UTF-8 en respuestas JSON sin tocar cada handler.
type jsonCharset struct {
	http.ResponseWriter
	wroteHeader bool
}

func (w *jsonCharset) WriteHeader(status int) {
	if !w.wroteHeader {
		w.wroteHeader = true
		if w.Header().Get("Content-Type") == "application/json" {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
		}
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *jsonCharset) Write(b []byte) (int, error) {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(b)
}

// Hijack permite que gorilla/websocket upgrade conexiones a través del middleware.
func (w *jsonCharset) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	h, ok := w.ResponseWriter.(http.Hijacker)
	if !ok {
		return nil, nil, http.ErrNotSupported
	}
	return h.Hijack()
}

func (w *jsonCharset) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// cors permite peticiones del frontend desde los orígenes configurados.
func cors(allowedOrigins []string) mux.MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if origin != "" && originAllowed(origin, allowedOrigins) {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Vary", "Origin")
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			}
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(&jsonCharset{ResponseWriter: w}, r)
		})
	}
}

// moduleGuard aplica las banderas MODULE_* del config original (admin exento).
func moduleGuard(dbpool *pgxpool.Pool, id int, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, _ := auth.GetUserIDFromContext(r.Context())
		var level int
		_ = dbpool.QueryRow(r.Context(), `SELECT auth_level FROM users WHERE id = $1`, userID).Scan(&level)
		if !config.IsModuleEnabled(config.SettingsSnapshot(), id, level >= 2) {
			http.Error(w, "Módulo desactivado por administración", http.StatusForbidden)
			return
		}
		next(w, r)
	}
}

// NewRouter construye el router HTTP completo (compartido por Start y los tests).
// Monta cada universo activo en /u/{id} con su propio pool de BD aislado.
func NewRouter(cfg config.Config, dbpool *pgxpool.Pool, hub *ws.Hub) http.Handler {
	r := mux.NewRouter()
	r.Use(cors(cfg.AllowedOrigins))
	universes, err := db.OpenUniverses(context.Background(), dbpool, cfg.DatabaseURL)
	if err != nil {
		log.Printf("universos: %v (solo universo 1 activo)", err)
		universes = nil
	}
	r.HandleFunc("/api/universes", func(w http.ResponseWriter, r *http.Request) {
		list := make([]map[string]any, 0, len(universes)+1)
		list = append(list, map[string]any{"id": 1, "name": "Universo 1", "prefix": ""})
		for _, u := range universes {
			if u.ID != 1 {
				list = append(list, map[string]any{"id": u.ID, "name": u.Name, "prefix": fmt.Sprintf("/u/%d", u.ID)})
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(list)
	}).Methods("GET")
	r.PathPrefix("/u/{uid:[0-9]+}").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		uid, _ := strconv.Atoi(mux.Vars(r)["uid"])
		pool := db.Pool(uid)
		if pool == nil {
			http.NotFound(w, r)
			return
		}
		sub := buildRouter(cfg, pool, hub)
		http.StripPrefix(fmt.Sprintf("/u/%d", uid), sub).ServeHTTP(w, r)
	})
	buildRouterInto(cfg, dbpool, hub, r)
	return r
}

func buildRouter(cfg config.Config, dbpool *pgxpool.Pool, hub *ws.Hub) http.Handler {
	r := mux.NewRouter()
	r.Use(cors(cfg.AllowedOrigins))
	buildRouterInto(cfg, dbpool, hub, r)
	return r
}

func buildRouterInto(cfg config.Config, dbpool *pgxpool.Pool, hub *ws.Hub, r *mux.Router) {
	pm, err := push.NewManager(cfg.VAPIDPrivateKey, cfg.VAPIDSubject)
	if err != nil {
		log.Printf("VAPID: %v (push desactivado)", err)
		pm = nil
	}

	// mux solo ejecuta middlewares cuando una ruta coincide; esta ruta
	// acepta cualquier preflight OPTIONS para que cors() añada las cabeceras.
	r.Methods(http.MethodOptions).HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})

	apiPublic := r.PathPrefix("/api").Subrouter()
	apiPublic.HandleFunc("/auth/register", auth.RegisterHandler(dbpool)).Methods("POST")
	apiPublic.HandleFunc("/auth/lostpassword", auth.LostPasswordHandler(dbpool)).Methods("POST")
	apiPublic.HandleFunc("/auth/resetpassword", auth.ResetPasswordHandler(dbpool)).Methods("POST")
	apiPublic.HandleFunc("/auth/login", auth.LoginHandler(dbpool)).Methods("POST")
	apiPublic.HandleFunc("/status", game.StatusHandler(dbpool)).Methods("GET")
	apiPublic.HandleFunc("/galaxy/{galaxy:[0-9]+}/{system:[0-9]+}", game.GalaxyHandler(dbpool)).Methods("GET")
	apiPublic.HandleFunc("/questions", game.QuestionsHandler).Methods("GET")
	apiPublic.HandleFunc("/changelog", game.ChangelogHandler).Methods("GET")
	apiPublic.HandleFunc("/era", game.EraHandler(dbpool)).Methods("GET")
	apiPublic.HandleFunc("/era", game.EraHandler(dbpool)).Methods("GET")
	apiPublic.HandleFunc("/push/vapid", game.VAPIDPublicKeyHandler(pm)).Methods("GET")
	apiPublic.HandleFunc("/universes", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode([]map[string]any{{"id": 1, "name": "Universo 1", "prefix": ""}})
	}).Methods("GET")

	apiProtected := r.PathPrefix("/api").Subrouter()
	apiProtected.Use(auth.AuthMiddleware)
	apiProtected.HandleFunc("/me", game.MeHandler(dbpool)).Methods("GET")
	apiProtected.HandleFunc("/planets", game.PlanetsHandler(dbpool)).Methods("GET")
	apiProtected.HandleFunc("/planets/{id:[0-9]+}", game.GetPlanetHandler(dbpool)).Methods("GET")
	apiProtected.HandleFunc("/planets/{id:[0-9]+}", game.RenamePlanetHandler(dbpool)).Methods("PUT")
	apiProtected.HandleFunc("/planets/{id:[0-9]+}/build", moduleGuard(dbpool, 2, game.BuildHandler(dbpool))).Methods("POST")
	apiProtected.HandleFunc("/planets/{id:[0-9]+}/research", moduleGuard(dbpool, 3, game.ResearchHandler(dbpool))).Methods("POST")
	apiProtected.HandleFunc("/planets/{id:[0-9]+}/shipyard", moduleGuard(dbpool, 4, game.ShipyardHandler(dbpool))).Methods("POST")
	apiProtected.HandleFunc("/planets/{id:[0-9]+}/fleet/send", game.SendFleetHandler(dbpool, hub, pm)).Methods("POST")
	apiProtected.HandleFunc("/planets/{id:[0-9]+}/fleets", game.FleetsHandler(dbpool)).Methods("GET")
	apiProtected.HandleFunc("/planets/{id:[0-9]+}/phalanx", moduleGuard(dbpool, 19, game.PhalanxHandler(dbpool))).Methods("POST")
	apiProtected.HandleFunc("/planets/{id:[0-9]+}/jumpgate", moduleGuard(dbpool, 14, game.JumpGateHandler(dbpool))).Methods("POST")
	apiProtected.HandleFunc("/planets/{id:[0-9]+}/trader", moduleGuard(dbpool, 13, game.TraderHandler(dbpool))).Methods("POST")
	apiProtected.HandleFunc("/planets/{id:[0-9]+}/dealer", moduleGuard(dbpool, 38, game.FleetDealerHandler(dbpool))).Methods("POST")
	apiProtected.HandleFunc("/reports", game.ReportsHandler(dbpool)).Methods("GET")
	apiProtected.HandleFunc("/pve/targets", game.PveTargetsHandler(dbpool)).Methods("GET")
	apiProtected.HandleFunc("/messages", moduleGuard(dbpool, 16, game.MessagesHandler(dbpool))).Methods("GET", "POST")
	apiProtected.HandleFunc("/messages/{id:[0-9]+}", game.DeleteMessageHandler(dbpool)).Methods("DELETE")
	apiProtected.HandleFunc("/notes", moduleGuard(dbpool, 17, game.NotesHandler(dbpool))).Methods("GET", "POST")
	apiProtected.HandleFunc("/officiers", moduleGuard(dbpool, 18, game.OfficiersHandler(dbpool))).Methods("GET", "POST")
	apiProtected.HandleFunc("/statistics", moduleGuard(dbpool, 25, game.StatisticsHandler(dbpool))).Methods("GET")
	apiProtected.HandleFunc("/combat/simulate", game.CombatSimulateHandler).Methods("POST")
	apiProtected.HandleFunc("/chat", moduleGuard(dbpool, 7, game.ChatHandler(dbpool))).Methods("GET", "POST")
	apiProtected.HandleFunc("/push/subscriptions", game.PushSubscriptionsHandler(dbpool, pm)).Methods("GET", "POST", "DELETE")
	apiProtected.HandleFunc("/push/test", game.PushTestHandler(dbpool, pm)).Methods("POST")
	apiProtected.HandleFunc("/chat/online", game.ChatOnlineHandler(dbpool)).Methods("GET")
	apiProtected.HandleFunc("/chat/bans", game.ChatBansHandler(dbpool)).Methods("GET", "POST")
	apiProtected.HandleFunc("/chat/bans/{userID:[0-9]+}", game.ChatUnbanHandler(dbpool)).Methods("DELETE")
	apiProtected.HandleFunc("/chat/invitations", game.ChatInvitationsHandler(dbpool)).Methods("GET", "POST")
	apiProtected.HandleFunc("/chat/invitations/{channel:[0-9]+}", game.ChatInvitationsHandler(dbpool)).Methods("DELETE")
	apiProtected.HandleFunc("/buddies", moduleGuard(dbpool, 6, game.BuddiesHandler(dbpool))).Methods("GET", "POST")
	apiProtected.HandleFunc("/buddies/{id:[0-9]+}/accept", game.AcceptBuddyHandler(dbpool)).Methods("POST")
	apiProtected.HandleFunc("/buddies/{id:[0-9]+}", game.DeleteBuddyHandler(dbpool)).Methods("DELETE")
	apiProtected.HandleFunc("/tickets", moduleGuard(dbpool, 27, game.TicketsHandler(dbpool))).Methods("GET", "POST")
	apiProtected.HandleFunc("/tickets/{id:[0-9]+}", game.TicketDetailHandler(dbpool)).Methods("GET")
	apiProtected.HandleFunc("/tickets/{id:[0-9]+}/answers", game.TicketAnswerHandler(dbpool)).Methods("POST")
	apiProtected.HandleFunc("/tickets/{id:[0-9]+}/close", game.TicketCloseHandler(dbpool)).Methods("POST")
	apiProtected.HandleFunc("/records", moduleGuard(dbpool, 22, game.RecordsHandler(dbpool))).Methods("GET")
	apiProtected.HandleFunc("/shortcuts", moduleGuard(dbpool, 41, game.ShortcutsHandler(dbpool))).Methods("GET", "POST")
	apiProtected.HandleFunc("/shortcuts/{id:[0-9]+}", game.DeleteShortcutHandler(dbpool)).Methods("DELETE")
	apiProtected.HandleFunc("/search", moduleGuard(dbpool, 26, game.SearchHandler(dbpool))).Methods("GET")
	apiProtected.HandleFunc("/players/{id:[0-9]+}", moduleGuard(dbpool, 20, game.PlayerCardHandler(dbpool))).Methods("GET")
	apiProtected.HandleFunc("/settings", game.AccountSettingsHandler(dbpool)).Methods("GET", "PUT")
	apiProtected.HandleFunc("/settings/password", game.ChangePasswordHandler(dbpool)).Methods("POST")
	apiProtected.HandleFunc("/techtree", moduleGuard(dbpool, 28, game.TechtreeHandler(dbpool))).Methods("GET")
	apiProtected.HandleFunc("/battlehall", moduleGuard(dbpool, 12, game.BattleHallHandler(dbpool))).Methods("GET")
	apiProtected.HandleFunc("/bans", game.BanListHandler(dbpool)).Methods("GET")
	apiProtected.HandleFunc("/acs", game.ACSCreateHandler(dbpool)).Methods("POST")
	apiProtected.HandleFunc("/acs", moduleGuard(dbpool, 42, game.ACSListHandler(dbpool))).Methods("GET")
	apiProtected.HandleFunc("/talents", game.TalentHandler(dbpool)).Methods("GET")
	apiProtected.HandleFunc("/talents/faction", game.TalentFactionHandler(dbpool)).Methods("POST")
	apiProtected.HandleFunc("/talents/activate", game.TalentActivateHandler(dbpool)).Methods("POST")
	apiProtected.HandleFunc("/planets/{id:[0-9]+}/teleport", game.TeleportHandler(dbpool)).Methods("POST")
	apiProtected.HandleFunc("/commander", game.CommanderHandler(dbpool)).Methods("GET", "POST")
	apiProtected.HandleFunc("/cosmetics", game.CosmeticHandler(dbpool)).Methods("GET", "POST")
	apiProtected.HandleFunc("/sector-zero", game.SectorZeroHandler(dbpool)).Methods("GET")
	apiProtected.HandleFunc("/sector-zero/donate", game.SectorZeroDonateHandler(dbpool)).Methods("POST")
	apiProtected.HandleFunc("/sector-zero/attack", game.SectorZeroAttackHandler(dbpool)).Methods("POST")

	alliances := apiProtected.PathPrefix("/alliances").Subrouter()
	alliances.HandleFunc("", game.CreateAllianceHandler(dbpool)).Methods("POST")
	alliances.HandleFunc("", game.ListAlliancesHandler(dbpool)).Methods("GET")
	alliances.HandleFunc("/{id:[0-9]+}", game.AllianceDetailHandler(dbpool)).Methods("GET")
	alliances.HandleFunc("/{id:[0-9]+}/join", game.JoinAllianceHandler(dbpool)).Methods("POST")
	alliances.HandleFunc("/{id:[0-9]+}/leave", game.LeaveAllianceHandler(dbpool)).Methods("POST")
	alliances.HandleFunc("/{id:[0-9]+}/ranks", game.CreateAllianceRankHandler(dbpool)).Methods("POST")
	alliances.HandleFunc("/{id:[0-9]+}/members/{userID:[0-9]+}/rank", game.AssignAllianceRankHandler(dbpool)).Methods("POST")
	alliances.HandleFunc("/{id:[0-9]+}/chat", game.AllianceChatHandler(dbpool))
	alliances.HandleFunc("/{id:[0-9]+}/diplomacy", game.DiplomacyListHandler(dbpool)).Methods("GET")
	alliances.HandleFunc("/{id:[0-9]+}/diplomacy", game.DiplomacyCreateHandler(dbpool)).Methods("POST")
	alliances.HandleFunc("/diplomacy/{id:[0-9]+}/accept", game.DiplomacyAcceptHandler(dbpool)).Methods("POST")
	alliances.HandleFunc("/diplomacy/{id:[0-9]+}/reject", game.DiplomacyRejectHandler(dbpool)).Methods("POST")
	alliances.HandleFunc("/{id:[0-9]+}/apply", game.AllianceApplyHandler(dbpool)).Methods("POST")
	alliances.HandleFunc("/{id:[0-9]+}/requests", game.AllianceRequestsHandler(dbpool)).Methods("GET")
	alliances.HandleFunc("/{id:[0-9]+}/requests/{requestID:[0-9]+}/accept", game.AllianceRequestAcceptHandler(dbpool)).Methods("POST")
	alliances.HandleFunc("/{id:[0-9]+}/requests/{requestID:[0-9]+}/reject", game.AllianceRequestRejectHandler(dbpool)).Methods("POST")
	alliances.HandleFunc("/{id:[0-9]+}/settings", game.AllianceSettingsHandler(dbpool)).Methods("PUT")
	alliances.HandleFunc("/diplomacy/{id:[0-9]+}", game.DiplomacyDeleteHandler(dbpool)).Methods("DELETE")

	admin := apiProtected.PathPrefix("/admin").Subrouter()
	admin.Use(auth.RequireAdmin(dbpool))
	admin.HandleFunc("/metrics", game.AdminMetricsHandler(dbpool)).Methods("GET")
	admin.HandleFunc("/config", game.AdminConfigHandler(dbpool)).Methods("GET", "PUT")
	admin.HandleFunc("/users", game.AdminUsersHandler(dbpool)).Methods("GET")
	admin.HandleFunc("/users/{id:[0-9]+}/ban", game.AdminBanHandler(dbpool)).Methods("POST")
	admin.HandleFunc("/giveaway", game.GiveawayHandler(dbpool)).Methods("POST")
	admin.HandleFunc("/massmessage", game.MassMessageHandler(dbpool)).Methods("POST")
	admin.HandleFunc("/fleets", game.AdminFleetsHandler(dbpool)).Methods("GET")
	admin.HandleFunc("/fleets/{id:[0-9]+}", game.AdminFleetsHandler(dbpool)).Methods("DELETE")
	admin.HandleFunc("/logs", game.AdminLogsHandler(dbpool)).Methods("GET")
	admin.HandleFunc("/cron", game.AdminCronHandler(dbpool)).Methods("POST")
	admin.HandleFunc("/universes", game.AdminCreateUniverseHandler(dbpool, cfg.DatabaseURL)).Methods("POST")

	r.HandleFunc("/board", game.BoardRedirectHandler).Methods("GET")

	upgrader := newUpgrader(cfg.AllowedOrigins)
	r.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		handleWebSocket(hub, upgrader, w, r)
	})

	// Fallback para que el middleware CORS también cubra rutas no encontradas.
	r.PathPrefix("/").HandlerFunc(http.NotFound)
}

func Start(cfg config.Config, dbpool *pgxpool.Pool, hub *ws.Hub) {
	r := NewRouter(cfg, dbpool, hub)
	addr := ":" + cfg.Port
	log.Printf("Servidor iniciado. Escuchando en http://localhost%s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatal("ListenAndServe: ", err)
	}
}
