package models

import "time"

// User representa a un jugador en la base de datos.
// Los campos que pueden ser NULL en la BD se representan con punteros.
type User struct {
	ID                  int64      `db:"id"`
	Username            string     `db:"username"`
	PasswordHash        string     `db:"password_hash"`
	Email               string     `db:"email"`
	CreatedAt           time.Time  `db:"created_at"`
	LastLogin           time.Time  `db:"last_login"`
	AuthLevel           int        `db:"auth_level"`
	MainPlanetID        *int64     `db:"main_planet_id"` // Puede ser NULL
	DarkMatter          float64    `db:"darkmatter"`
	Alloys              float64    `db:"alloys"`
	VacationMode        bool       `db:"vacation_mode"`
	VacationUntil       *time.Time `db:"vacation_until"` // Puede ser NULL
	ResearchQueue       *string    `db:"research_queue"` // Puede ser NULL
	AllianceID          *int64     `db:"alliance_id"`    // Puede ser NULL
	AllianceRankID      int        `db:"alliance_rank_id"`
	SpyTech             int        `db:"spy_tech"`
	ComputerTech        int        `db:"computer_tech"`
	MilitaryTech        int        `db:"military_tech"`
	DefenceTech         int        `db:"defence_tech"`
	ShieldTech          int        `db:"shield_tech"`
	EnergyTech          int        `db:"energy_tech"`
	HyperspaceTech      int        `db:"hyperspace_tech"`
	CombustionTech      int        `db:"combustion_tech"`
	ImpulseMotorTech    int        `db:"impulse_motor_tech"`
	HyperspaceMotorTech int        `db:"hyperspace_motor_tech"`
	LaserTech           int        `db:"laser_tech"`
	IonicTech           int        `db:"ionic_tech"`
	BusterTech          int        `db:"buster_tech"`
	IntergalacticTech   int        `db:"intergalactic_tech"`
	ExpeditionTech      int        `db:"expedition_tech"`
	GravitonTech        int        `db:"graviton_tech"`
	MetalProcTech       int        `db:"metal_proc_tech"`
	CrystalProcTech     int        `db:"crystal_proc_tech"`
	DeuteriumProcTech   int        `db:"deuterium_proc_tech"`
}

// PlanetColumns lista las columnas de la tabla planets en el orden del struct
// Planet. Se usa en las consultas en lugar de `SELECT *` para que un cambio de
// esquema no rompa el escaneo.
const PlanetColumns = `id, user_id, name, is_moon, galaxy, system, position, planet_type,
	last_update, metal, crystal, deuterium, energy,
	metal_perhour, crystal_perhour, deuterium_perhour, energy_used,
	metal_max, crystal_max, deuterium_max,
	diameter, field_current, field_max, temp_min, temp_max,
	building_queue, hangar_queue,
	ships, defenses,
	debris_metal, debris_crystal,
	metal_mine, crystal_mine, deuterium_synthesizer, solar_plant, fusion_plant,
	robot_factory, nano_factory, hangar,
	metal_storage, crystal_storage, deuterium_storage, laboratory,
	terraformer, university, alliance_depot, missile_silo,
	moon_base, phalanx, jump_gate, id_luna, last_jump_time`

// UserColumns lista las columnas de la tabla users en el orden del struct User.
const UserColumns = `id, username, password_hash, email, created_at, last_login,
	auth_level, main_planet_id, darkmatter, alloys, vacation_mode, vacation_until,
	research_queue, alliance_id, alliance_rank_id,
	spy_tech, computer_tech, military_tech, defence_tech, shield_tech, energy_tech,
	hyperspace_tech, combustion_tech, impulse_motor_tech, hyperspace_motor_tech,
	laser_tech, ionic_tech, buster_tech, intergalactic_tech, expedition_tech, graviton_tech,
	metal_proc_tech, crystal_proc_tech, deuterium_proc_tech`

// Planet representa un planeta o luna en la base de datos.
type Planet struct {
	ID                   int64      `db:"id"`
	UserID               int64      `db:"user_id"`
	Name                 string     `db:"name"`
	IsMoon               bool       `db:"is_moon"`
	Galaxy               int        `db:"galaxy"`
	System               int        `db:"system"`
	Position             int        `db:"position"`
	PlanetType           int        `db:"planet_type"`
	LastUpdate           time.Time  `db:"last_update"`
	Metal                float64    `db:"metal"`
	Crystal              float64    `db:"crystal"`
	Deuterium            float64    `db:"deuterium"`
	Energy               float64    `db:"energy"`
	MetalPerHour         float64    `db:"metal_perhour"`
	CrystalPerHour       float64    `db:"crystal_perhour"`
	DeuteriumPerHour     float64    `db:"deuterium_perhour"`
	EnergyUsed           float64    `db:"energy_used"`
	MetalMax             float64    `db:"metal_max"`
	CrystalMax           float64    `db:"crystal_max"`
	DeuteriumMax         float64    `db:"deuterium_max"`
	Diameter             int        `db:"diameter"`
	FieldCurrent         int        `db:"field_current"`
	FieldMax             int        `db:"field_max"`
	TempMin              int        `db:"temp_min"`
	TempMax              int        `db:"temp_max"`
	BuildingQueue        *string    `db:"building_queue"` // Puede ser NULL
	HangarQueue          *string    `db:"hangar_queue"`   // Puede ser NULL
	Ships                string     `db:"ships"`          // JSON: {"204": 10}
	Defenses             string     `db:"defenses"`       // JSON: {"401": 5}
	DebrisMetal          float64    `db:"debris_metal"`
	DebrisCrystal        float64    `db:"debris_crystal"`
	MetalMine            int        `db:"metal_mine"`
	CrystalMine          int        `db:"crystal_mine"`
	DeuteriumSynthesizer int        `db:"deuterium_synthesizer"`
	SolarPlant           int        `db:"solar_plant"`
	FusionPlant          int        `db:"fusion_plant"`
	RobotFactory         int        `db:"robot_factory"`
	NanoFactory          int        `db:"nano_factory"`
	Hangar               int        `db:"hangar"`
	MetalStorage         int        `db:"metal_storage"`
	CrystalStorage       int        `db:"crystal_storage"`
	DeuteriumStorage     int        `db:"deuterium_storage"`
	Laboratory           int        `db:"laboratory"`
	Terraformer          int        `db:"terraformer"`
	University           int        `db:"university"`
	AllianceDepot        int        `db:"alliance_depot"`
	MissileSilo          int        `db:"missile_silo"`
	MoonBase             int        `db:"moon_base"`
	Phalanx              int        `db:"phalanx"`
	JumpGate             int        `db:"jump_gate"`
	IDLuna               *int64     `db:"id_luna"` // Puede ser NULL
	LastJumpTime         *time.Time `db:"last_jump_time"`
}
