package game

import (
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/models"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/spy"
)

// Elementos que se incluyen en un informe de espionaje.
var (
	spyBuildingIDs = []int{1, 2, 3, 4, 12, 14, 15, 21, 22, 23, 24, 31, 33, 34, 41, 42, 43, 44}
	spyResearchIDs = []int{106, 108, 109, 110, 111, 113, 114, 115, 117, 118, 120, 121, 122, 123, 124, 131, 132, 133, 199}
)

// buildSpyReport construye el contenido del informe según lo que se haya visto.
func buildSpyReport(target *models.Planet, targetUser *models.User, visibility spy.Visibility, detected bool) map[string]interface{} {
	report := map[string]interface{}{
		"target_planet_id": target.ID,
		"target_name":      target.Name,
		"target_owner":     targetUser.Username,
		"coordinates": map[string]int{
			"galaxy":   target.Galaxy,
			"system":   target.System,
			"position": target.Position,
		},
		"detected": detected,
		"resources": map[string]float64{
			"metal":     target.Metal,
			"crystal":   target.Crystal,
			"deuterium": target.Deuterium,
		},
	}

	if visibility.Fleet {
		if ships, err := ParseCounts(target.Ships); err == nil {
			report["fleet"] = ships
		}
	}
	if visibility.Defense {
		if defenses, err := ParseCounts(target.Defenses); err == nil {
			report["defense"] = defenses
		}
	}
	if visibility.Buildings {
		buildings := make(map[int]int)
		for _, id := range spyBuildingIDs {
			if level := buildingLevel(target, id); level >= 0 {
				buildings[id] = level
			}
		}
		report["buildings"] = buildings
	}
	if visibility.Technology {
		technologies := make(map[int]int)
		for _, id := range spyResearchIDs {
			if level := researchLevel(targetUser, id); level >= 0 {
				technologies[id] = level
			}
		}
		report["technology"] = technologies
	}

	return report
}
