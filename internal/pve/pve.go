// Package pve implementa "El Frente Fronterizo": generación de objetivos
// Renegados para el PVE del 2Moons modernizado. Sin dependencias externas.
package pve

import (
	"math"
	"math/rand"
	"time"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/construction"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/fleet"
)

// MaxDifficulty es el nivel máximo de un objetivo Renegado.
const MaxDifficulty = 50

// shipLadder ordena las naves de más débiles a más fuertes.
var shipLadder = []int{204, 202, 205, 203, 206, 207, 209, 208, 211, 213, 215, 214}

// defenseLadder ordena las defensas de más débiles a más fuertes.
var defenseLadder = []int{401, 402, 403, 405, 404, 406}

// Target es un objetivo Renegado generado.
type Target struct {
	Difficulty int
	Ships      map[int]int64
	Defenses   map[int]int64
	Metal      float64
	Crystal    float64
	Deuterium  float64
	Alloys     float64
	Respawn    time.Duration
}

func unitCost(elementID int) float64 {
	element, ok := construction.Get(elementID)
	if !ok {
		return 0
	}
	return element.Cost.Metal + element.Cost.Crystal
}

// ComposeFleet genera la flota de un objetivo según su dificultad.
func ComposeFleet(difficulty int, rng *rand.Rand) map[int]int64 {
	if difficulty < 1 {
		difficulty = 1
	}

	budget := 2000 * math.Pow(float64(difficulty), 1.6)
	maxIndex := int(math.Min(float64(len(shipLadder)-1), math.Sqrt(float64(difficulty))))

	ships := make(map[int]int64)
	for budget > 0 {
		id := shipLadder[rng.Intn(maxIndex+1)]
		cost := unitCost(id)
		if cost <= 0 {
			break
		}
		count := int64(math.Floor(math.Min(budget/cost, float64(difficulty)+10)))
		if count <= 0 {
			break
		}
		ships[id] += count
		budget -= float64(count) * cost
	}
	return ships
}

// ComposeDefenses genera las defensas de un objetivo (solo a partir de nivel 10).
func ComposeDefenses(difficulty int, rng *rand.Rand) map[int]int64 {
	defenses := make(map[int]int64)
	if difficulty < 10 {
		return defenses
	}

	count := int64(difficulty / 5)
	maxIndex := int(math.Min(float64(len(defenseLadder)-1), float64(difficulty/10)))
	for i := 0; i <= maxIndex; i++ {
		id := defenseLadder[i]
		amount := count + rng.Int63n(count+1)
		if amount > 0 {
			defenses[id] += amount
		}
	}
	return defenses
}

// ResourcesFor calcula los recursos que guarda un objetivo.
func ResourcesFor(difficulty int) (metal, crystal, deuterium float64) {
	d := float64(difficulty)
	return 1000 * d, 500 * d, 200 * d
}

// AlloyReward calcula las Aleaciones Extrañas que deja un objetivo derrotado.
func AlloyReward(difficulty int) float64 {
	return 10 * math.Pow(float64(difficulty), 1.2)
}

// RespawnDelay es el tiempo hasta que un objetivo derrotado se regenera.
func RespawnDelay(difficulty int) time.Duration {
	return time.Hour + time.Duration(difficulty)*time.Minute
}

// Generate construye un objetivo completo para una dificultad.
func Generate(difficulty int, rng *rand.Rand) Target {
	if difficulty < 1 {
		difficulty = 1
	}
	if difficulty > MaxDifficulty {
		difficulty = MaxDifficulty
	}

	metal, crystal, deuterium := ResourcesFor(difficulty)
	return Target{
		Difficulty: difficulty,
		Ships:      ComposeFleet(difficulty, rng),
		Defenses:   ComposeDefenses(difficulty, rng),
		Metal:      metal,
		Crystal:    crystal,
		Deuterium:  deuterium,
		Alloys:     AlloyReward(difficulty),
		Respawn:    RespawnDelay(difficulty),
	}
}

// ValidateShips comprueba que todas las naves generadas existan en el registro.
func (t Target) ValidateShips() bool {
	for id := range t.Ships {
		if _, ok := fleet.Ships[id]; !ok {
			return false
		}
	}
	return true
}
