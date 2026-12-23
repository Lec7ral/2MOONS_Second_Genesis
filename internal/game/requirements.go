package game

import (
	"net/http"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/construction"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/models"
)

// requirementLevel combina los niveles del planeta (edificios) y del jugador
// (tecnologías) para comprobar el árbol de requisitos.
func requirementLevel(p *models.Planet, u *models.User) construction.LevelLookup {
	return func(elementID int) int {
		if level := buildingLevel(p, elementID); level >= 0 {
			return level
		}
		if level := researchLevel(u, elementID); level >= 0 {
			return level
		}
		if level := officierLevel(u, elementID); level >= 0 {
			return level
		}
		return 0
	}
}

// moonOnlyBuildings y planetOnlyBuildings replican la columna onPlanetType
// de la tabla vars del original.
var (
	moonOnlyBuildings   = map[int]bool{41: true, 42: true, 43: true}
	planetOnlyBuildings = map[int]bool{1: true, 2: true, 3: true, 4: true, 6: true, 12: true, 15: true, 31: true, 33: true, 44: true}
)

// checkLocation valida que el edificio se pueda construir en este planeta o luna.
func checkLocation(w http.ResponseWriter, elementID int, isMoon bool) bool {
	if moonOnlyBuildings[elementID] && !isMoon {
		http.Error(w, "Este edificio solo se puede construir en una luna", http.StatusBadRequest)
		return false
	}
	if planetOnlyBuildings[elementID] && isMoon {
		http.Error(w, "Este edificio solo se puede construir en un planeta", http.StatusBadRequest)
		return false
	}
	return true
}

// checkRequirements responde 400 y devuelve false si falta algún requisito.
func checkRequirements(w http.ResponseWriter, elementID int, p *models.Planet, u *models.User) bool {
	missing := construction.MissingRequirements(elementID, requirementLevel(p, u))
	if len(missing) > 0 {
		http.Error(w, "Requisitos no cumplidos: "+construction.FormatRequirements(missing), http.StatusBadRequest)
		return false
	}
	return true
}
