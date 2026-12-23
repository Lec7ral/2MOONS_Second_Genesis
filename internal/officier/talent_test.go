package officier

import "testing"

func TestFactorTable(t *testing.T) {
	if FactorFor(601, "Resource") != 0.05 || FactorFor(601, "Attack") != 0 {
		t.Fatal("bono por elemento incorrecto")
	}
	if got := FactorSum(map[int]int{601: 4, 602: 3}, "Resource"); got != 0.2 {
		t.Fatalf("FactorSum Resource = %v, esperado 0.2", got)
	}
}
func TestTalentCatalog(t *testing.T) {
	for _, id := range []string{"minero", "mando", "mercante"} {
		if _, ok := TalentByID(id); !ok {
			t.Fatalf("falta talento %s", id)
		}
	}
	if _, ok := TalentByID("desconocido"); ok {
		t.Fatal("talento desconocido no debe existir")
	}
	if AccountLevel(0) != 1 || AccountLevel(18999) != 19 || AccountLevel(19000) != 20 {
		t.Fatalf("AccountLevel inesperado: %d %d %d", AccountLevel(0), AccountLevel(18999), AccountLevel(19000))
	}
	if TalentResourceBonus("minero", false) != 0.20 || TalentResourceBonus("minero", true) != 0.70 {
		t.Fatal("bono minero incorrecto")
	}
	if TalentResourceBonus("mando", true) != 0 {
		t.Fatal("mando no debe tener bono de recursos")
	}
	minero, _ := TalentByID("minero")
	if minero.ActiveDuration.Hours() != 2 || minero.Cooldown.Hours() != 24 {
		t.Fatal("duración/recarga minero incorrectas")
	}
}
