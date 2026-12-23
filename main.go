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
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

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

	// Cargar configuración editable y asegurar la cuenta de administración
	if err := config.LoadSettings(ctx, dbpool); err != nil {
		log.Fatalf("No se pudo cargar la configuración del servidor: %v", err)
	}
	if err := auth.EnsureAdminUser(ctx, dbpool); err != nil {
		log.Fatalf("No se pudo crear el usuario admin: %v", err)
	}

	// Preparar y mantener los objetivos PVE ("El Frente Fronterizo")
	go game.StartPveMaintainer(ctx, dbpool)

	// Crear e iniciar el Hub de WebSockets
	hub := ws.NewHub()
	go hub.Run()

	// Iniciar el Ticker de Recursos en una goroutine
	go game.StartResourceTicker(dbpool, hub)

	// Iniciar el worker de eventos (colas de construcción, investigaciones, flotas...)
	go game.StartEventWorker(ctx, dbpool, hub)
	go game.StartCleanerWorker(ctx, dbpool)
	go game.StartCronWorker(ctx, dbpool)

	fmt.Println("\n¡Entorno de desarrollo listo!")

	// Iniciar el servidor web
	server.Start(cfg, dbpool, hub)
}
