// Package fleet implementa las fórmulas de vuelo del 2Moons original
// (class.FleetFunctions.php): velocidad de naves, distancia, duración de la
// misión y consumo de deuterio. Sin dependencias externas.
package fleet

import "math"

// MinFleetTime es la duración mínima de una misión, en segundos.
const MinFleetTime = 5

// Position es una coordenada espacial [galaxia, sistema, posición].
type Position struct {
	Galaxy int
	System int
	Planet int
}

// Techs son los niveles de tecnologías de motor del jugador.
type Techs struct {
	Combustion int
	Impulse    int
	Hyperspace int
}

// ShipSpec describe una nave con los datos de la tabla vars del original.
type ShipSpec struct {
	ID           int
	Name         string
	Speed        float64 // velocidad base (speed1)
	SpeedTech    int     // 1=combustión, 2=impulso, 3=hiperespacio, 4/5=especial
	Consumption  float64 // consumo base
	Consumption2 float64 // consumo alternativo (mejoras de motor)
	Capacity     float64 // capacidad de carga
	Attack       float64 // ataque
	Shield       float64 // escudo (columna defend)
}

// DefenseSpec describe una defensa o misil.
type DefenseSpec struct {
	ID        int
	Name      string
	Metal     float64
	Crystal   float64
	Deuterium float64
	Attack    float64
	Shield    float64
}

// Ships replica las naves del 2Moons original (elementos 202-220).
var Ships = map[int]ShipSpec{
	202: {202, "small_ship_cargo", 5000, 4, 10, 20, 5000, 5, 10},
	203: {203, "big_ship_cargo", 7500, 1, 50, 50, 25000, 5, 25},
	204: {204, "light_hunter", 12500, 1, 20, 20, 50, 50, 10},
	205: {205, "heavy_hunter", 10000, 2, 75, 75, 100, 150, 25},
	206: {206, "crusher", 15000, 2, 300, 300, 800, 400, 50},
	207: {207, "battle_ship", 10000, 3, 250, 250, 1500, 1000, 200},
	208: {208, "colonizer", 2500, 2, 1000, 1000, 7500, 50, 100},
	209: {209, "recycler", 2000, 1, 300, 300, 20000, 1, 10},
	210: {210, "spy_sonde", 100000000, 1, 1, 1, 5, 0, 0},
	211: {211, "bomber_ship", 4000, 5, 1000, 1000, 500, 1000, 500},
	212: {212, "solar_satelit", 0, 0, 0, 0, 0, 0, 0},
	213: {213, "destructor", 5000, 3, 1000, 1000, 2000, 2000, 500},
	214: {214, "dearth_star", 200, 3, 1, 1, 1000000, 200000, 50000},
	215: {215, "battleship", 10000, 3, 250, 250, 750, 700, 400},
	216: {216, "lune_noir", 900, 3, 250, 250, 15000000, 150000, 70000},
	217: {217, "ev_transporter", 6000, 3, 90, 90, 400000000, 50, 120},
	218: {218, "star_crasher", 10, 3, 10000, 10000, 50000000, 35000000, 2000000},
	219: {219, "giga_recykler", 7500, 3, 300, 300, 200000000, 1, 1000},
	220: {220, "dm_ship", 100, 3, 100000, 100000, 6000000, 5, 50000},
	502: {502, "interceptor_misil", 10000, 3, 0, 0, 0, 1, 1},
	503: {503, "interplanetary_misil", 10000, 3, 0, 0, 0, 12000, 1},
}

// Defenses replica las defensas y misiles del 2Moons original (401-411).
var Defenses = map[int]DefenseSpec{
	401: {401, "misil_launcher", 2000, 0, 0, 80, 20},
	402: {402, "small_laser", 1500, 500, 0, 100, 25},
	403: {403, "big_laser", 6000, 2000, 0, 250, 100},
	404: {404, "gauss_canyon", 20000, 15000, 2000, 1100, 200},
	405: {405, "ionic_canyon", 2000, 6000, 0, 150, 500},
	406: {406, "buster_canyon", 50000, 50000, 30000, 3000, 300},
	407: {407, "small_protection_shield", 10000, 10000, 0, 1, 2000},
	408: {408, "big_protection_shield", 50000, 50000, 0, 1, 10000},
	409: {409, "planet_protector", 10000000, 5000000, 2500000, 1, 1000000},
	410: {410, "graviton_canyon", 15000000, 15000000, 0, 500000, 80000},
	411: {411, "orbital_station", 5000000000, 2000000000, 500000000, 400000000, 2000000000},
}

