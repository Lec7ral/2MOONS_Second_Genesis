package moon

import (
	"math/rand"
	"testing"
	"time"
)

func TestCreateChance(t *testing.T) {
	cases := []struct {
		debris float64
		want   float64
	}{
		{100000, 1},   // 1%
		{2000000, 20}, // 20%, tope
		{50000, 1},    // round(0.5) = 1
		{0, 0},
	}
	for _, c := range cases {
		if got := CreateChance(c.debris, DefaultFactor, DefaultMaxChance); got != c.want {
			t.Fatalf("CreateChance(%v) = %v, want %v", c.debris, got, c.want)
		}
	}
}

func TestDiameter(t *testing.T) {
	rng := rand.New(rand.NewSource(1))

	// Determinista con la misma semilla.
	d1 := Diameter(5, rand.New(rand.NewSource(1)))
	d2 := Diameter(5, rand.New(rand.NewSource(1)))
	if d1 != d2 {
		t.Fatalf("diámetro no determinista: %d vs %d", d1, d2)
	}

	// Rango: sqrt(10+0)*1000 .. sqrt(20+60)*1000 para chance 0..20.
	for i := 0; i < 100; i++ {
		d := Diameter(20, rng)
		if d < 3162 || d > 8944 {
			t.Fatalf("diámetro fuera de rango: %d", d)
		}
	}
}

func TestDestroyChance(t *testing.T) {
	// (100 - sqrt(8000)) * sqrt(1) = 10.557 → 10.6
	if got := DestroyChance(8000, 1); got != 10.6 {
		t.Fatalf("DestroyChance(8000, 1) = %v, want 10.6", got)
	}
	// Se acota a 100.
	if got := DestroyChance(4000, 10); got != 100 {
		t.Fatalf("DestroyChance(4000, 10) = %v, want 100", got)
	}
	// Sin estrellas no hay chance.
	if got := DestroyChance(8000, 0); got != 0 {
		t.Fatalf("DestroyChance sin estrellas = %v, want 0", got)
	}
}

func TestFleetDestroyChance(t *testing.T) {
	// round(sqrt(4000)/2) = round(31.62) = 32
	if got := FleetDestroyChance(4000); got != 32 {
		t.Fatalf("FleetDestroyChance(4000) = %v, want 32", got)
	}
}

func TestMaxFields(t *testing.T) {
	if got := MaxFields(1, 1); got != 4 {
		t.Fatalf("MaxFields(1, 1) = %d, want 4", got)
	}
	if got := MaxFields(1, 0); got != 1 {
		t.Fatalf("MaxFields(1, 0) = %d, want 1", got)
	}
}

func TestPhalanxRange(t *testing.T) {
	cases := []struct{ level, want int }{
		{0, 0}, {1, 1}, {2, 3}, {3, 8}, {5, 24},
	}
	for _, c := range cases {
		if got := PhalanxRange(c.level); got != c.want {
			t.Fatalf("PhalanxRange(%d) = %d, want %d", c.level, got, c.want)
		}
	}
}

func TestPhalanxAllowed(t *testing.T) {
	// Nivel 2 → rango 3.
	if !PhalanxAllowed(2, 1, 10, 1, 13, 5000) {
		t.Fatal("debería permitir escanear a 3 sistemas")
	}
	if PhalanxAllowed(2, 1, 10, 1, 14, 5000) {
		t.Fatal("no debería llegar a 4 sistemas")
	}
	if PhalanxAllowed(2, 1, 10, 2, 10, 5000) {
		t.Fatal("no debería escanear otra galaxia")
	}
	if PhalanxAllowed(2, 1, 10, 1, 10, 4999) {
		t.Fatal("sin deuterio suficiente no debería escanear")
	}
	if PhalanxAllowed(0, 1, 10, 1, 10, 5000) {
		t.Fatal("sin falange no debería escanear")
	}
}

func TestJumpReady(t *testing.T) {
	now := time.Now()
	wait := time.Hour

	if !JumpReady(now.Add(-2*time.Hour), now, wait) {
		t.Fatal("tras 2h debería estar lista")
	}
	if JumpReady(now.Add(-30*time.Minute), now, wait) {
		t.Fatal("a los 30 min no debería estar lista")
	}
	if !JumpReady(time.Time{}, now, wait) {
		t.Fatal("sin uso previo debería estar lista")
	}
}
