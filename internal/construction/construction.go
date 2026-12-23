// Package construction contiene los datos y fórmulas del 2Moons original para
// costes y tiempos de construcción e investigación. Sin dependencias externas.
package construction

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

// Kind es el tipo de elemento construible.
type Kind int

const (
	Building Kind = iota
	Research
	Ship
	Defense
)

// Resources es un coste o una cantidad de recursos.
type Resources struct {
	Metal     float64
	Crystal   float64
	Deuterium float64
	Energy    float64
}

// Element describe un edificio o tecnología.
type Element struct {
	ID     int
	Name   string
	Kind   Kind
	Cost   Resources // coste en el nivel 0
	Factor float64   // multiplicador de coste por nivel
}

// TimeOptions son los parámetros que afectan al tiempo de construcción.
type TimeOptions struct {
	GameSpeed          float64
	RobotFactory       int
	NanoFactory        int
	Hangar             int
	Laboratory         int
	University         int
	FactorUniversity   float64
	MinBuildTime       time.Duration
	BuildTimeFactor    float64
	ResearchTimeFactor float64
}

// DefaultTimeOptions reproduce la configuración por defecto del 2Moons.
func DefaultTimeOptions() TimeOptions {
	return TimeOptions{GameSpeed: 2500, FactorUniversity: 8, MinBuildTime: time.Second,
		BuildTimeFactor: 1, ResearchTimeFactor: 1}
}

