package game

import (
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/models"
)

// researchLevel devuelve el nivel actual de una tecnología del usuario, o -1
// si el elemento no es una tecnología soportada.
func researchLevel(u *models.User, elementID int) int {
	switch elementID {
	case 106:
		return u.SpyTech
	case 108:
		return u.ComputerTech
	case 109:
		return u.MilitaryTech
	case 110:
		return u.DefenceTech
	case 111:
		return u.ShieldTech
	case 113:
		return u.EnergyTech
	case 114:
		return u.HyperspaceTech
	case 115:
		return u.CombustionTech
	case 117:
		return u.ImpulseMotorTech
	case 118:
		return u.HyperspaceMotorTech
	case 120:
		return u.LaserTech
	case 121:
		return u.IonicTech
	case 122:
		return u.BusterTech
	case 123:
		return u.IntergalacticTech
	case 124:
		return u.ExpeditionTech
	case 131:
		return u.MetalProcTech
	case 132:
		return u.CrystalProcTech
	case 133:
		return u.DeuteriumProcTech
	case 199:
		return u.GravitonTech
	}
	return -1
}

// setResearchLevel fija el nivel de una tecnología del usuario.
func setResearchLevel(u *models.User, elementID, level int) {
	switch elementID {
	case 106:
		u.SpyTech = level
	case 108:
		u.ComputerTech = level
	case 109:
		u.MilitaryTech = level
	case 110:
		u.DefenceTech = level
	case 111:
		u.ShieldTech = level
	case 113:
		u.EnergyTech = level
	case 114:
		u.HyperspaceTech = level
	case 115:
		u.CombustionTech = level
	case 117:
		u.ImpulseMotorTech = level
	case 118:
		u.HyperspaceMotorTech = level
	case 120:
		u.LaserTech = level
	case 121:
		u.IonicTech = level
	case 122:
		u.BusterTech = level
	case 123:
		u.IntergalacticTech = level
	case 124:
		u.ExpeditionTech = level
	case 131:
		u.MetalProcTech = level
	case 132:
		u.CrystalProcTech = level
	case 133:
		u.DeuteriumProcTech = level
	case 199:
		u.GravitonTech = level
	}
}

// userTechsUpdate persiste los niveles de tecnologías y la cola de investigación.
const userTechsUpdate = `UPDATE users SET
	spy_tech = $1, computer_tech = $2, military_tech = $3, defence_tech = $4, shield_tech = $5,
	energy_tech = $6, hyperspace_tech = $7, combustion_tech = $8, impulse_motor_tech = $9,
	hyperspace_motor_tech = $10, laser_tech = $11, ionic_tech = $12, buster_tech = $13,
	intergalactic_tech = $14, expedition_tech = $15, graviton_tech = $16,
	metal_proc_tech = $17, crystal_proc_tech = $18, deuterium_proc_tech = $19,
	research_queue = $20
	WHERE id = $21`

func userTechsArgs(u *models.User, queue *string) []any {
	return []any{
		u.SpyTech, u.ComputerTech, u.MilitaryTech, u.DefenceTech, u.ShieldTech,
		u.EnergyTech, u.HyperspaceTech, u.CombustionTech, u.ImpulseMotorTech,
		u.HyperspaceMotorTech, u.LaserTech, u.IonicTech, u.BusterTech,
		u.IntergalacticTech, u.ExpeditionTech, u.GravitonTech,
		u.MetalProcTech, u.CrystalProcTech, u.DeuteriumProcTech,
		queue, u.ID,
	}
}
