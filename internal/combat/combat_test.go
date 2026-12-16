package combat

import (
	"math"
	"math/rand"
	"testing"
)

func approx(a, b float64) bool {
	return math.Abs(a-b) < 1e-6
}

func TestStats(t *testing.T) {
	cargo, ok := Stats(202)
	if !ok {
		t.Fatal("202 debería tener stats")
	}
	// Carguero pequeño: ataque 5, escudo 10, casco (2000+2000)/10 = 400.
	if cargo.Attack != 5 || cargo.Shield != 10 || cargo.Hull != 400 {
		t.Fatalf("stats 202 = %+v", cargo)
	}

	launcher, ok := Stats(401)
	if !ok {
		t.Fatal("401 debería tener stats")
	}
	// Lanzamisiles: ataque 80, escudo 20, casco 2000/10 = 200.
	if launcher.Attack != 80 || launcher.Shield != 20 || launcher.Hull != 200 {
		t.Fatalf("stats 401 = %+v", launcher)
	}

	if _, ok := Stats(9999); ok {
		t.Fatal("9999 no debería tener stats")
	}
}

func TestRapidFireData(t *testing.T) {
	if got := rapidFire(214, 210); got != 1250 {
		t.Fatalf("RF estrella de la muerte vs sonda = %d, want 1250", got)
	}
	if got := rapidFire(216, 214); got != 1 {
		t.Fatalf("RF lune noir vs estrella = %d, want 1", got)
	}
	if got := rapidFire(202, 999); got != 0 {
		t.Fatalf("RF 202 vs 999 = %d, want 0", got)
	}
}

func TestAttackerWins(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	result := Resolve(
		NewSide(map[int]int64{215: 1}), // acorazado
		NewSide(map[int]int64{204: 1}), // caza ligero
		DefaultConfig(), rng)

	if result.Winner != "attacker" {
		t.Fatalf("Winner = %q, want attacker", result.Winner)
	}
	if len(result.DefenderSurvivors) != 0 {
		t.Fatalf("DefenderSurvivors = %v, want vacío", result.DefenderSurvivors)
	}
	if result.AttackerSurvivors[215] != 1 {
		t.Fatalf("AttackerSurvivors = %v, want el acorazado intacto", result.AttackerSurvivors)
	}
	// Escombros del caza: metal 3000*0.3 = 900, cristal 1000*0.3 = 300.
	if !approx(result.DefenderDebris.Metal, 900) || !approx(result.DefenderDebris.Crystal, 300) {
		t.Fatalf("DefenderDebris = %+v", result.DefenderDebris)
	}
}

func TestDefenderWins(t *testing.T) {
	rng := rand.New(rand.NewSource(2))
	result := Resolve(
		NewSide(map[int]int64{204: 1}),
		NewSide(map[int]int64{215: 1}),
		DefaultConfig(), rng)

	if result.Winner != "defender" {
		t.Fatalf("Winner = %q, want defender", result.Winner)
	}
	if len(result.AttackerSurvivors) != 0 {
		t.Fatalf("AttackerSurvivors = %v, want vacío", result.AttackerSurvivors)
	}
}

func TestShieldAbsorbsToDraw(t *testing.T) {
	rng := rand.New(rand.NewSource(3))
	result := Resolve(
		NewSide(map[int]int64{204: 1}), // caza: ataque 50
		NewSide(map[int]int64{407: 1}), // escudo pequeño: escudo 2000, ataque 1
		DefaultConfig(), rng)

	if result.Winner != "draw" {
		t.Fatalf("Winner = %q, want draw", result.Winner)
	}
	if result.Rounds != 6 {
		t.Fatalf("Rounds = %d, want 6", result.Rounds)
	}
	if result.AttackerSurvivors[204] != 1 || result.DefenderSurvivors[407] != 1 {
		t.Fatalf("ambos deberían sobrevivir: %v / %v", result.AttackerSurvivors, result.DefenderSurvivors)
	}
}

func TestRapidFireDeathStar(t *testing.T) {
	rng := rand.New(rand.NewSource(4))
	result := Resolve(
		NewSide(map[int]int64{214: 1}),
		NewSide(map[int]int64{204: 100}),
		DefaultConfig(), rng)

	if result.Winner != "attacker" {
		t.Fatalf("Winner = %q, want attacker", result.Winner)
	}
	if len(result.DefenderSurvivors) != 0 {
		t.Fatalf("DefenderSurvivors = %v, want vacío", result.DefenderSurvivors)
	}
	if result.DefenderDebris.Metal <= 0 {
		t.Fatalf("debería haber escombros del defensor: %+v", result.DefenderDebris)
	}
}

func TestEmptyBattle(t *testing.T) {
	result := Resolve(NewSide(nil), NewSide(nil), DefaultConfig(), rand.New(rand.NewSource(5)))
	if result.Winner != "draw" || result.Rounds != 0 {
		t.Fatalf("resultado = %+v, want draw sin rondas", result)
	}
}
