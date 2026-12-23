package officier

// BonusTable replica el modelo vars.bonus* del original (getFactors): cada
// oficial (601-615) aporta un bono por nivel a una o más claves de factor.
// Los valores proceden del catálogo verificado de este port (sin inventar
// bonus ausentes del snapshot de install.sql).
var BonusTable = map[int]map[string]float64{
	601: {"Resource": 0.05},
	602: {"Attack": 0.05, "Defensive": 0.05, "Shield": 0.05},
	603: {"BuildTime": 0.05, "ShipTime": 0.05},
	604: {"ResearchTime": 0.05},
	605: {"BuildTime": 0.10},
	606: {"ResearchTime": 0.10},
	607: {"ResourceStorage": 0.50},
	608: {"DefensiveTime": 0.25},
}

// FactorFor devuelve el bono por nivel de un oficial para una clave concreta
// (equivalente a $pricelist[$Element]['bonus'][$key][0] del original).
func FactorFor(elementID int, key string) float64 {
	return BonusTable[elementID][key]
}

// FactorSum suma level * FactorFor(elementID, key) sobre todos los oficiales
// (equivalente al bucle de getFactors() en GeneralFunctions.php).
func FactorSum(levels map[int]int, key string) float64 {
	var sum float64
	for elementID, factors := range BonusTable {
		if v := factors[key]; v != 0 && levels[elementID] > 0 {
			sum += v * float64(levels[elementID])
		}
	}
	return sum
}
