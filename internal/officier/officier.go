// Package officier implementa el árbol de oficiales del 2Moons (elementos 601-609)
// y sus bonos sobre economía, combate y tiempos.
package officier

import "fmt"

// Spec describe un oficial (tabla vars del original).
type Spec struct {
	ID       int
	Name     string
	MaxLevel int
	CostDM   int
	Factor   float64 // magnitud del bono por nivel
}

// Catalog replica los oficiales 601-609.
var Catalog = []Spec{
	{601, "Geólogo", 20, 1000, 0.05},
	{602, "Almirante", 20, 1000, 0.05},
	{603, "Ingeniero", 10, 1000, 0.05},
	{604, "Tecnócrata", 10, 1000, 0.05},
	{605, "Constructor", 3, 1000, 0.10},
	{606, "Científico", 3, 1000, 0.10},
	{607, "Almacenista", 2, 1000, 0.50},
	{608, "Defensor", 2, 1000, 0.25},
	{609, "Búnker", 1, 1000, 0},
	{610, "Comandante de flota", 20, 1000, 0},
	{611, "Almirante de flota", 20, 1000, 0},
	{612, "Jefe de estrategia", 1, 1000, 0},
	{613, "Jefe de defensa", 1, 1000, 0},
	{614, "Comandante supremo", 1, 1000, 0},
	{615, "Director de construcción", 1, 1000, 0},
}

// Get devuelve un oficial por ID.
func Get(id int) (Spec, bool) {
	for _, s := range Catalog {
		if s.ID == id {
			return s, true
		}
	}
	return Spec{}, false
}

// Cost calcula el coste en materia oscura del siguiente nivel (factor 2).
func Cost(s Spec, level int) int {
	return s.CostDM << level
}

// Bonos agrega los multiplicadores de todos los oficiales de un jugador.
type Bonos struct {
	ResourceBonus     float64 // +5% por nivel de Geólogo
	StorageBonus      float64 // +50% por nivel de Almacenista
	AttackBonus       float64 // +5% por nivel de Almirante
	BuildTimeBonus    float64 // -5% Ingeniero, -10% Constructor
	ResearchTimeBonus float64 // -5% Tecnócrata, -10% Científico
	DefenseTimeBonus  float64 // -25% Defensor
}

// Compute calcula los bonos a partir de los niveles de oficiales.
func Compute(levels map[int]int) Bonos {
	return Bonos{
		ResourceBonus:     FactorSum(levels, "Resource"),
		StorageBonus:      FactorSum(levels, "ResourceStorage"),
		AttackBonus:       FactorSum(levels, "Attack"),
		BuildTimeBonus:    FactorSum(levels, "BuildTime"),
		ResearchTimeBonus: FactorSum(levels, "ResearchTime"),
		DefenseTimeBonus:  FactorSum(levels, "DefensiveTime"),
	}
}

// ValidateLevel comprueba que un nivel sea válido.
func ValidateLevel(s Spec, level int) error {
	if level < 0 || level > s.MaxLevel {
		return fmt.Errorf("nivel de oficial fuera de rango (0-%d)", s.MaxLevel)
	}
	return nil
}
