package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/auth"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/cache"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/config"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/db"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/game"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/server"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/ws"
)

func main() {
	fmt.Println("--- 2MOONS: Second Genesis Server ---")
	ctx := context.Background()
	cfg := config.Load()

	// Conectar a Redis
	if _, err := cache.Connect(ctx, cfg); err != nil {
		os.Exit(1)
	}

	// Conectar a PostgreSQL
	dbpool, err := db.Connect(ctx, cfg)
	if err != nil {
		os.Exit(1)
	}
	defer dbpool.Close()

	// Clave de firma de los JWT
	auth.JwtKey = []byte(cfg.JWTSecret)

	// Preparar los objetivos PVE ("El Frente Fronterizo")
	if err := game.EnsurePveTargets(ctx, dbpool); err != nil {
		log.Printf("No se pudieron preparar los objetivos PVE: %v", err)
	}

	// Crear e iniciar el Hub de WebSockets
	hub := ws.NewHub()
	go hub.Run()

	// Iniciar el Ticker de Recursos en una goroutine
	go game.StartResourceTicker(dbpool, hub)

	// Iniciar el worker de eventos (colas de construcción, investigaciones, flotas...)
	go game.StartEventWorker(ctx, dbpool, hub)

	fmt.Println("\n¡Entorno de desarrollo listo!")

	// Iniciar el servidor web
	server.Start(cfg, dbpool, hub)
}