// Distance calcula la distancia entre dos posiciones (GetTargetDistance).
func Distance(start, target Position) float64 {
	switch {
	case start.Galaxy != target.Galaxy:
		return float64(abs(start.Galaxy-target.Galaxy)) * 20000
	case start.System != target.System:
		return float64(abs(start.System-target.System))*95 + 2700
	case start.Planet != target.Planet:
		return float64(abs(start.Planet-target.Planet))*5 + 1000
	}
	return 5
}

// ShipSpeed devuelve la velocidad de una nave según las tecnologías del jugador.
func ShipSpeed(ship ShipSpec, techs Techs) float64 {
	tech := ship.SpeedTech
	switch tech {
	case 4:
		if techs.Impulse >= 5 {
			tech = 2
		} else {
			tech = 1
		}
	case 5:
		if techs.Hyperspace >= 8 {
			tech = 3
		} else {
			tech = 2
		}
	}

	switch tech {
	case 1:
		return ship.Speed * (1 + 0.1*float64(techs.Combustion))
	case 2:
		return ship.Speed * (1 + 0.2*float64(techs.Impulse))
	case 3:
		return ship.Speed * (1 + 0.3*float64(techs.Hyperspace))
	}
	return 0
}

// ShipConsumption devuelve el consumo base de una nave.
func ShipConsumption(ship ShipSpec, techs Techs) float64 {
	if (techs.Impulse >= 5 && ship.ID == 202) || (techs.Hyperspace >= 8 && ship.ID == 211) {
		return ship.Consumption2
	}
	return ship.Consumption
}

// MaxFleetSpeed devuelve la velocidad de la flota más lenta (0 si está vacía).
func MaxFleetSpeed(flota map[int]int64, techs Techs) float64 {
	maxSpeed := math.Inf(1)
	found := false
	for shipID := range flota {
		ship, ok := Ships[shipID]
		if !ok {
			continue
		}
		found = true
		maxSpeed = math.Min(maxSpeed, ShipSpeed(ship, techs))
	}
	if !found {
		return 0
	}
	return maxSpeed
}

// MissionDuration calcula la duración de la misión en segundos.
// speedPercent va de 10 (10%) a 100 (100%), gameSpeedFactor es
// fleet_speed/2500 y flyTimeFactor es el bonus de tiempo de vuelo (0 por defecto).
func MissionDuration(speedPercent, maxFleetSpeed, distance, gameSpeedFactor, flyTimeFactor float64) float64 {
	if speedPercent <= 0 || maxFleetSpeed <= 0 || gameSpeedFactor <= 0 {
		return 0
	}

	duration := 3500 / (speedPercent * 0.1)
	duration *= math.Sqrt(distance * 10 / maxFleetSpeed)
	duration += 10
	duration /= gameSpeedFactor
	duration *= math.Max(0, 1+flyTimeFactor)

	return math.Max(duration, MinFleetTime)
}

// Consumption calcula el deuterio necesario para la misión (GetFleetConsumption).
func Consumption(flota map[int]int64, missionDuration, distance, gameSpeedFactor float64, techs Techs) float64 {
	consumption := 0.0

	for shipID, count := range flota {
		ship, ok := Ships[shipID]
		if !ok || count <= 0 {
			continue
		}
		shipSpeed := ShipSpeed(ship, techs)
		if shipSpeed <= 0 {
			continue
		}

		speed := 35000 / (math.Round(missionDuration)*gameSpeedFactor - 10) *
			math.Sqrt(distance*10/shipSpeed)
		basicConsumption := ShipConsumption(ship, techs) * float64(count)
		consumption += basicConsumption * distance / 35000 * (speed/10 + 1) * (speed/10 + 1)
	}

	return math.Round(consumption) + 1
}

// Capacity devuelve la capacidad total de carga de una flota.
func Capacity(flota map[int]int64) float64 {
	total := 0.0
	for shipID, count := range flota {
		if ship, ok := Ships[shipID]; ok {
			total += ship.Capacity * float64(count)
		}
	}
	return total
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
