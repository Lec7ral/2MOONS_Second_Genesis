package game

import (
	"encoding/json"
	"fmt"
	"math"
	"time"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/config"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/construction"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/models"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/officier"
)

// QueueItem es una entrada de la cola de construcción de un planeta.
type QueueItem struct {
	ElementID int       `json:"element_id"`
	Level     int       `json:"level"` // nivel objetivo al completarse
	DueAt     time.Time `json:"due_at"`
}

// ParseQueue decodifica la cola de construcción almacenada en el planeta.
func ParseQueue(raw *string) ([]QueueItem, error) {
	if raw == nil || *raw == "" {
		return nil, nil
	}
	var queue []QueueItem
	if err := json.Unmarshal([]byte(*raw), &queue); err != nil {
		return nil, fmt.Errorf("cola de construcción inválida: %w", err)
	}
	return queue, nil
}

// encodeQueue serializa la cola para guardarla en la base de datos.
func encodeQueue(queue []QueueItem) (*string, error) {
	if len(queue) == 0 {
		return nil, nil
	}
	data, err := json.Marshal(queue)
	if err != nil {
		return nil, err
	}
	encoded := string(data)
	return &encoded, nil
}

// buildingLevel devuelve el nivel actual de un edificio en el planeta, o -1
// si el elemento no es un edificio del planeta.
func buildingLevel(p *models.Planet, elementID int) int {
	switch elementID {
	case 1:
		return p.MetalMine
	case 2:
		return p.CrystalMine
	case 3:
		return p.DeuteriumSynthesizer
	case 4:
		return p.SolarPlant
	case 12:
		return p.FusionPlant
	case 14:
		return p.RobotFactory
	case 15:
		return p.NanoFactory
	case 21:
		return p.Hangar
	case 22:
		return p.MetalStorage
	case 23:
		return p.CrystalStorage
	case 24:
		return p.DeuteriumStorage
	case 31:
		return p.Laboratory
	case 33:
		return p.Terraformer
	case 34:
		return p.AllianceDepot
	case 41:
		return p.MoonBase
	case 42:
		return p.Phalanx
	case 43:
		return p.JumpGate
	case 44:
		return p.MissileSilo
	}
	return -1
}

// setBuildingLevel fija el nivel de un edificio en el planeta.
func setBuildingLevel(p *models.Planet, elementID, level int) {
	switch elementID {
	case 1:
		p.MetalMine = level
	case 2:
		p.CrystalMine = level
	case 3:
		p.DeuteriumSynthesizer = level
	case 4:
		p.SolarPlant = level
	case 12:
		p.FusionPlant = level
	case 14:
		p.RobotFactory = level
	case 15:
		p.NanoFactory = level
	case 21:
		p.Hangar = level
	case 22:
		p.MetalStorage = level
	case 23:
		p.CrystalStorage = level
	case 24:
		p.DeuteriumStorage = level
	case 31:
		p.Laboratory = level
	case 33:
		p.Terraformer = level
	case 34:
		p.AllianceDepot = level
	case 41:
		p.MoonBase = level
	case 42:
		p.Phalanx = level
	case 43:
		p.JumpGate = level
	case 44:
		p.MissileSilo = level
	}
}

// planetBuildingsUpdate persiste todos los niveles de edificios y la cola.
const planetBuildingsUpdate = `UPDATE planets SET
	metal_mine = $1, crystal_mine = $2, deuterium_synthesizer = $3, solar_plant = $4,
	fusion_plant = $5, robot_factory = $6, nano_factory = $7, hangar = $8,
	metal_storage = $9, crystal_storage = $10, deuterium_storage = $11, laboratory = $12,
	terraformer = $13, alliance_depot = $14, missile_silo = $15,
	moon_base = $16, phalanx = $17, jump_gate = $18, building_queue = $19,
	field_current = $21
	WHERE id = $20`

func planetBuildingsArgs(p *models.Planet, queue *string) []any {
	return []any{
		p.MetalMine, p.CrystalMine, p.DeuteriumSynthesizer, p.SolarPlant,
		p.FusionPlant, p.RobotFactory, p.NanoFactory, p.Hangar,
		p.MetalStorage, p.CrystalStorage, p.DeuteriumStorage, p.Laboratory,
		p.Terraformer, p.AllianceDepot, p.MissileSilo,
		p.MoonBase, p.Phalanx, p.JumpGate, queue, p.ID,
		usedPlanetFields(p, parseQueueSafe(queue)),
	}
}

func parseQueueSafe(raw *string) []QueueItem {
	if raw == nil {
		return nil
	}
	items, _ := ParseQueue(raw)
	return items
}

// buildTimeOptions toma los edificios del planeta que aceleran la construcción.
func buildTimeOptions(p *models.Planet, u *models.User) construction.TimeOptions {
	s := config.SettingsSnapshot()
	opts := construction.TimeOptions{
		GameSpeed:          s.GameSpeed,
		MinBuildTime:       time.Duration(s.MinBuildTime) * time.Second,
		BuildTimeFactor:    1,
		ResearchTimeFactor: 1,
		FactorUniversity:   s.FactorUniversity,
	}
	opts.RobotFactory = p.RobotFactory
	opts.NanoFactory = p.NanoFactory
	opts.Laboratory = p.Laboratory
	opts.University = p.University
	if u != nil {
		b := officier.Compute(parseOfficers(u.Officers))
		opts.BuildTimeFactor = math.Max(0.1, 1-b.BuildTimeBonus)
		opts.ResearchTimeFactor = math.Max(0.1, 1-b.ResearchTimeBonus)
	}
	return opts
}
