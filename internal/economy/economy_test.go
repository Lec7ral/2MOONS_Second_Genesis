package economy

import (
	"math"
	"testing"
)

func approx(got, want float64) bool {
	return math.Abs(got-want) < 1e-6
}

// Valores de referencia calculados a mano con las fórmulas del 2Moons original.

func TestProductionNeedsEnergy(t *testing.T) {
	// Mina de metal 10 sin planta solar: no hay energía, la producción es 0.
	rates := Compute(Levels{MetalMine: 10}, Techs{}, 0, DefaultModifiers())
	if rates.MetalPerHour != 0 {
		t.Fatalf("MetalPerHour = %v, want 0 sin energía", rates.MetalPerHour)
	}
	if !approx(rates.EnergyUsed, 259.3742460100002) {
		t.Fatalf("EnergyUsed = %v, want 259.3742460100002", rates.EnergyUsed)
	}
}

func TestSolarPlantEnergy(t *testing.T) {
	rates := Compute(Levels{SolarPlant: 10}, Techs{}, 0, DefaultModifiers())
	if !approx(rates.Energy, 518.7484920200004) {
		t.Fatalf("Energy = %v, want 518.7484920200004", rates.Energy)
	}
}

func TestProductionWithEnergyRatio(t *testing.T) {
	// Metal 10 + cristal 10 + deut 10 consumen 3*778.1227 de energía;
	// con una solar 10 (518.7485) el ratio es 2/3.
	rates := Compute(Levels{
		MetalMine: 10, CrystalMine: 10, DeuteriumSynthesizer: 10, SolarPlant: 10,
	}, Techs{}, 20, DefaultModifiers())

	if !approx(rates.MetalPerHour, 518.7484920200004) {
		t.Fatalf("MetalPerHour = %v, want 518.7484920200004", rates.MetalPerHour)
	}
	if !approx(rates.CrystalPerHour, 345.8323280133336) {
		t.Fatalf("CrystalPerHour = %v, want 345.8323280133336", rates.CrystalPerHour)
	}
	if !approx(rates.DeuteriumPerHour, 214.4160433682668) {
		t.Fatalf("DeuteriumPerHour = %v, want 214.4160433682668", rates.DeuteriumPerHour)
	}
	if !approx(rates.EnergyUsed, 778.1227380300006) {
		t.Fatalf("EnergyUsed = %v, want 778.1227380300006", rates.EnergyUsed)
	}
}

func TestProcTechBonus(t *testing.T) {
	base := Compute(Levels{MetalMine: 10, SolarPlant: 10}, Techs{}, 0, DefaultModifiers())
	withTech := Compute(Levels{MetalMine: 10, SolarPlant: 10}, Techs{Metal: 5}, 0, DefaultModifiers())
	want := base.MetalPerHour * 1.1
	if !approx(withTech.MetalPerHour, want) {
		t.Fatalf("MetalPerHour con tech = %v, want %v", withTech.MetalPerHour, want)
	}
}

func TestStorage(t *testing.T) {
	cases := []struct {
		level int
		want  float64
	}{
		{0, 10000}, // floor(2.5) * 5000
		{1, 20000}, // floor(4.58...) * 5000
		{2, 40000}, // floor(8.40...) * 5000
	}
	for _, c := range cases {
		rates := Compute(Levels{MetalStorage: c.level}, Techs{}, 0, DefaultModifiers())
		if !approx(rates.MetalMax, c.want) {
			t.Fatalf("storage nivel %d = %v, want %v", c.level, rates.MetalMax, c.want)
		}
	}
}

func TestAdvance(t *testing.T) {
	m := DefaultModifiers()
	rates := Rates{MetalPerHour: 3600, MetalMax: 100}

	// 60 segundos a 3600/hora = 60 de metal.
	got := Advance(Resources{Metal: 0}, rates, 60, m)
	if !approx(got.Metal, 60) {
		t.Fatalf("Metal = %v, want 60", got.Metal)
	}

	// No se supera el tope de almacenamiento.
	got = Advance(Resources{Metal: 99}, rates, 60, m)
	if !approx(got.Metal, 100) {
		t.Fatalf("Metal = %v, want 100 (tope)", got.Metal)
	}

	// Producción negativa: nunca baja de 0.
	negative := Rates{MetalPerHour: -3600, MetalMax: 100}
	got = Advance(Resources{Metal: 10}, negative, 60, m)
	if got.Metal != 0 {
		t.Fatalf("Metal = %v, want 0", got.Metal)
	}
}
