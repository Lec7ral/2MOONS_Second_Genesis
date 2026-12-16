package server

import (
	"log"
	"net/http"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/auth"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/config"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/game"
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
			next.ServeHTTP(w, r)
		})
	}
}

func Start(cfg config.Config, dbpool *pgxpool.Pool, hub *ws.Hub) {
	r := mux.NewRouter()
	r.Use(cors(cfg.AllowedOrigins))

	apiPublic := r.PathPrefix("/api").Subrouter()
	apiPublic.HandleFunc("/auth/register", auth.RegisterHandler(dbpool)).Methods("POST")
	apiPublic.HandleFunc("/auth/login", auth.LoginHandler(dbpool)).Methods("POST")

	apiProtected := r.PathPrefix("/api").Subrouter()
	apiProtected.Use(auth.AuthMiddleware)
	apiProtected.HandleFunc("/me", game.MeHandler(dbpool)).Methods("GET")
	apiProtected.HandleFunc("/planets", game.PlanetsHandler(dbpool)).Methods("GET")
	apiProtected.HandleFunc("/planets/{id:[0-9]+}", game.GetPlanetHandler(dbpool)).Methods("GET")
	apiProtected.HandleFunc("/planets/{id:[0-9]+}/build", game.BuildHandler(dbpool)).Methods("POST")
	apiProtected.HandleFunc("/planets/{id:[0-9]+}/research", game.ResearchHandler(dbpool)).Methods("POST")
	apiProtected.HandleFunc("/planets/{id:[0-9]+}/shipyard", game.ShipyardHandler(dbpool)).Methods("POST")
	apiProtected.HandleFunc("/planets/{id:[0-9]+}/fleet/send", game.SendFleetHandler(dbpool, cfg.FleetSpeed)).Methods("POST")
	apiProtected.HandleFunc("/planets/{id:[0-9]+}/fleets", game.FleetsHandler(dbpool)).Methods("GET")
	apiProtected.HandleFunc("/planets/{id:[0-9]+}/phalanx", game.PhalanxHandler(dbpool)).Methods("POST")
	apiProtected.HandleFunc("/planets/{id:[0-9]+}/jumpgate", game.JumpGateHandler(dbpool, cfg.GateWait)).Methods("POST")
	apiProtected.HandleFunc("/reports", game.ReportsHandler(dbpool)).Methods("GET")
	apiProtected.HandleFunc("/pve/targets", game.PveTargetsHandler(dbpool)).Methods("GET")

	alliances := apiProtected.PathPrefix("/alliances").Subrouter()
	alliances.HandleFunc("", game.CreateAllianceHandler(dbpool)).Methods("POST")
	alliances.HandleFunc("", game.ListAlliancesHandler(dbpool)).Methods("GET")
	alliances.HandleFunc("/{id:[0-9]+}", game.AllianceDetailHandler(dbpool)).Methods("GET")
	alliances.HandleFunc("/{id:[0-9]+}/join", game.JoinAllianceHandler(dbpool)).Methods("POST")
	alliances.HandleFunc("/{id:[0-9]+}/leave", game.LeaveAllianceHandler(dbpool)).Methods("POST")
	alliances.HandleFunc("/{id:[0-9]+}/ranks", game.CreateAllianceRankHandler(dbpool)).Methods("POST")
	alliances.HandleFunc("/{id:[0-9]+}/members/{userID:[0-9]+}/rank", game.AssignAllianceRankHandler(dbpool)).Methods("POST")
	alliances.HandleFunc("/{id:[0-9]+}/chat", game.AllianceChatHandler(dbpool))

	upgrader := newUpgrader(cfg.AllowedOrigins)
	r.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		handleWebSocket(hub, upgrader, w, r)
	})

	addr := ":" + cfg.Port
	log.Printf("Servidor iniciado. Escuchando en http://localhost%s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatal("ListenAndServe: ", err)
	}
}
