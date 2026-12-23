// Package economy implementa las fórmulas de producción, energía y
// almacenamiento del 2Moons original (tabla vars), sin dependencias externas.
package economy

import "math"

// Modifiers recoge los multiplicadores de configuración del universo.
type Modifiers struct {
	ResourceMultiplier   float64
	StorageMultiplier    float64
	MaxOverflow          float64
	MetalBasicIncome     float64
	CrystalBasicIncome   float64
	DeuteriumBasicIncome float64
	EnergyBasicIncome    float64
}

// DefaultModifiers devuelve la configuración estándar (sin bonus).
func DefaultModifiers() Modifiers {
	return Modifiers{ResourceMultiplier: 1, StorageMultiplier: 1, MaxOverflow: 1}
}

// Levels son los niveles de edificios que afectan a la economía del planeta.
type Levels struct {
	MetalMine            int
	CrystalMine          int
	DeuteriumSynthesizer int
	SolarPlant           int
	FusionPlant          int
	MetalStorage         int
	CrystalStorage       int
	DeuteriumStorage     int
}

// Techs son las tecnologías del dueño que afectan a la economía.
type Techs struct {
	Energy            int
	Metal             int
	Crystal           int
	Deuterium         int
	ResourceBonus     float64 // oficial Geólogo
	StorageBonus      float64 // oficial Almacenista
	BuildTimeBonus    float64 // oficiales Ingeniero/Constructor
	ResearchTimeBonus float64 // oficiales Tecnócrata/Científico
	DefenseTimeBonus  float64 // oficial Defensor
	AttackBonus       float64 // oficial Almirante
}

// Rates es el resultado del cálculo económico de un planeta.
type Rates struct {
	MetalPerHour     float64
	CrystalPerHour   float64
	DeuteriumPerHour float64
	Energy           float64
	EnergyUsed       float64
	MetalMax         float64
	CrystalMax       float64
	DeuteriumMax     float64
}

// Resources son las cantidades actuales de recursos.
type Resources struct {
	Metal     float64
	Crystal   float64
	Deuterium float64
}

// base devuelve level * 1.1^level, el factor común de todas las fórmulas.
func base(level int) float64 {
	return float64(level) * math.Pow(1.1, float64(level))
}

// storage devuelve la capacidad de un almacén para un nivel dado
// (fórmula de la tabla vars: floor(2.5 * 1.8331954764^level) * 5000).
func storage(level int) float64 {
	return math.Floor(2.5*math.Pow(1.8331954764, float64(level))) * 5000
}

// Compute calcula producción por hora, energía y capacidades de almacenamiento.
func Compute(l Levels, t Techs, tempMax int, m Modifiers) Rates {
	metalPlus := 30 * base(l.MetalMine)
	crystalPlus := 20 * base(l.CrystalMine)
	tempFactor := 1.28 - 0.002*float64(tempMax)
	deuteriumPlus := 10 * base(l.DeuteriumSynthesizer) * tempFactor

	energyPlus := 20*base(l.SolarPlant) +
		30*float64(l.FusionPlant)*math.Pow(1.05+0.01*float64(t.Energy), float64(l.FusionPlant)) +
		m.EnergyBasicIncome
	energyMinus := 10*base(l.MetalMine) + 10*base(l.CrystalMine) +
		10*base(l.DeuteriumSynthesizer) + 10*base(l.FusionPlant)

	// Si falta energía, la producción se reduce proporcionalmente.
	prodLevel := 1.0
	if energyMinus > 0 {
		prodLevel = math.Min(1, energyPlus/energyMinus)
	}

	resourceMult := m.ResourceMultiplier * (1 + t.ResourceBonus)
	storageMult := m.StorageMultiplier * (1 + t.StorageBonus)

	return Rates{
		MetalPerHour:     metalPlus * (1 + 0.02*float64(t.Metal)) * prodLevel * resourceMult,
		CrystalPerHour:   crystalPlus * (1 + 0.02*float64(t.Crystal)) * prodLevel * resourceMult,
		DeuteriumPerHour: deuteriumPlus * (1 + 0.02*float64(t.Deuterium)) * prodLevel * resourceMult,
		Energy:           energyPlus,
		EnergyUsed:       energyMinus,
		MetalMax:         storage(l.MetalStorage) * storageMult,
		CrystalMax:       storage(l.CrystalStorage) * storageMult,
		DeuteriumMax:     storage(l.DeuteriumStorage) * storageMult,
	}
}

// Advance aplica la producción de `seconds` segundos a los recursos actuales,
// respetando los topes de almacenamiento y sin bajar de cero.
func Advance(res Resources, rates Rates, seconds float64, m Modifiers) Resources {
	if seconds <= 0 {
		return res
	}

	advance := func(current, perHour, basicIncome, max float64) float64 {
		theoretical := seconds * (basicIncome*m.ResourceMultiplier + perHour) / 3600
		if theoretical < 0 {
			return math.Max(current+theoretical, 0)
		}
		if current <= max*m.MaxOverflow {
			return math.Min(current+theoretical, max*m.MaxOverflow)
		}
		return current
	}

	return Resources{
		Metal:     advance(res.Metal, rates.MetalPerHour, m.MetalBasicIncome, rates.MetalMax),
		Crystal:   advance(res.Crystal, rates.CrystalPerHour, m.CrystalBasicIncome, rates.CrystalMax),
		Deuterium: advance(res.Deuterium, rates.DeuteriumPerHour, m.DeuteriumBasicIncome, rates.DeuteriumMax),
	}
}
