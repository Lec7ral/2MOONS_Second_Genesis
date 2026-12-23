// Package colonize contiene las reglas de colonización del port de 2Moons
// (máximo de planetas y posiciones permitidas según tecnología de expedición).
package colonize

// Constantes del original.
const (
	MaxPositions = 15
	MaxPlanets   = 9
)

// MaxPlanetsFor calcula el máximo de planetas de un jugador:
// 1 + tecnología de expedición, con tope de 9.
func MaxPlanetsFor(expeditionTech int) int {
	if expeditionTech < 0 {
		expeditionTech = 0
	}
	count := 1 + expeditionTech
	if count > MaxPlanets {
		count = MaxPlanets
	}
	return count
}

// MaxPlanetsForWith aplica el límite configurable del servidor.
func MaxPlanetsForWith(expeditionTech, serverMax int) int {
	if serverMax < 1 {
		serverMax = MaxPlanets
	}
	count := MaxPlanetsFor(expeditionTech)
	if count > serverMax {
		count = serverMax
	}
	return count
}

// PositionAllowed valida si se puede colonizar una posición según la
// tecnología de expedición (allowPlanetPosition del original): las posiciones
// extremas exigen más tecnología.
func PositionAllowed(position, expeditionTech int) bool {
	switch position {
	case 1, MaxPositions:
		return expeditionTech >= 8
	case 2, MaxPositions - 1:
		return expeditionTech >= 6
	case 3, MaxPositions - 2:
		return expeditionTech >= 4
	default:
		return expeditionTech >= 1
	}
}