// registry replica los costes de la tabla vars del 2Moons original.
var registry = map[int]Element{
	// Edificios
	1:  {ID: 1, Name: "metal_mine", Kind: Building, Cost: Resources{Metal: 60, Crystal: 15}, Factor: 1.5},
	2:  {ID: 2, Name: "crystal_mine", Kind: Building, Cost: Resources{Metal: 48, Crystal: 24}, Factor: 1.5},
	3:  {ID: 3, Name: "deuterium_sintetizer", Kind: Building, Cost: Resources{Metal: 225, Crystal: 75}, Factor: 1.5},
	4:  {ID: 4, Name: "solar_plant", Kind: Building, Cost: Resources{Metal: 75, Crystal: 30}, Factor: 1.5},
	12: {ID: 12, Name: "fusion_plant", Kind: Building, Cost: Resources{Metal: 900, Crystal: 360, Deuterium: 180}, Factor: 2},
	14: {ID: 14, Name: "robot_factory", Kind: Building, Cost: Resources{Metal: 400, Crystal: 120, Deuterium: 200}, Factor: 2},
	15: {ID: 15, Name: "nano_factory", Kind: Building, Cost: Resources{Metal: 1000000, Crystal: 500000, Deuterium: 100000}, Factor: 2},
	21: {ID: 21, Name: "hangar", Kind: Building, Cost: Resources{Metal: 400, Crystal: 200, Deuterium: 100}, Factor: 2},
	22: {ID: 22, Name: "metal_store", Kind: Building, Cost: Resources{Metal: 2000}, Factor: 2},
	23: {ID: 23, Name: "crystal_store", Kind: Building, Cost: Resources{Metal: 2000, Crystal: 1000}, Factor: 2},
	24: {ID: 24, Name: "deuterium_store", Kind: Building, Cost: Resources{Metal: 2000, Crystal: 2000}, Factor: 2},
	31: {ID: 31, Name: "laboratory", Kind: Building, Cost: Resources{Metal: 200, Crystal: 400, Deuterium: 200}, Factor: 2},
	33: {ID: 33, Name: "terraformer", Kind: Building, Cost: Resources{Crystal: 50000, Deuterium: 100000}, Factor: 2},
	34: {ID: 34, Name: "ally_deposit", Kind: Building, Cost: Resources{Metal: 20000, Crystal: 40000}, Factor: 2},
	41: {ID: 41, Name: "moon_base", Kind: Building, Cost: Resources{Metal: 20000, Crystal: 40000, Deuterium: 20000}, Factor: 2},
	42: {ID: 42, Name: "phalanx", Kind: Building, Cost: Resources{Metal: 20000, Crystal: 40000, Deuterium: 20000}, Factor: 2},
	43: {ID: 43, Name: "jump_gate", Kind: Building, Cost: Resources{Metal: 2000000, Crystal: 4000000, Deuterium: 2000000}, Factor: 2},
	44: {ID: 44, Name: "silo", Kind: Building, Cost: Resources{Metal: 20000, Crystal: 20000, Deuterium: 1000}, Factor: 2},

	// Tecnologías
	106: {ID: 106, Name: "spy_tech", Kind: Research, Cost: Resources{Metal: 200, Crystal: 1000, Deuterium: 200}, Factor: 2},
	108: {ID: 108, Name: "computer_tech", Kind: Research, Cost: Resources{Crystal: 400, Deuterium: 600}, Factor: 2},
	109: {ID: 109, Name: "military_tech", Kind: Research, Cost: Resources{Metal: 800, Crystal: 200}, Factor: 2},
	110: {ID: 110, Name: "defence_tech", Kind: Research, Cost: Resources{Metal: 200, Crystal: 600}, Factor: 2},
	111: {ID: 111, Name: "shield_tech", Kind: Research, Cost: Resources{Metal: 1000}, Factor: 2},
	113: {ID: 113, Name: "energy_tech", Kind: Research, Cost: Resources{Crystal: 800, Deuterium: 400}, Factor: 2},
	114: {ID: 114, Name: "hyperspace_tech", Kind: Research, Cost: Resources{Crystal: 4000, Deuterium: 2000}, Factor: 2},
	115: {ID: 115, Name: "combustion_tech", Kind: Research, Cost: Resources{Metal: 400, Deuterium: 600}, Factor: 2},
	117: {ID: 117, Name: "impulse_motor_tech", Kind: Research, Cost: Resources{Metal: 2000, Crystal: 4000, Deuterium: 600}, Factor: 2},
	118: {ID: 118, Name: "hyperspace_motor_tech", Kind: Research, Cost: Resources{Metal: 10000, Crystal: 20000, Deuterium: 6000}, Factor: 2},
	120: {ID: 120, Name: "laser_tech", Kind: Research, Cost: Resources{Metal: 200, Crystal: 100}, Factor: 2},
	121: {ID: 121, Name: "ionic_tech", Kind: Research, Cost: Resources{Metal: 1000, Crystal: 300, Deuterium: 100}, Factor: 2},
	122: {ID: 122, Name: "buster_tech", Kind: Research, Cost: Resources{Metal: 2000, Crystal: 4000, Deuterium: 1000}, Factor: 2},
	123: {ID: 123, Name: "intergalactic_tech", Kind: Research, Cost: Resources{Metal: 240000, Crystal: 400000, Deuterium: 160000}, Factor: 2},
	124: {ID: 124, Name: "expedition_tech", Kind: Research, Cost: Resources{Metal: 4000, Crystal: 8000, Deuterium: 4000}, Factor: 1.75},
	131: {ID: 131, Name: "metal_proc_tech", Kind: Research, Cost: Resources{Metal: 750, Crystal: 500, Deuterium: 250}, Factor: 2},
	132: {ID: 132, Name: "crystal_proc_tech", Kind: Research, Cost: Resources{Metal: 1000, Crystal: 750, Deuterium: 500}, Factor: 2},
	133: {ID: 133, Name: "deuterium_proc_tech", Kind: Research, Cost: Resources{Metal: 1250, Crystal: 1000, Deuterium: 750}, Factor: 2},
	199: {ID: 199, Name: "graviton_tech", Kind: Research, Cost: Resources{Energy: 300000}, Factor: 3},

	// Naves (factor 1: el coste no crece por nivel; se multiplica por cantidad)
	202: {ID: 202, Name: "small_ship_cargo", Kind: Ship, Cost: Resources{Metal: 2000, Crystal: 2000}, Factor: 1},
	203: {ID: 203, Name: "big_ship_cargo", Kind: Ship, Cost: Resources{Metal: 6000, Crystal: 6000}, Factor: 1},
	204: {ID: 204, Name: "light_hunter", Kind: Ship, Cost: Resources{Metal: 3000, Crystal: 1000}, Factor: 1},
	205: {ID: 205, Name: "heavy_hunter", Kind: Ship, Cost: Resources{Metal: 6000, Crystal: 4000}, Factor: 1},
	206: {ID: 206, Name: "crusher", Kind: Ship, Cost: Resources{Metal: 20000, Crystal: 7000, Deuterium: 2000}, Factor: 1},
	207: {ID: 207, Name: "battle_ship", Kind: Ship, Cost: Resources{Metal: 45000, Crystal: 15000}, Factor: 1},
	208: {ID: 208, Name: "colonizer", Kind: Ship, Cost: Resources{Metal: 10000, Crystal: 20000, Deuterium: 10000}, Factor: 1},
	209: {ID: 209, Name: "recycler", Kind: Ship, Cost: Resources{Metal: 10000, Crystal: 6000, Deuterium: 2000}, Factor: 1},
	210: {ID: 210, Name: "spy_sonde", Kind: Ship, Cost: Resources{Crystal: 1000}, Factor: 1},
	211: {ID: 211, Name: "bomber_ship", Kind: Ship, Cost: Resources{Metal: 50000, Crystal: 25000, Deuterium: 15000}, Factor: 1},
	212: {ID: 212, Name: "solar_satelit", Kind: Ship, Cost: Resources{Crystal: 2000, Deuterium: 500}, Factor: 1},
	213: {ID: 213, Name: "destructor", Kind: Ship, Cost: Resources{Metal: 60000, Crystal: 50000, Deuterium: 15000}, Factor: 1},
	214: {ID: 214, Name: "dearth_star", Kind: Ship, Cost: Resources{Metal: 5000000, Crystal: 4000000, Deuterium: 1000000}, Factor: 1},
	215: {ID: 215, Name: "battleship", Kind: Ship, Cost: Resources{Metal: 30000, Crystal: 40000, Deuterium: 15000}, Factor: 1},
	216: {ID: 216, Name: "lune_noir", Kind: Ship, Cost: Resources{Metal: 8000000, Crystal: 2000000, Deuterium: 1500000}, Factor: 1},
	217: {ID: 217, Name: "ev_transporter", Kind: Ship, Cost: Resources{Metal: 35000, Crystal: 20000, Deuterium: 1500}, Factor: 1},
	218: {ID: 218, Name: "star_crasher", Kind: Ship, Cost: Resources{Metal: 275000000, Crystal: 130000000, Deuterium: 60000000}, Factor: 1},
	219: {ID: 219, Name: "giga_recykler", Kind: Ship, Cost: Resources{Metal: 1000000, Crystal: 600000, Deuterium: 200000}, Factor: 1},
	220: {ID: 220, Name: "dm_ship", Kind: Ship, Cost: Resources{Metal: 6000000, Crystal: 7000000, Deuterium: 3000000}, Factor: 1},
	502: {ID: 502, Name: "interceptor_misil", Kind: Ship, Cost: Resources{Metal: 8000, Deuterium: 2000}, Factor: 1},
	503: {ID: 503, Name: "interplanetary_misil", Kind: Ship, Cost: Resources{Metal: 12500, Crystal: 2500, Deuterium: 10000}, Factor: 1},

	// Defensas
	401: {ID: 401, Name: "misil_launcher", Kind: Defense, Cost: Resources{Metal: 2000}, Factor: 1},
	402: {ID: 402, Name: "small_laser", Kind: Defense, Cost: Resources{Metal: 1500, Crystal: 500}, Factor: 1},
	403: {ID: 403, Name: "big_laser", Kind: Defense, Cost: Resources{Metal: 6000, Crystal: 2000}, Factor: 1},
	404: {ID: 404, Name: "gauss_canyon", Kind: Defense, Cost: Resources{Metal: 20000, Crystal: 15000, Deuterium: 2000}, Factor: 1},
	405: {ID: 405, Name: "ionic_canyon", Kind: Defense, Cost: Resources{Metal: 2000, Crystal: 6000}, Factor: 1},
	406: {ID: 406, Name: "buster_canyon", Kind: Defense, Cost: Resources{Metal: 50000, Crystal: 50000, Deuterium: 30000}, Factor: 1},
	407: {ID: 407, Name: "small_protection_shield", Kind: Defense, Cost: Resources{Metal: 10000, Crystal: 10000}, Factor: 1},
	408: {ID: 408, Name: "big_protection_shield", Kind: Defense, Cost: Resources{Metal: 50000, Crystal: 50000}, Factor: 1},
	409: {ID: 409, Name: "planet_protector", Kind: Defense, Cost: Resources{Metal: 10000000, Crystal: 5000000, Deuterium: 2500000}, Factor: 1},
	410: {ID: 410, Name: "graviton_canyon", Kind: Defense, Cost: Resources{Metal: 15000000, Crystal: 15000000}, Factor: 1},
	411: {ID: 411, Name: "orbital_station", Kind: Defense, Cost: Resources{Metal: 5000000000, Crystal: 2000000000, Deuterium: 500000000}, Factor: 1},
}

