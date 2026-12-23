// Package combat resuelve batallas entre flotas y defensas con el modelo
// clásico de OGame/2Moons: rondas de disparo, escudos que absorben daño y se
// regeneran cada ronda, casco (estructura), fuego rápido y escombros.
// Sin dependencias externas; el RNG se inyecta para testear de forma determinista.
package combat

import (
	"math"
	"math/rand"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/construction"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/fleet"
)

// UnitStats son las características de combate de una unidad.
type UnitStats struct {
	Attack  float64
	Shield  float64
	Hull    float64 // integridad estructural: (metal + cristal) / 10
	Metal   float64
	Crystal float64
}

// Stats devuelve las características de combate de una nave o defensa.
func Stats(elementID int) (UnitStats, bool) {
	element, ok := construction.Get(elementID)
	if !ok {
		return UnitStats{}, false
	}

	stats := UnitStats{
		Hull:    (element.Cost.Metal + element.Cost.Crystal) / 10,
		Metal:   element.Cost.Metal,
		Crystal: element.Cost.Crystal,
	}

	if ship, ok := fleet.Ships[elementID]; ok {
		stats.Attack = ship.Attack
		stats.Shield = ship.Shield
		return stats, true
	}
	if defense, ok := fleet.Defenses[elementID]; ok {
		stats.Attack = defense.Attack
		stats.Shield = defense.Shield
		return stats, true
	}
	return UnitStats{}, false
}

// RapidFire replica vars_rapidfire: disparador → objetivo → número de disparos.
var RapidFire = map[int]map[int]int{
	202: {210: 5, 212: 5},
	203: {210: 5, 212: 5},
	204: {210: 5, 212: 5},
	205: {202: 3, 210: 5, 212: 5},
	206: {204: 6, 401: 10, 210: 5, 212: 5},
	207: {210: 5, 212: 5},
	208: {210: 5, 212: 5},
	209: {210: 5, 212: 5},
	211: {210: 5, 212: 5, 401: 20, 402: 20, 403: 10, 405: 10},
	213: {210: 5, 212: 5, 215: 2, 402: 10},
	214: {
		210: 1250, 212: 1250, 202: 250, 203: 250, 208: 250, 209: 250,
		204: 200, 205: 100, 206: 33, 207: 30, 211: 25, 215: 15, 213: 5,
		401: 200, 402: 200, 403: 100, 404: 50, 405: 100,
	},
	215: {202: 3, 203: 3, 205: 4, 206: 4, 207: 10, 210: 5, 212: 5},
	216: {
		210: 1250, 212: 1250, 202: 250, 203: 250, 204: 200, 205: 100,
		206: 33, 207: 30, 208: 250, 209: 250, 211: 25, 213: 5, 214: 1,
		215: 15, 401: 400, 402: 200, 403: 100, 404: 50, 405: 100,
	},
	217: {210: 5, 212: 5},
	218: {
		210: 1250, 212: 1250, 202: 250, 203: 250, 204: 200, 205: 100,
		206: 33, 207: 30, 208: 250, 209: 250, 211: 25, 213: 5, 215: 15,
		401: 400, 402: 200, 403: 100, 404: 50, 405: 100,
	},
	219: {210: 5, 212: 5},
	220: {210: 5, 212: 5},
}

// rapidFire devuelve los disparos de `shooter` contra `target` (0 si no hay).
func rapidFire(shooter, target int) int {
	if table, ok := RapidFire[shooter]; ok {
		return table[target]
	}
	return 0
}

// Side es un bando de la batalla.
type Side struct {
	Units   map[int]int64
	Weapons float64 // multiplicador de ataque (1 + 0.1*tech militar)
	Shields float64 // multiplicador de escudo (1 + 0.1*tech defensa)
	Armour  float64 // multiplicador de casco (1 + 0.1*tech blindaje)
}

// NewSide crea un bando con multiplicadores neutros.
func NewSide(units map[int]int64) Side {
	return Side{Units: units, Weapons: 1, Shields: 1, Armour: 1}
}

