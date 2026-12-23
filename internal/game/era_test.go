package game

import (
	"testing"
	"time"
)

func TestEraForAndUnlocks(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	cases := []struct {
		day    int
		points int64
		era    int
	}{
		{1, 0, 1},
		{14, 0, 1},
		{15, 0, 2},
		{40, 0, 2},
		{41, 0, 3},
		{3, 1_000_000, 2},
	}
	for _, c := range cases {
		era, day := EraFor(start, start.Add(time.Duration(c.day-1)*24*time.Hour+time.Hour), 15, 41, c.points, 1_000_000)
		if era != c.era || day != c.day {
			t.Fatalf("día %d puntos %d: era=%d day=%d, esperado %d/%d", c.day, c.points, era, day, c.era, c.day)
		}
	}

	if ok, _ := eraAllowsElement(1, 204); !ok {
		t.Fatal("Era 1 debe permitir cazas ligeros")
	}
	if ok, _ := eraAllowsElement(1, 206); ok {
		t.Fatal("Era 1 no debe permitir cruceros")
	}
	if ok, _ := eraAllowsElement(2, 206); !ok {
		t.Fatal("Era 2 debe permitir cruceros")
	}
	if ok, _ := eraAllowsElement(2, 214); ok {
		t.Fatal("Era 2 no debe permitir estrellas de la muerte")
	}
	if ok, _ := eraAllowsElement(3, 214); !ok {
		t.Fatal("Era 3 debe permitir estrellas de la muerte")
	}
	if ok, _ := eraAllowsBuilding(1, 1, 26, 25); ok {
		t.Fatal("Era 1 debe bloquear mina nivel 26")
	}
	if ok, _ := eraAllowsBuilding(1, 1, 25, 25); !ok {
		t.Fatal("Era 1 debe permitir mina nivel 25")
	}
	if ok, _ := eraAllowsBuilding(2, 1, 30, 25); !ok {
		t.Fatal("Era 2 no debe limitar minas")
	}
}