// Requirements replica fielmente vars_requriements del 2Moons original.
// Sincronizado con: node scripts/sync-gamedata.mjs
var Requirements = map[int]map[int]int{
	6: {14: 20, 15: 4, 31: 22, 108: 12, 123: 3},
	12: {3: 5, 113: 3},
	15: {14: 10, 108: 10},
	21: {14: 2},
	33: {15: 1, 113: 12},
	42: {41: 1},
	43: {41: 1, 114: 7},
	44: {21: 1},
	106: {31: 3},
	108: {31: 1},
	109: {31: 4},
	110: {31: 6, 113: 3},
	111: {31: 2},
	113: {31: 1},
	114: {31: 7, 110: 5, 113: 5},
	115: {31: 1, 113: 1},
	117: {31: 2, 113: 1},
	118: {31: 7, 114: 3},
	120: {31: 1, 113: 2},
	121: {31: 4, 113: 4, 120: 5},
	122: {31: 5, 113: 8, 120: 10, 121: 5},
	123: {31: 10, 108: 8, 114: 8},
	124: {31: 3, 106: 3, 117: 3},
	131: {31: 8, 113: 5},
	132: {31: 8, 113: 5},
	133: {31: 8, 113: 5},
	199: {31: 12},
	202: {21: 2, 115: 2},
	203: {21: 4, 115: 6},
	204: {21: 1, 115: 1},
	205: {21: 3, 111: 2, 117: 2},
	206: {21: 5, 117: 4, 121: 2},
	207: {21: 7, 118: 4},
	208: {21: 4, 117: 3},
	209: {21: 4, 110: 2, 115: 6},
	210: {21: 3, 106: 2, 115: 3},
	211: {21: 8, 117: 6, 122: 5},
	212: {21: 1},
	213: {21: 9, 114: 5, 118: 6},
	214: {21: 12, 114: 6, 118: 7, 199: 1},
	215: {21: 8, 114: 5, 118: 5, 120: 12},
	216: {21: 15, 106: 12, 109: 14, 110: 14, 111: 15, 114: 10, 120: 20, 199: 3},
	217: {21: 14, 110: 14, 111: 10, 114: 10, 117: 15},
	218: {21: 18, 109: 20, 110: 20, 111: 20, 114: 15, 118: 20, 120: 25, 199: 8},
	219: {21: 15, 109: 15, 110: 15, 111: 15, 118: 8},
	220: {21: 9, 114: 5, 118: 6},
	401: {21: 1},
	402: {21: 2, 113: 1, 120: 3},
	403: {21: 4, 113: 3, 120: 6},
	404: {21: 6, 109: 3, 110: 1, 113: 6},
	405: {21: 4, 121: 4},
	406: {21: 8, 122: 7},
	407: {21: 1, 110: 2},
	408: {21: 6, 110: 6},
	409: {609: 1},
	410: {21: 18, 109: 20, 199: 7},
	411: {21: 20, 108: 15, 110: 22, 111: 25, 113: 20, 122: 20, 199: 10, 608: 2},
	502: {21: 1, 44: 2},
	503: {21: 1, 44: 4, 117: 1},
	603: {601: 5},
	604: {602: 5},
	605: {601: 10, 603: 2},
	606: {601: 10, 603: 2},
	607: {605: 1},
	608: {606: 1},
	609: {601: 20, 603: 10, 605: 3, 606: 3, 607: 2, 608: 2},
	610: {602: 10, 604: 5},
	611: {602: 10, 604: 5},
	612: {610: 1},
	613: {611: 1},
	614: {602: 20, 604: 10, 610: 2, 611: 2, 612: 1, 613: 3},
	615: {609: 1, 614: 1},
}

