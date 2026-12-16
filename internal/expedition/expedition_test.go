package expedition

import (
	"math/rand"
	"reflect"
	"testing"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/fleet"
)

func params() Params {
	return Params{
		Ships:     map[int]int64{204: 50, 207: 5, 209: 1},
		Capacity:  100000,
		TopPoints: 200000,
	}
}

func TestPoints(t *testing.T) {
	// Carguero pequeño: (2000+2000)*5/1000 = 20.
	if got := Points(map[int]int64{202: 1}); got != 20 {
		t.Fatalf("Points = %v, want 20", got)
	}
}

func TestDeterministic(t *testing.T) {
	first := Roll(params(), rand.New(rand.NewSource(42)))
	second := Roll(params(), rand.New(rand.NewSource(42)))
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("misma semilla debería dar el mismo resultado:\n%+v\n%+v", first, second)
	}
}

func TestAllTypesAppear(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	seen := make(map[Type]bool)
	for i := 0; i < 500; i++ {
		seen[Roll(params(), rng).Type] = true
	}
	for _, want := range []Type{Nothing, Resources, DarkMatter, Ships, Combat, Lost, TimeChange} {
		if !seen[want] {
			t.Fatalf("el tipo %d nunca apareció en 500 tiradas", want)
		}
	}
}

func TestResourcesBoundedByCapacity(t *testing.T) {
	p := params()
	p.Capacity = 500
	rng := rand.New(rand.NewSource(3))
	for i := 0; i < 500; i++ {
		outcome := Roll(p, rng)
		if outcome.Type != Resources {
			continue
		}
		total := outcome.Metal + outcome.Crystal + outcome.Deuterium
		if total > p.Capacity {
			t.Fatalf("recursos %v superan la capacidad %v", total, p.Capacity)
		}
	}
}

func TestFoundShipsAreValid(t *testing.T) {
	rng := rand.New(rand.NewSource(11))
	for i := 0; i < 200; i++ {
		outcome := Roll(params(), rng)
		if outcome.Type != Ships {
			continue
		}
		for id := range outcome.Ships {
			if _, ok := fleet.Ships[id]; !ok {
				t.Fatalf("nave encontrada desconocida: %d", id)
			}
		}
	}
}

func TestCombatKeepsUnitAccounting(t *testing.T) {
	rng := rand.New(rand.NewSource(13))
	p := params()
	for i := 0; i < 300; i++ {
		outcome := Roll(p, rng)
		if outcome.Type != Combat || outcome.Combat == nil {
			continue
		}
		for id, initial := range p.Ships {
			survivors := outcome.Combat.AttackerSurvivors[id]
			lost := outcome.Combat.AttackerLost[id]
			if survivors+lost != initial {
				t.Fatalf("nave %d: supervivientes %d + perdidas %d != inicial %d", id, survivors, lost, initial)
			}
		}
		return
	}
	t.Fatal("no salió ningún combate en 300 tiradas")
}

func TestReturnFactorRanges(t *testing.T) {
	rng := rand.New(rand.NewSource(17))
	for i := 0; i < 200; i++ {
		outcome := Roll(params(), rng)
		if outcome.Type != TimeChange {
			continue
		}
		if outcome.ReturnFactor < 0.5 || outcome.ReturnFactor > 1.5 {
			t.Fatalf("ReturnFactor = %v fuera de rango", outcome.ReturnFactor)
		}
	}
}
