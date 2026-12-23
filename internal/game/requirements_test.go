package game

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/models"
)

func TestCheckRequirementsOfficiers(t *testing.T) {
	planet := &models.Planet{Hangar: 20}
	techs := &models.User{
		EnergyTech: 20, ShieldTech: 25, BusterTech: 20, ComputerTech: 15,
		GravitonTech: 10, DefenceTech: 22,
	}

	// Sin oficiales, 411 exige 608 nivel 2 y debe bloquearse.
	rec := httptest.NewRecorder()
	if checkRequirements(rec, 411, planet, techs) {
		t.Fatal("411 sin oficiales no debería construirse")
	}
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("código = %d, want 400", rec.Code)
	}

	// Con la cadena completa de oficiales (incluido Búnker 609), 409 pasa.
	techs.Officers = `{"601": 20, "603": 10, "605": 3, "606": 3, "607": 2, "608": 2, "609": 1}`
	rec = httptest.NewRecorder()
	if !checkRequirements(rec, 409, planet, techs) {
		t.Fatalf("409 con oficiales debería construirse: %s", rec.Body.String())
	}
}
