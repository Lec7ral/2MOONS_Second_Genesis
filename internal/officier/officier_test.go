package officier

import "testing"

func TestCost(t *testing.T) {
	s, _ := Get(601)
	if Cost(s, 0) != 1000 || Cost(s, 1) != 2000 || Cost(s, 3) != 8000 {
		t.Fatalf("costes = %d, %d, %d", Cost(s, 0), Cost(s, 1), Cost(s, 3))
	}
}

func TestBonuses(t *testing.T) {
	b := Compute(map[int]int{601: 4, 602: 3, 603: 2, 607: 2, 608: 1})
	approx := func(a, want float64) bool { return a > want-1e-9 && a < want+1e-9 }
	if !approx(b.ResourceBonus, 0.2) || !approx(b.StorageBonus, 1.0) ||
		!approx(b.AttackBonus, 0.15) || !approx(b.BuildTimeBonus, 0.1) ||
		!approx(b.DefenseTimeBonus, 0.25) {
		t.Fatalf("bonos = %+v", b)
	}
}

func TestValidateLevel(t *testing.T) {
	s, _ := Get(609)
	if err := ValidateLevel(s, 1); err != nil {
		t.Fatal(err)
	}
	if err := ValidateLevel(s, 2); err == nil {
		t.Fatal("nivel 2 no debería ser válido para Búnker")
	}
}
