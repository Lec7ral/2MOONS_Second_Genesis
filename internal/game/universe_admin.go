package game

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/auth"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/config"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/db"
	"github.com/jackc/pgx/v5/pgxpool"
)

// AdminCreateUniverseHandler crea un universo aislado con su propia BD clonando
// schema.sql y sembrando configuración, admin y objetivos PVE (ShowUniversePage).
func AdminCreateUniverseHandler(primary *pgxpool.Pool, primaryURL string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, _ := auth.GetUserIDFromContext(r.Context())
		var level int
		if err := primary.QueryRow(r.Context(), `SELECT auth_level FROM users WHERE id = $1`, userID).Scan(&level); err != nil || level < 2 {
			http.Error(w, "Se requieren permisos de administrador", http.StatusForbidden)
			return
		}
		var req struct {
			ID   int    `json:"id"`
			Name string `json:"name"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil ||
			req.ID < 2 || req.ID > 99 || len(strings.TrimSpace(req.Name)) < 2 || len(req.Name) > 32 {
			http.Error(w, "ID (2-99) y nombre (2-32) inválidos", http.StatusBadRequest)
			return
		}
		ctx := r.Context()
		var exists bool
		if err := primary.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM universes WHERE id = $1)`, req.ID).Scan(&exists); err != nil {
			http.Error(w, "Error al consultar universos", http.StatusInternalServerError)
			return
		}
		if exists {
			http.Error(w, "El universo ya existe", http.StatusConflict)
			return
		}
		var currentDB string
		if err := primary.QueryRow(ctx, `SELECT current_database()`).Scan(&currentDB); err != nil {
			http.Error(w, "Error al consultar BD actual", http.StatusInternalServerError)
			return
		}
		base := strings.Split(strings.Split(primaryURL, "?")[0], "/")
		base[len(base)-1] = currentDB + fmt.Sprintf("_u%d", req.ID)
		newURL := strings.Join(base, "/")
		newName := db.DatabaseName(newURL)
		var dbExists bool
		_ = primary.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname = $1)`, newName).Scan(&dbExists)
		if !dbExists {
			if _, err := primary.Exec(ctx, `CREATE DATABASE "`+newName+`"`); err != nil {
				http.Error(w, "Error al crear la base de datos: "+err.Error(), http.StatusInternalServerError)
				return
			}
		}
		pool, err := pgxpool.New(ctx, newURL)
		if err != nil {
			http.Error(w, "Error al conectar al nuevo universo", http.StatusInternalServerError)
			return
		}
		defer pool.Close()
		schema, err := os.ReadFile("schema.sql")
		if err != nil {
			schema, err = os.ReadFile(filepathJoin("..", "..", "schema.sql"))
		}
		if err != nil {
			http.Error(w, "No se encontró schema.sql: "+err.Error(), http.StatusInternalServerError)
			return
		}
		if _, err := pool.Exec(ctx, string(schema)); err != nil {
			http.Error(w, "Error al inicializar esquema: "+err.Error(), http.StatusInternalServerError)
			return
		}
		if err := config.LoadSettings(ctx, pool); err != nil {
			http.Error(w, "Error al sembrar configuración: "+err.Error(), http.StatusInternalServerError)
			return
		}
		if err := auth.EnsureAdminUser(ctx, pool); err != nil {
			http.Error(w, "Error al sembrar admin: "+err.Error(), http.StatusInternalServerError)
			return
		}
		if err := EnsurePveTargets(ctx, pool); err != nil {
			http.Error(w, "Error al sembrar PVE: "+err.Error(), http.StatusInternalServerError)
			return
		}
		if _, err := primary.Exec(ctx, `INSERT INTO universes (id, name, db_url) VALUES ($1,$2,$3)`,
			req.ID, strings.TrimSpace(req.Name), newURL); err != nil {
			http.Error(w, "Error al registrar universo: "+err.Error(), http.StatusInternalServerError)
			return
		}
		if _, err := db.OpenUniverses(ctx, primary, primaryURL); err != nil {
			http.Error(w, "Error al abrir universo: "+err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{
			"id": req.ID, "name": req.Name, "prefix": fmt.Sprintf("/u/%d", req.ID), "database": newName,
		})
	}
}

func filepathJoin(parts ...string) string {
	return strings.Join(parts, string(os.PathSeparator))
}