// Config ajusta la resolución de la batalla.
type Config struct {
	MaxRounds           int
	DebrisFactor        float64 // factor por defecto (compatibilidad con tests)
	DebrisFactorFleet   float64 // Fleet_Cdr / 100
	DebrisFactorDefense float64 // Defs_Cdr / 100
}

// DefaultConfig reproduce los valores habituales del original.
func DefaultConfig() Config {
	return Config{MaxRounds: 6, DebrisFactor: 0.3, DebrisFactorFleet: 0.3, DebrisFactorDefense: 0.3}
}

func (c Config) fleetDebrisFactor() float64 {
	if c.DebrisFactorFleet > 0 {
		return c.DebrisFactorFleet
	}
	return c.DebrisFactor
}

func (c Config) defenseDebrisFactor() float64 {
	if c.DebrisFactorDefense > 0 || c.DebrisFactorFleet > 0 {
		return c.DebrisFactorDefense
	}
	return c.DebrisFactor
}

// Debris son los escombros generados por un bando.
type Debris struct {
	Metal   float64
	Crystal float64
}

// Result es el resultado de una batalla.
type Result struct {
	AttackerSurvivors map[int]int64
	DefenderSurvivors map[int]int64
	AttackerLost      map[int]int64
	DefenderLost      map[int]int64
	AttackerDebris    Debris
	DefenderDebris    Debris
	Winner            string // "attacker", "defender" o "draw"
	Rounds            int
}

// stack es una pila agregada de unidades del mismo tipo.
type stack struct {
	count      int64
	unitShield float64
	unitHull   float64
	shield     float64 // escudo total actual de la pila
	hull       float64 // casco total actual de la pila
}

// Resolve simula la batalla entre dos bandos.
func Resolve(attacker, defender Side, cfg Config, rng *rand.Rand) Result {
	if cfg.MaxRounds <= 0 {
		cfg.MaxRounds = 6
	}

	att := buildStacks(attacker)
	def := buildStacks(defender)
	initialAtt := copyCounts(attacker.Units)
	initialDef := copyCounts(defender.Units)

	winner := "draw"
	rounds := 0

	for round := 1; round <= cfg.MaxRounds && len(att) > 0 && len(def) > 0; round++ {
		rounds = round
		regenerate(att)
		regenerate(def)

		fire(att, def, attacker.Weapons, rng)
		fire(def, att, defender.Weapons, rng)

		removeEmpty(att)
		removeEmpty(def)
	}

	switch {
	case len(def) == 0 && len(att) > 0:
		winner = "attacker"
	case len(att) == 0 && len(def) > 0:
		winner = "defender"
	}

	result := Result{
		AttackerSurvivors: stackCounts(att),
		DefenderSurvivors: stackCounts(def),
		Winner:            winner,
		Rounds:            rounds,
	}
	result.AttackerLost = lostCounts(initialAtt, result.AttackerSurvivors)
	result.DefenderLost = lostCounts(initialDef, result.DefenderSurvivors)
	result.AttackerDebris = debris(result.AttackerLost, cfg.fleetDebrisFactor())
	result.DefenderDebris = debris(result.DefenderLost, cfg.defenseDebrisFactor())
	return result
}

func buildStacks(side Side) map[int]*stack {
	stacks := make(map[int]*stack, len(side.Units))
	for id, count := range side.Units {
		if count <= 0 {
			continue
		}
		stats, ok := Stats(id)
		if !ok {
			continue
		}
		unitShield := stats.Shield * side.Shields
		unitHull := stats.Hull * side.Armour
		stacks[id] = &stack{
			count:      count,
			unitShield: unitShield,
			unitHull:   unitHull,
			shield:     unitShield * float64(count),
			hull:       unitHull * float64(count),
		}
	}
	return stacks
}

