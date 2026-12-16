// Package moon implementa las fórmulas de creación y destrucción de lunas
// del 2Moons original. Sin dependencias externas.
package moon

import (
	"math"
	"math/rand"
	"time"
)

// Constantes del original.
const (
	FieldsPerMoonBase = 3    // FIELDS_BY_MOONBASIS_LEVEL
	DefaultFactor     = 1.0  // config moon_factor
	DefaultMaxChance  = 20.0 // config moon_chance
	PhalanxDeuterium  = 5000 // PHALANX_DEUTERIUM
)

// CreateChance calcula el porcentaje de probabilidad de que se forme una luna
// a partir del total de escombros de una batalla.
func CreateChance(debrisTotal, factor, max float64) float64 {
	chance := math.Round(debrisTotal / 100000 * factor)
	return math.Min(chance, max)
}

// Diameter calcula el diámetro de una luna nueva:
// floor(sqrt(mt_rand(10, 20) + 3 * chance) * 1000).
func Diameter(chance float64, rng *rand.Rand) int {
	roll := 10 + rng.Intn(11) // 10..20
	return int(math.Floor(math.Sqrt(float64(roll)+3*chance) * 1000))
}

// MaxFields devuelve los campos de la luna: base + 3 por nivel de base lunar.
func MaxFields(base, moonBaseLevel int) int {
	return base + moonBaseLevel*FieldsPerMoonBase
}

// DestroyChance calcula el porcentaje de destruir la luna con estrellas de la
// muerte: round((100 - sqrt(diámetro)) * sqrt(estrellas), 1), acotado a 0..100.
func DestroyChance(diameter float64, deathStars int64) float64 {
	if deathStars <= 0 || diameter <= 0 {
		return 0
	}
	chance := math.Round((100-math.Sqrt(diameter))*math.Sqrt(float64(deathStars))*10) / 10
	return math.Max(0, math.Min(chance, 100))
}

// FleetDestroyChance calcula el porcentaje de que la flota atacante sea
// destruida al intentar romper la luna: round(sqrt(diámetro) / 2).
func FleetDestroyChance(diameter float64) float64 {
	if diameter <= 0 {
		return 0
	}
	return math.Round(math.Sqrt(diameter) / 2)
}

// PhalanxRange devuelve el rango en sistemas de la falange: 1 con nivel 1,
// nivel²-1 en el resto de casos.
func PhalanxRange(level int) int {
	if level <= 0 {
		return 0
	}
	if level == 1 {
		return 1
	}
	return level*level - 1
}

// PhalanxAllowed comprueba si una luna puede escanear un sistema: misma
// galaxia, dentro de rango y con deuterio suficiente.
func PhalanxAllowed(level, fromGalaxy, fromSystem, toGalaxy, toSystem int, deuterium float64) bool {
	if level <= 0 || fromGalaxy != toGalaxy || deuterium < PhalanxDeuterium {
		return false
	}
	diff := fromSystem - toSystem
	if diff < 0 {
		diff = -diff
	}
	return diff <= PhalanxRange(level)
}

// JumpReady indica si una puerta de salto está disponible:
// lastJump + espera <= ahora.
func JumpReady(lastJump, now time.Time, wait time.Duration) bool {
	return !now.Before(lastJump.Add(wait))
}
