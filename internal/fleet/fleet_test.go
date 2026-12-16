package fleet

import (
	"math"
	"testing"
)

func approx(got, want float64) bool {
	return math.Abs(got-want) < 1e-9
}

func TestDistance(t *testing.T) {
	base := Position{Galaxy: 1, System: 5, Planet: 3}

	cases := []struct {
		target Position
		want   float64
	}{
		{Position{Galaxy: 2, System: 5, Planet: 3}, 20000},
		{Position{Galaxy: 1, System: 6, Planet: 3}, 2795}, // 95 + 2700
		{Position{Galaxy: 1, System: 5, Planet: 4}, 1005}, // 5 + 1000
		{Position{Galaxy: 1, System: 5, Planet: 3}, 5},    // misma posición
	}

	for _, c := range cases {
		if got := Distance(base, c.target); !approx(got, c.want) {
			t.Fatalf("Distance(%v, %v) = %v, want %v", base, c.target, got, c.want)
		}
	}
}

func TestShipSpeed(t *testing.T) {
	cargo := Ships[202]
	hunter := Ships[204]
	bomber := Ships[211]

	cases := []struct {
		name  string
		ship  ShipSpec
		techs Techs
		want  float64
	}{
		{"carga combustión 2", cargo, Techs{Combustion: 2}, 6000},   // 5000 * 1.2
		{"carga impulso 5", cargo, Techs{Impulse: 5}, 10000},        // 5000 * (1+0.2*5)
		{"caza combustión 3", hunter, Techs{Combustion: 3}, 16250},  // 12500 * 1.3
		{"bombardero hiper 8", bomber, Techs{Hyperspace: 8}, 13600}, // 4000 * (1+0.3*8)
		{"bombardero sin hiper", bomber, Techs{}, 4000},             // tech 5 → impulso
	}

	for _, c := range cases {
		if got := ShipSpeed(c.ship, c.techs); !approx(got, c.want) {
			t.Fatalf("%s: ShipSpeed = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestMissionDuration(t *testing.T) {
	// 3500/(100*0.1) * sqrt(100*10/1000) + 10 = 350 + 10 = 360
	if got := MissionDuration(100, 1000, 100, 1, 0); !approx(got, 360) {
		t.Fatalf("MissionDuration 100%% = %v, want 360", got)
	}

	// 3500/(50*0.1) * 1 + 10 = 710
	if got := MissionDuration(50, 1000, 100, 1, 0); !approx(got, 710) {
		t.Fatalf("MissionDuration 50%% = %v, want 710", got)
	}

	// Velocidad del universo x2: la mitad de duración.
	if got := MissionDuration(100, 1000, 100, 2, 0); !approx(got, 180) {
		t.Fatalf("MissionDuration gameSpeed 2 = %v, want 180", got)
	}

	// Se respeta el mínimo de 5 segundos.
	if got := MissionDuration(100, 1000, 100, 1000, 0); !approx(got, MinFleetTime) {
		t.Fatalf("MissionDuration mínima = %v, want %v", got, MinFleetTime)
	}
}

func TestMaxFleetSpeed(t *testing.T) {
	techs := Techs{}
	if got := MaxFleetSpeed(map[int]int64{204: 4, 210: 1}, techs); !approx(got, 12500) {
		t.Fatalf("MaxFleetSpeed = %v, want 12500 (la más lenta)", got)
	}
	if got := MaxFleetSpeed(map[int]int64{}, techs); got != 0 {
		t.Fatalf("MaxFleetSpeed vacía = %v, want 0", got)
	}
	// El satélite solar no se puede mover.
	if got := MaxFleetSpeed(map[int]int64{212: 1}, techs); got != 0 {
		t.Fatalf("MaxFleetSpeed satélite = %v, want 0", got)
	}
}

func TestCapacity(t *testing.T) {
	// 2 cargueros pequeños (5000) + 4 cazas ligeros (50) = 10200
	if got := Capacity(map[int]int64{202: 2, 204: 4}); !approx(got, 10200) {
		t.Fatalf("Capacity = %v, want 10200", got)
	}
}

func TestConsumption(t *testing.T) {
	// Sonda de espionaje: velocidad 1e8, consumo 1.
	// distancia 35000, duración 110s, gameSpeedFactor 1 →
	// spd = 350 * sqrt(350000/1e8) ≈ 20.706 → (spd/10+1)² ≈ 9.4288 → round 9 + 1 = 10.
	if got := Consumption(map[int]int64{210: 1}, 110, 35000, 1, Techs{}); got != 10 {
		t.Fatalf("Consumption 1 sonda = %v, want 10", got)
	}

	// Dos sondas duplican el consumo base: round(18.857) + 1 = 20.
	if got := Consumption(map[int]int64{210: 2}, 110, 35000, 1, Techs{}); got != 20 {
		t.Fatalf("Consumption 2 sondas = %v, want 20", got)
	}

	// A mayor distancia, mayor consumo.
	far := Consumption(map[int]int64{210: 1}, 110, 70000, 1, Techs{})
	near := Consumption(map[int]int64{210: 1}, 110, 35000, 1, Techs{})
	if far <= near {
		t.Fatalf("Consumption lejana = %v, debería superar a %v", far, near)
	}
}
