package officier

import "time"

// Talent describe una facción interna del GDD (árbol de talentos de cuenta).
type Talent struct {
	ID                string        `json:"id"`
	Name              string        `json:"name"`
	Description       string        `json:"description"`
	ResourceBonus     float64       `json:"resource_bonus"`
	ShipBuildBonus    float64       `json:"ship_build_bonus"`
	Teleport          bool          `json:"teleport"`
	ActiveName        string        `json:"active_name"`
	ActiveDescription string        `json:"active_description"`
	ActiveDuration    time.Duration `json:"-"`
	Cooldown          time.Duration `json:"-"`
	ActiveSeconds     int           `json:"active_seconds"`
	CooldownSeconds   int           `json:"cooldown_seconds"`
}

// TalentUnlockLevel es el nivel de cuenta necesario para elegir facción.
const TalentUnlockLevel = 20

// Talents replica las tres facciones del GDD.
var Talents = []Talent{
	{
		ID: "minero", Name: "Gremio Minero",
		Description:   "+20% de producción base de recursos.",
		ResourceBonus: 0.20,
		ActiveName:    "Sobrecarga minera",
		ActiveDescription: "+50% de producción durante 2 horas (recarga 24 h).",
		ActiveDuration: 2 * time.Hour, Cooldown: 24 * time.Hour,
		ActiveSeconds: 7200, CooldownSeconds: 86400,
	},
	{
		ID: "mando", Name: "Alto Mando",
		Description:    "Las naves se construyen un 15% más rápido.",
		ShipBuildBonus: 0.15,
		ActiveName:     "Ocultar flota",
		ActiveDescription: "Oculta tu flota principal de la falange enemiga durante 4 horas (recarga 24 h).",
		ActiveDuration: 4 * time.Hour, Cooldown: 24 * time.Hour,
		ActiveSeconds: 14400, CooldownSeconds: 86400,
	},
	{
		ID: "mercante", Name: "Liga Mercante",
		Description: "Teletransporta recursos entre tus planetas sin naves, con una comisión del 5%.",
		Teleport:    true,
		ActiveName:  "Sin habilidad activa",
		ActiveDescription: "La Liga Mercante solo tiene habilidad pasiva de teletransporte.",
	},
}

// TalentByID devuelve la facción indicada.
func TalentByID(id string) (Talent, bool) {
	for _, t := range Talents {
		if t.ID == id {
			return t, true
		}
	}
	return Talent{}, false
}

// AccountLevel convierte los puntos de estadísticas en nivel de cuenta (1000 pts/nivel).
func AccountLevel(points int64) int {
	if points < 0 {
		points = 0
	}
	return 1 + int(points/1000)
}

// TalentResourceBonus suma el bono pasivo y el activo (si está vigente).
func TalentResourceBonus(faction string, active bool) float64 {
	switch faction {
	case "minero":
		if active {
			return 0.70
		}
		return 0.20
	default:
		return 0
	}
}