// Requirement es un requisito tecnológico no cumplido.
type Requirement struct {
	ElementID int
	Required  int
	Current   int
}

func (r Requirement) String() string {
	return fmt.Sprintf("%d (nivel %d/%d)", r.ElementID, r.Current, r.Required)
}

// LevelLookup devuelve el nivel actual de un elemento para el jugador/planeta.
type LevelLookup func(elementID int) int

// MissingRequirements devuelve los requisitos que aún no se cumplen, ordenados
// por ID de elemento.
func MissingRequirements(elementID int, lookup LevelLookup) []Requirement {
	missing := make([]Requirement, 0)
	for id, required := range Requirements[elementID] {
		if current := lookup(id); current < required {
			missing = append(missing, Requirement{ElementID: id, Required: required, Current: current})
		}
	}
	sort.Slice(missing, func(i, j int) bool { return missing[i].ElementID < missing[j].ElementID })
	return missing
}

// FormatRequirements resume una lista de requisitos no cumplidos.
func FormatRequirements(missing []Requirement) string {
	parts := make([]string, len(missing))
	for i, requirement := range missing {
		parts[i] = requirement.String()
	}
	return strings.Join(parts, ", ")
}

// Get devuelve los datos de un elemento por su ID.
func Get(elementID int) (Element, bool) {
	e, ok := registry[elementID]
	return e, ok
}

