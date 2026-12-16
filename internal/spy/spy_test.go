package spy

import (
	"math/rand"
	"testing"
)

func TestVisibilityThresholds(t *testing.T) {
	// Misma tecnología (MinAmount 0) con 1 sonda:
	// flota (>=0) y defensa (>=1) visibles; edificios (>=3) y tecnología (>=5) no.
	v := VisibilityFor(1, 1, 1)
	if !v.Fleet || !v.Defense {
		t.Fatalf("con 1 sonda debería ver flota y defensa: %+v", v)
	}
	if v.Buildings || v.Technology {
		t.Fatalf("con 1 sonda no debería ver edificios ni tecnología: %+v", v)
	}

	// Objetivo con más tecnología (4 vs 1): MinAmount = 9.
	v = VisibilityFor(9, 1, 4)
	if !v.Fleet {
		t.Fatalf("con 9 sondas debería ver la flota: %+v", v)
	}
	if v.Defense {
		t.Fatalf("con 9 sondas no debería ver la defensa (necesita 10): %+v", v)
	}

	// Atacante con más tecnología (4 vs 1): MinAmount = -9, todo visible con 1.
	v = VisibilityFor(1, 4, 1)
	if !v.Fleet || !v.Defense || !v.Buildings || !v.Technology {
		t.Fatalf("con ventaja tecnológica debería verlo todo: %+v", v)
	}
}

func TestResolveDeterministic(t *testing.T) {
	params := Params{Probes: 100, SenderSpyTech: 1, TargetSpyTech: 1}

	first := Resolve(params, rand.New(rand.NewSource(42)))
	second := Resolve(params, rand.New(rand.NewSource(42)))
	if first != second {
		t.Fatalf("misma semilla debería dar el mismo resultado: %+v vs %+v", first, second)
	}
}

func TestResolveRanges(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	result := Resolve(Params{Probes: 100, SenderSpyTech: 1, TargetSpyTech: 2}, rng)

	// maxChance = min((100/4) * (2/1), 100) = 50.
	if result.TargetChance < 0 || result.TargetChance > 50 {
		t.Fatalf("TargetChance = %d, want 0..50", result.TargetChance)
	}
	if result.SpyChance < 0 || result.SpyChance > 100 {
		t.Fatalf("SpyChance = %d, want 0..100", result.SpyChance)
	}
	if result.Detected != (result.TargetChance >= result.SpyChance) {
		t.Fatalf("Detected incoherente: %+v", result)
	}
}

func TestDetectionCap(t *testing.T) {
	// Muchísimas sondas: maxChance se limita a 100.
	rng := rand.New(rand.NewSource(1))
	result := Resolve(Params{Probes: 100000, SenderSpyTech: 1, TargetSpyTech: 1}, rng)
	if result.TargetChance > 100 {
		t.Fatalf("TargetChance = %d, want <= 100", result.TargetChance)
	}
}
