package construction

import (
	"testing"
	"time"
)

func approx(got, want float64) bool {
	diff := got - want
	return diff < 1e-6 && diff > -1e-6
}

func TestPrice(t *testing.T) {
	mine, ok := Get(1)
	if !ok {
		t.Fatal("elemento 1 no encontrado")
	}

	// Nivel 0: coste base.
	p := Price(mine, 0)
	if !approx(p.Metal, 60) || !approx(p.Crystal, 15) {
		t.Fatalf("precio nivel 0 = %+v", p)
	}

	// Nivel 2: base * 1.5^2 = base * 2.25.
	p = Price(mine, 2)
	if !approx(p.Metal, 135) || !approx(p.Crystal, 33.75) {
		t.Fatalf("precio nivel 2 = %+v", p)
	}
}

func TestBuildTime(t *testing.T) {
	mine, _ := Get(1)
	price := Price(mine, 0) // 75 de metal+cristal
	opts := DefaultTimeOptions()

	// 75 / 2500 * 3600 = 108 segundos.
	if got := BuildTime(mine, price, opts); got != 108*time.Second {
		t.Fatalf("BuildTime = %v, want 108s", got)
	}

	// Fábrica de robots 5: 75 / (2500*6) * 3600 = 18 segundos.
	opts.RobotFactory = 5
	if got := BuildTime(mine, price, opts); got != 18*time.Second {
		t.Fatalf("BuildTime con robot 5 = %v, want 18s", got)
	}
}

func TestResearchTime(t *testing.T) {
	spy, _ := Get(106)
	price := Price(spy, 0) // 1200 de metal+cristal
	opts := DefaultTimeOptions()

	// 1200 / 1000 / 1 * 3600 = 4320 segundos.
	if got := BuildTime(spy, price, opts); got != 4320*time.Second {
		t.Fatalf("BuildTime investigación = %v, want 4320s", got)
	}
}

func TestMinBuildTime(t *testing.T) {
	mine, _ := Get(1)
	opts := DefaultTimeOptions()
	opts.MinBuildTime = time.Minute
	if got := BuildTime(mine, Resources{Metal: 1}, opts); got != time.Minute {
		t.Fatalf("BuildTime = %v, want el mínimo de 1m", got)
	}
}

func TestShipPrice(t *testing.T) {
	cargo, ok := Get(202)
	if !ok || cargo.Kind != Ship {
		t.Fatal("202 debería ser una nave")
	}

	price := Price(cargo, 0)
	if !approx(price.Metal, 2000) || !approx(price.Crystal, 2000) {
		t.Fatalf("precio carguero = %+v", price)
	}

	// Factor 1: el precio unitario no crece con el nivel.
	if other := Price(cargo, 7); !approx(other.Metal, 2000) {
		t.Fatalf("precio carguero nivel 7 = %v, want 2000", other.Metal)
	}
}

func TestShipBuildTime(t *testing.T) {
	cargo, _ := Get(202)
	opts := DefaultTimeOptions()

	// (2000+2000) / 2500 * 3600 = 5760 s.
	if got := BuildTime(cargo, Resources{Metal: 2000, Crystal: 2000}, opts); got != 5760*time.Second {
		t.Fatalf("BuildTime nave = %v, want 5760s", got)
	}

	// Hangar 4: 4000 / (2500*5) * 3600 = 1152 s.
	opts.Hangar = 4
	if got := BuildTime(cargo, Resources{Metal: 2000, Crystal: 2000}, opts); got != 1152*time.Second {
		t.Fatalf("BuildTime nave con hangar 4 = %v, want 1152s", got)
	}

	// Nano fábrica 1: la mitad, 576 s.
	opts.NanoFactory = 1
	if got := BuildTime(cargo, Resources{Metal: 2000, Crystal: 2000}, opts); got != 576*time.Second {
		t.Fatalf("BuildTime nave con nano 1 = %v, want 576s", got)
	}
}

func TestDefenseBuildTime(t *testing.T) {
	launcher, _ := Get(401)
	// 2000 / 2500 * 3600 = 2880 s.
	if got := BuildTime(launcher, Resources{Metal: 2000}, DefaultTimeOptions()); got != 2880*time.Second {
		t.Fatalf("BuildTime defensa = %v, want 2880s", got)
	}
}

func TestMissingRequirements(t *testing.T) {
	levels := map[int]int{21: 1, 115: 1}
	lookup := func(id int) int { return levels[id] }

	// Caza ligero (204): hangar 1 y combustión 1 → cumplido.
	if missing := MissingRequirements(204, lookup); len(missing) != 0 {
		t.Fatalf("204 no debería tener requisitos pendientes: %v", missing)
	}

	// Carguero pequeño (202): hangar 2 y combustión 2.
	missing := MissingRequirements(202, lookup)
	if len(missing) != 2 {
		t.Fatalf("202 debería tener 2 requisitos pendientes: %v", missing)
	}
	if missing[0].ElementID != 21 || missing[0].Required != 2 || missing[0].Current != 1 {
		t.Fatalf("primer requisito de 202 = %+v", missing[0])
	}

	// La planta solar (4) no tiene requisitos.
	if missing := MissingRequirements(4, lookup); len(missing) != 0 {
		t.Fatalf("4 no debería tener requisitos: %v", missing)
	}

	// Sonda de espionaje (210) sin nada construido: hangar 3, combustión 3 y espionaje 2.
	missing = MissingRequirements(210, func(int) int { return 0 })
	if len(missing) != 3 {
		t.Fatalf("210 debería tener 3 requisitos pendientes: %v", missing)
	}
	if formatted := FormatRequirements(missing); formatted != "21 (nivel 0/3), 106 (nivel 0/2), 115 (nivel 0/3)" {
		t.Fatalf("FormatRequirements = %q", formatted)
	}
}