// All devuelve una copia ordenada de todos los elementos del registro.
func All() []Element {
	ids := make([]int, 0, len(registry))
	for id := range registry {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	out := make([]Element, 0, len(ids))
	for _, id := range ids {
		out = append(out, registry[id])
	}
	return out
}

// Price calcula el coste de subir un elemento desde currentLevel.
func Price(e Element, currentLevel int) Resources {
	price := e.Cost
	if e.Factor != 0 && e.Factor != 1 {
		multiplier := math.Pow(e.Factor, float64(currentLevel))
		price.Metal *= multiplier
		price.Crystal *= multiplier
		price.Deuterium *= multiplier
		price.Energy *= multiplier
	}
	return price
}

// BuildTime calcula la duración de una construcción o investigación.
func BuildTime(e Element, price Resources, o TimeOptions) time.Duration {
	var seconds float64

	switch e.Kind {
	case Building:
		seconds = (price.Metal + price.Crystal) /
			(o.GameSpeed * (1 + float64(o.RobotFactory))) *
			math.Pow(0.5, float64(o.NanoFactory)) * 3600
	case Research:
		seconds = (price.Metal + price.Crystal) /
			(1000 * (1 + float64(o.Laboratory))) /
			(o.GameSpeed / 2500) *
			math.Pow(1-o.FactorUniversity/100, float64(o.University)) * 3600
	case Ship, Defense:
		seconds = (price.Metal + price.Crystal) /
			(o.GameSpeed * (1 + float64(o.Hangar))) *
			math.Pow(0.5, float64(o.NanoFactory)) * 3600
	}

	if e.Kind == Research && o.ResearchTimeFactor > 0 {
		seconds *= o.ResearchTimeFactor
	} else if e.Kind != Research && o.BuildTimeFactor > 0 {
		seconds *= o.BuildTimeFactor
	}

	duration := time.Duration(seconds) * time.Second
	if duration < o.MinBuildTime {
		return o.MinBuildTime
	}
	return duration
}
