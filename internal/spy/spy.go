// Package spy implementa la lógica de la misión de espionaje del 2Moons
// original (MissionCaseSpy): visibilidad del informe según el número de sondas
// y la diferencia de tecnología, y probabilidad de ser detectado.
// Sin dependencias externas; el RNG se inyecta para testear.
package spy

import "math/rand"

// Factores del original (SPY_DIFFENCE_FACTOR y SPY_VIEW_FACTOR).
const (
	DefenceFactor = 1
	ViewFactor    = 1
)

// Visibility indica qué secciones del planeta objetivo puede ver el espía.
type Visibility struct {
	Fleet      bool
	Defense    bool
	Buildings  bool
	Technology bool
}

// Params son los datos de la misión.
type Params struct {
	Probes        int64
	SenderSpyTech int
	TargetSpyTech int
	SpyPowerBonus float64 // factor.SpyPower (0 en el port base)
}

// Result es el resultado de la misión de espionaje.
type Result struct {
	Visibility
	TargetChance int // 0..100: probabilidad de ser detectado
	SpyChance    int // 0..100: tirada
	Detected     bool
}

func toLevel(tech int) int {
	if tech < 1 {
		return 1
	}
	return tech
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// minAmount es el número mínimo de sondas para ver algo, según la diferencia
// de tecnología: positivo si el objetivo tiene más espionaje, negativo si menos.
func minAmount(senderTech, targetTech int) float64 {
	sender := toLevel(senderTech)
	target := toLevel(targetTech)

	diff := float64(abs(sender - target))
	sign := 1.0
	if sender > target {
		sign = -1
	}
	return sign * diff * diff
}

// VisibilityFor calcula las secciones visibles con una cantidad efectiva de sondas.
func VisibilityFor(amount float64, senderTech, targetTech int) Visibility {
	min := minAmount(senderTech, targetTech)
	return Visibility{
		Fleet:      amount >= min,
		Defense:    amount >= min+1*ViewFactor,
		Buildings:  amount >= min+3*ViewFactor,
		Technology: amount >= min+5*ViewFactor,
	}
}

// Resolve ejecuta la misión: calcula visibilidad y la tirada de detección.
func Resolve(p Params, rng *rand.Rand) Result {
	sender := toLevel(p.SenderSpyTech)
	target := toLevel(p.TargetSpyTech)

	amount := float64(p.Probes) * (1 + p.SpyPowerBonus)

	// mt_rand(0, min((fleetAmount/4) * (targetSpyTech / senderSpyTech), 100))
	maxChance := (amount / 4) * (float64(target) / float64(sender))
	if maxChance > 100 {
		maxChance = 100
	}
	if maxChance < 0 {
		maxChance = 0
	}

	targetChance := rng.Intn(int(maxChance) + 1)
	spyChance := rng.Intn(101)

	return Result{
		Visibility:   VisibilityFor(amount, sender, target),
		TargetChance: targetChance,
		SpyChance:    spyChance,
		Detected:     targetChance >= spyChance,
	}
}