// regenerate restaura el escudo de la pila al inicio de cada ronda.
func regenerate(stacks map[int]*stack) {
	for _, s := range stacks {
		s.shield = s.unitShield * float64(s.count)
	}
}

func removeEmpty(stacks map[int]*stack) {
	for id, s := range stacks {
		if s.count <= 0 {
			delete(stacks, id)
		}
	}
}

// fire ejecuta los disparos de un bando contra el otro.
func fire(shooters, targets map[int]*stack, weapons float64, rng *rand.Rand) {
	shooterIDs := sortedKeys(shooters)
	targetIDs := sortedKeys(targets)

	for _, shooterID := range shooterIDs {
		shooter := shooters[shooterID]
		stats, ok := Stats(shooterID)
		if !ok {
			continue
		}

		for i := int64(0); i < shooter.count; i++ {
			for {
				targetID, target, ok := pickTarget(targetIDs, targets, rng)
				if !ok {
					return
				}

				damage := stats.Attack * weapons * (0.8 + 0.4*rng.Float64())
				applyDamage(target, damage)
				if target.count <= 0 {
					delete(targets, targetID)
				}

				// Fuego rápido: probabilidad (rf-1)/rf de volver a disparar.
				rf := rapidFire(shooterID, targetID)
				if rf <= 1 || rng.Float64() >= 1-1/float64(rf) {
					break
				}
			}
		}
	}
}

// pickTarget elige un objetivo ponderado por el número de unidades.
func pickTarget(ids []int, targets map[int]*stack, rng *rand.Rand) (int, *stack, bool) {
	total := int64(0)
	for _, id := range ids {
		if t, ok := targets[id]; ok {
			total += t.count
		}
	}
	if total <= 0 {
		return 0, nil, false
	}

	n := rng.Int63n(total)
	for _, id := range ids {
		t, ok := targets[id]
		if !ok {
			continue
		}
		if n < t.count {
			return id, t, true
		}
		n -= t.count
	}
	return 0, nil, false
}

// applyDamage aplica daño a una pila: rebote del 1%, escudo y luego casco.
// ponytail: el casco se agrega por tipo de unidad; la destrucción se aproxima
// con ceil(hull/unitHull). Suficiente para el balance, revisar si hace falta
// resolución exacta por unidad.
func applyDamage(t *stack, damage float64) {
	if damage < t.unitShield*0.01 {
		return // la regla del 1%: el disparo rebota
	}

	if damage <= t.shield {
		t.shield -= damage
		return
	}

	damage -= t.shield
	t.shield = 0
	t.hull -= damage

	if t.hull <= 0 {
		t.count = 0
		return
	}
	t.count = int64(math.Ceil(t.hull / t.unitHull))
}

func sortedKeys[V any](m map[int]V) []int {
	keys := make([]int, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	for i := 1; i < len(keys); i++ { // inserción: las claves son pocas
		for j := i; j > 0 && keys[j] < keys[j-1]; j-- {
			keys[j], keys[j-1] = keys[j-1], keys[j]
		}
	}
	return keys
}

func copyCounts(units map[int]int64) map[int]int64 {
	copied := make(map[int]int64, len(units))
	for id, count := range units {
		copied[id] = count
	}
	return copied
}

func stackCounts(stacks map[int]*stack) map[int]int64 {
	counts := make(map[int]int64, len(stacks))
	for id, s := range stacks {
		if s.count > 0 {
			counts[id] = s.count
		}
	}
	return counts
}

func lostCounts(initial, survivors map[int]int64) map[int]int64 {
	lost := make(map[int]int64)
	for id, count := range initial {
		if remaining := survivors[id]; remaining < count {
			lost[id] = count - remaining
		}
	}
	return lost
}

func debris(lost map[int]int64, factor float64) Debris {
	var result Debris
	for id, count := range lost {
		stats, ok := Stats(id)
		if !ok {
			continue
		}
		result.Metal += stats.Metal * float64(count) * factor
		result.Crystal += stats.Crystal * float64(count) * factor
	}
	return result
}
