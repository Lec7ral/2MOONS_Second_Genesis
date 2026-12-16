// Package expedition implementa los resultados aleatorios de la misión de
// expedición (MissionCaseExpedition del 2Moons original), reutilizando el
// motor de combate. Sin dependencias externas; el RNG se inyecta.
package expedition

import (
	"math"
	"math/rand"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/combat"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/construction"
)

// Type es el tipo de resultado de una expedición.
type Type int

const (
	Nothing Type = iota
	Resources
	DarkMatter
	Ships
	Combat
	Lost
	TimeChange
)

// Outcome es el resultado de una expedición.
type Outcome struct {
	Type         Type
	Metal        float64
	Crystal      float64
	Deuterium    float64
	DarkMatter   float64
	Ships        map[int]int64  // naves encontradas
	Combat       *combat.Result // resultado del combate, si lo hubo
	ReturnFactor float64        // multiplicador del tiempo de vuelta (1 = igual)
}

// Params son los datos de la flota expedicionaria.
type Params struct {
	Ships     map[int]int64
	Capacity  float64 // capacidad de carga libre
	TopPoints float64 // puntos del jugador top del universo
}

// Points calcula los puntos de expedición de una flota:
// suma de (coste metal + cristal) * 5 / 1000 por nave.
func Points(ships map[int]int64) float64 {
	total := 0.0
	for id, count := range ships {
		element, ok := construction.Get(id)
		if !ok {
			continue
		}
		total += float64(count) * (element.Cost.Metal + element.Cost.Crystal) * 5 / 1000
	}
	return total
}

// maxFactor devuelve el tope de recursos según los puntos del top del universo.
func maxFactor(topPoints float64) float64 {
	switch {
	case topPoints > 5000000:
		return 12000
	case topPoints > 1000000:
		return 9000
	case topPoints > 100000:
		return 6000
	default:
		return 2400
	}
}

// Roll genera un resultado aleatorio de expedición.
func Roll(p Params, rng *rand.Rand) Outcome {
	points := Points(p.Ships)
	limit := maxFactor(p.TopPoints)

	switch rng.Intn(9) + 1 {
	case 1: // recursos
		eventSize := rng.Intn(101)
		factor := 0.0
		switch {
		case eventSize > 10:
			factor = float64(10 + rng.Intn(41))
		case eventSize > 0:
			factor = float64(50 + rng.Intn(51))
		default:
			factor = float64(100 + rng.Intn(101))
		}

		resourceRoll := rng.Intn(6) + 1
		divisor := 1.0
		if resourceRoll <= 1 {
			divisor = 3 // deuterio
		} else if resourceRoll <= 3 {
			divisor = 2 // cristal
		}
		factor /= divisor

		found := math.Round(math.Min(p.Capacity, math.Min(limit, math.Max(200, factor))*points))
		outcome := Outcome{Type: Resources}
		switch {
		case resourceRoll > 3:
			outcome.Metal = found
		case resourceRoll > 1:
			outcome.Crystal = found
		default:
			outcome.Deuterium = found
		}
		return outcome

	case 2: // materia oscura
		eventSize := rng.Intn(101)
		size := 0.0
		switch {
		case eventSize > 10:
			size = float64(100 + rng.Intn(201))
		case eventSize > 0:
			size = float64(301 + rng.Intn(300))
		default:
			size = float64(601 + rng.Intn(2400))
		}
		return Outcome{Type: DarkMatter, DarkMatter: size}

	case 3: // naves encontradas
		eventSize := rng.Intn(101)
		size := 0.0
		switch {
		case eventSize > 10:
			size = float64(10 + rng.Intn(41))
		case eventSize > 0:
			size = float64(52 + rng.Intn(49))
		default:
			size = float64(102 + rng.Intn(99))
		}

		maxPoints := 4500.0
		if p.TopPoints >= 5000000 {
			maxPoints = 6000
		}
		budget := math.Max(math.Round(size*math.Min(points, maxPoints)), 10000)

		found := make(map[int]int64)
		ladder := []int{204, 202, 205, 203, 206, 207, 215, 213}
		for _, id := range ladder {
			if budget <= 0 {
				break
			}
			element, ok := construction.Get(id)
			if !ok {
				continue
			}
			cost := element.Cost.Metal + element.Cost.Crystal
			if cost <= 0 {
				continue
			}
			maxFound := int64(math.Floor(budget / cost))
			if maxFound <= 0 {
				continue
			}
			count := rng.Int63n(maxFound + 1)
			if count <= 0 {
				continue
			}
			found[id] += count
			budget -= float64(count) * cost
		}
		return Outcome{Type: Ships, Ships: found}

	case 4: // combate contra piratas o alienígenas
		attackType := rng.Intn(2) + 1
		eventSize := rng.Intn(101)

		var (
			enemy        map[int]int64
			attackFactor float64
		)
		if attackType == 1 { // piratas
			switch {
			case eventSize > 10:
				enemy, attackFactor = map[int]int64{204: 5}, 0.30
			case eventSize > 0:
				enemy, attackFactor = map[int]int64{206: 3}, 0.50
			default:
				enemy, attackFactor = map[int]int64{207: 2}, 0.80
			}
		} else { // alienígenas
			switch {
			case eventSize > 10:
				enemy, attackFactor = map[int]int64{204: 5}, 0.40
			case eventSize > 0:
				enemy, attackFactor = map[int]int64{215: 3}, 0.60
			default:
				enemy, attackFactor = map[int]int64{213: 2}, 0.90
			}
		}

		// La flota enemiga escala con la flota enviada.
		for id, count := range p.Ships {
			if _, ok := enemy[id]; ok {
				continue
			}
			if scaled := int64(math.Round(float64(count) * attackFactor)); scaled > 0 {
				enemy[id] += scaled
			}
		}

		attacker := combat.NewSide(p.Ships)
		defender := combat.NewSide(enemy)
		result := combat.Resolve(attacker, defender, combat.DefaultConfig(), rng)
		return Outcome{Type: Combat, Combat: &result}

	case 5: // pérdida total de la flota
		return Outcome{Type: Lost}

	case 6: // cambio de tiempo de vuelta
		wrapper := []float64{2, 2, 2, 2, 2, 2, 2, 3, 3, 5}
		factor := wrapper[rng.Intn(len(wrapper))]
		if rng.Intn(100) < 75 {
			return Outcome{Type: TimeChange, ReturnFactor: 1 + factor/10}
		}
		return Outcome{Type: TimeChange, ReturnFactor: math.Max(0.5, 1-factor/10)}
	}

	return Outcome{Type: Nothing}
}
