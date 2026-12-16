package pve

import (
	"math/rand"
	"reflect"
	"testing"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/construction"
)

// fleetValue suma el coste metal+cristal de una flota.
func fleetValue(units map[int]int64) float64 {
	total := 0.0
	for id, count := range units {
		element, ok := construction.Get(id)
		if !ok {
			continue
		}
		total += (element.Cost.Metal + element.Cost.Crystal) * float64(count)
	}
	return total
}

func TestGenerateScalesWithDifficulty(t *testing.T) {
	low := Generate(1, rand.New(rand.NewSource(1)))
	mid := Generate(20, rand.New(rand.NewSource(1)))
	high := Generate(50, rand.New(rand.NewSource(1)))

	if !(fleetValue(low.Ships) < fleetValue(mid.Ships) && fleetValue(mid.Ships) < fleetValue(high.Ships)) {
		t.Fatalf("la flota debería crecer con la dificultad: %v / %v / %v",
			fleetValue(low.Ships), fleetValue(mid.Ships), fleetValue(high.Ships))
	}
	if !(low.Alloys < mid.Alloys && mid.Alloys < high.Alloys) {
		t.Fatalf("las aleaciones deberían crecer: %v / %v / %v", low.Alloys, mid.Alloys, high.Alloys)
	}
	if !(low.Respawn < high.Respawn) {
		t.Fatalf("el respawn debería crecer: %v / %v", low.Respawn, high.Respawn)
	}
}

func TestGenerateDeterministic(t *testing.T) {
	a := Generate(15, rand.New(rand.NewSource(42)))
	b := Generate(15, rand.New(rand.NewSource(42)))
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("misma semilla debería dar el mismo objetivo:\n%+v\n%+v", a, b)
	}
}

func TestGeneratedShipsExist(t *testing.T) {
	rng := rand.New(rand.NewSource(3))
	for difficulty := 1; difficulty <= MaxDifficulty; difficulty++ {
		target := Generate(difficulty, rng)
		if !target.ValidateShips() {
			t.Fatalf("naves desconocidas en dificultad %d: %v", difficulty, target.Ships)
		}
	}
}

func TestDefensesOnlyAtHigherDifficulty(t *testing.T) {
	rng := rand.New(rand.NewSource(5))
	if got := Generate(5, rng).Defenses; len(got) != 0 {
		t.Fatalf("dificultad 5 no debería tener defensas: %v", got)
	}
	if got := Generate(30, rand.New(rand.NewSource(5))).Defenses; len(got) == 0 {
		t.Fatal("dificultad 30 debería tener defensas")
	}
}

func TestResources(t *testing.T) {
	metal, crystal, deuterium := ResourcesFor(10)
	if metal != 10000 || crystal != 5000 || deuterium != 2000 {
		t.Fatalf("recursos = %v/%v/%v", metal, crystal, deuterium)
	}
}
