package game

import (
	"encoding/json"
	"time"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/config"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/economy"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/models"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/officier"
)

// EconomyModifiers construye los modificadores de economía desde la
// configuración editable del servidor.
func EconomyModifiers() economy.Modifiers {
	s := config.SettingsSnapshot()
	return economy.Modifiers{
		ResourceMultiplier:   s.ResourceMultiplier,
		StorageMultiplier:    s.StorageMultiplier,
		MaxOverflow:          s.MaxOverflow,
		MetalBasicIncome:     s.MetalBasicIncome,
		CrystalBasicIncome:   s.CrystalBasicIncome,
		DeuteriumBasicIncome: s.DeuteriumBasicIncome,
		EnergyBasicIncome:    s.EnergyBasicIncome,
	}
}

// PlanetLevels mapea los niveles de edificios del planeta a la economía.
func PlanetLevels(p *models.Planet) economy.Levels {
	return economy.Levels{
		MetalMine:            p.MetalMine,
		CrystalMine:          p.CrystalMine,
		DeuteriumSynthesizer: p.DeuteriumSynthesizer,
		SolarPlant:           p.SolarPlant,
		FusionPlant:          p.FusionPlant,
		MetalStorage:         p.MetalStorage,
		CrystalStorage:       p.CrystalStorage,
		DeuteriumStorage:     p.DeuteriumStorage,
	}
}

// UserTechs mapea las tecnologías, oficiales y talentos del usuario que afectan a la economía.
func UserTechs(u *models.User) economy.Techs {
	levels := parseOfficers(u.Officers)
	bonos := officier.Compute(levels)
	resourceBonus := bonos.ResourceBonus + talentResourceBonus(u.TalentFaction, u.TalentActiveUntil)
	return economy.Techs{
		Energy:            u.EnergyTech,
		Metal:             u.MetalProcTech,
		Crystal:           u.CrystalProcTech,
		Deuterium:         u.DeuteriumProcTech,
		ResourceBonus:     resourceBonus,
		StorageBonus:      bonos.StorageBonus,
		BuildTimeBonus:    bonos.BuildTimeBonus,
		ResearchTimeBonus: bonos.ResearchTimeBonus,
		DefenseTimeBonus:  bonos.DefenseTimeBonus,
		AttackBonus:       bonos.AttackBonus,
	}
}

func parseOfficers(raw string) map[int]int {
	if raw == "" {
		return map[int]int{}
	}
	var levels map[int]int
	if err := json.Unmarshal([]byte(raw), &levels); err != nil || levels == nil {
		return map[int]int{}
	}
	return levels
}

// UpdatePlanetResources recalcula recursos, producción, energía y topes del
// planeta según el tiempo transcurrido desde su último update.
func UpdatePlanetResources(p *models.Planet, tech economy.Techs) {
	now := time.Now()
	seconds := now.Sub(p.LastUpdate).Seconds()

	mods := EconomyModifiers()
	rates := economy.Compute(PlanetLevels(p), tech, p.TempMax, mods)
	resources := economy.Advance(economy.Resources{
		Metal:     p.Metal,
		Crystal:   p.Crystal,
		Deuterium: p.Deuterium,
	}, rates, seconds, mods)

	p.Metal = resources.Metal
	p.Crystal = resources.Crystal
	p.Deuterium = resources.Deuterium
	p.Energy = rates.Energy
	p.EnergyUsed = rates.EnergyUsed
	p.MetalPerHour = rates.MetalPerHour
	p.CrystalPerHour = rates.CrystalPerHour
	p.DeuteriumPerHour = rates.DeuteriumPerHour
	p.MetalMax = rates.MetalMax
	p.CrystalMax = rates.CrystalMax
	p.DeuteriumMax = rates.DeuteriumMax

	if seconds > 0 {
		p.LastUpdate = now
	}
}

// planetEconomyUpdate persiste el estado económico calculado de un planeta.
const planetEconomyUpdate = `UPDATE planets SET
	metal = $1, crystal = $2, deuterium = $3, energy = $4, energy_used = $5,
	metal_perhour = $6, crystal_perhour = $7, deuterium_perhour = $8,
	metal_max = $9, crystal_max = $10, deuterium_max = $11, last_update = $12
	WHERE id = $13`

func planetEconomyArgs(p *models.Planet) []any {
	return []any{
		p.Metal, p.Crystal, p.Deuterium, p.Energy, p.EnergyUsed,
		p.MetalPerHour, p.CrystalPerHour, p.DeuteriumPerHour,
		p.MetalMax, p.CrystalMax, p.DeuteriumMax, p.LastUpdate, p.ID,
	}
}
