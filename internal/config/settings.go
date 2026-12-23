package config

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Settings son los parámetros editables del servidor desde el panel admin.
type Settings struct {
	ServerName           string  `json:"server_name"`
	NewsText             string  `json:"news_text"`
	GameSpeed            float64 `json:"game_speed"`
	FleetSpeed           float64 `json:"fleet_speed"`
	ResourceMultiplier   float64 `json:"resource_multiplier"`
	StorageMultiplier    float64 `json:"storage_multiplier"`
	MaxOverflow          float64 `json:"max_overflow"`
	MetalBasicIncome     float64 `json:"metal_basic_income"`
	CrystalBasicIncome   float64 `json:"crystal_basic_income"`
	DeuteriumBasicIncome float64 `json:"deuterium_basic_income"`
	MinBuildTime         int     `json:"min_build_time"`
	MoonFactor           float64 `json:"moon_factor"`
	MoonChance           float64 `json:"moon_chance"`
	GateWaitTime         int     `json:"gate_wait_time"`
	RegistrationOpen     bool    `json:"registration_open"`
	MaxPlayers           int     `json:"max_players"`
	ForumURL             string  `json:"forum_url"`
	DarkmatterCostTrader int     `json:"darkmatter_cost_trader"`
	TradeAllowedShips    string  `json:"trade_allowed_ships"`
	TradeCharge          float64 `json:"trade_charge"`
	MailActive           bool    `json:"mail_active"`
	InactiveMailDays     int     `json:"del_user_sendmail"`
	RefActive            bool    `json:"ref_active"`
	RefBonus             int     `json:"ref_bonus"`
	RefMinPoints         int     `json:"ref_minpoints"`
	EraEnabled           bool    `json:"era_enabled"`
	EraStart             string  `json:"era_start"`
	Era2Day              int     `json:"era2_day"`
	Era3Day              int     `json:"era3_day"`
	EraMineCap           int     `json:"era_mine_cap"`
	EraGlobalPoints      int     `json:"era_global_points"`
	CommanderCost        int     `json:"commander_cost"`
	CommanderDays        int     `json:"commander_days"`
	CosmeticCost         int     `json:"cosmetic_cost"`
	SectorZeroTarget     int     `json:"sector_zero_target"`
	SectorZeroSiegeDays  int     `json:"sector_zero_siege_days"`

	// Parámetros del config del 2Moons original (ShowConfigUniPage / ShowConfigBasicPage).
	UniName                 string  `json:"uni_name"`
	GameName                string  `json:"game_name"`
	GameDisable             bool    `json:"game_disable"`
	CloseReason             string  `json:"close_reason"`
	Lang                    string  `json:"lang"`
	AdmAttack               bool    `json:"adm_attack"`
	OverviewNewsFrame       bool    `json:"overview_newsframe"`
	MessageDeleteBehavior   int     `json:"message_delete_behavior"`
	MessageDeleteDays       int     `json:"message_delete_days"`
	NoobProtection          bool    `json:"noobprotection"`
	NoobProtectionTime      int     `json:"noobprotectiontime"`
	NoobProtectionMulti     int     `json:"noobprotectionmulti"`
	EnergyBasicIncome       float64 `json:"energy_basic_income"`
	InitialFields           int     `json:"initial_fields"`
	PlanetFactor            float64 `json:"planet_factor"`
	MetalStart              float64 `json:"metal_start"`
	CrystalStart            float64 `json:"crystal_start"`
	DeuteriumStart          float64 `json:"deuterium_start"`
	DarkmatterStart         float64 `json:"darkmatter_start"`
	MaxElementsBuild        int     `json:"max_elements_build"`
	MaxElementsTech         int     `json:"max_elements_tech"`
	MaxElementsShips        int     `json:"max_elements_ships"`
	MaxFleetPerBuild        int64   `json:"max_fleet_per_build"`
	FactorUniversity        float64 `json:"factor_university"`
	FleetCdr                float64 `json:"fleet_cdr"`
	DefsCdr                 float64 `json:"defs_cdr"`
	MaxGalaxy               int     `json:"max_galaxy"`
	MaxSystem               int     `json:"max_system"`
	MaxPlanets              int     `json:"max_planets"`
	MaxDMMissions           int     `json:"max_dm_missions"`
	SiloFactor              float64 `json:"silo_factor"`
	DebrisMoon              bool    `json:"debris_moon"`
	MaxFleetsPerACS         int     `json:"max_fleets_per_acs"`
	VmodeMinTime            int     `json:"vmode_min_time"`
	RefMaxReferals          int     `json:"ref_max_referals"`
	AllianceCreateMinPoints int64   `json:"alliance_create_min_points"`
	ChatClosed              bool    `json:"chat_closed"`
	ChatAllowChan           bool    `json:"chat_allowchan"`
	ChatAllowMes            bool    `json:"chat_allowmes"`
	ChatLogMessage          bool    `json:"chat_logmessage"`
	ChatBotName             string  `json:"chat_botname"`
	DelOldstuff             int     `json:"del_oldstuff"`
	Moduls                  string  `json:"moduls"` // 43 banderas de módulos (MODULE_* del original)
	MailUse                 int     `json:"mail_use"`
	SMTPHost                string  `json:"smtp_host"`
	SMTPPort                int     `json:"smtp_port"`
	SMTPUser                string  `json:"smtp_user"`
	SMTPPass                string  `json:"smtp_pass"`
	SMTPSSL                 string  `json:"smtp_ssl"`
	SMTPSendmail            string  `json:"smtp_sendmail"`
	SmailPath               string  `json:"smail_path"`
	StatSettings            int     `json:"stat_settings"`
	Stat                    int     `json:"stat"`
	StatLevel               int     `json:"stat_level"`
}

// DefaultSettings reproduce la configuración del 2Moons original.
func DefaultSettings() Settings {
	return Settings{
		ServerName:           "2MOONS: Second Genesis",
		NewsText:             "Bienvenido a la Segunda Genesis. Construye, explora y conquista.",
		GameSpeed:            2500,
		FleetSpeed:           2500,
		ResourceMultiplier:   1,
		StorageMultiplier:    1,
		MaxOverflow:          1,
		MinBuildTime:         1,
		MoonFactor:           1,
		MoonChance:           20,
		GateWaitTime:         3600,
		RegistrationOpen:     true,
		MaxPlayers:           1000,
		ForumURL:             "http://2moons.cc",
		DarkmatterCostTrader: 750,
		TradeAllowedShips:    "202,401",
		TradeCharge:          30,
		MailActive:           false,
		InactiveMailDays:     21,
		RefActive:            false,
		RefBonus:             1000,
		RefMinPoints:         2000,
		EraEnabled:           false,
		EraStart:             "",
		Era2Day:              15,
		Era3Day:              41,
		EraMineCap:           25,
		EraGlobalPoints:      1000000,
		CommanderCost:        10000,
		CommanderDays:        30,
		CosmeticCost:         500,
		SectorZeroTarget:     1000000000,
		SectorZeroSiegeDays:  5,
		UniName:              "2Moons Universe",
		GameName:             "2MOONS: Second Genesis",
		GameDisable:          false,
		CloseReason:          "",
		Lang:                 "es",
		AdmAttack:            false,
		OverviewNewsFrame:    true,
		MessageDeleteBehavior: 0,
		MessageDeleteDays:    7,
		NoobProtection:       false,
		NoobProtectionTime:   5000,
		NoobProtectionMulti:  5,
		EnergyBasicIncome:    0,
		InitialFields:        163,
		PlanetFactor:         1,
		MetalStart:           500,
		CrystalStart:         500,
		DeuteriumStart:       0,
		DarkmatterStart:      0,
		MaxElementsBuild:     5,
		MaxElementsTech:      2,
		MaxElementsShips:     10,
		MaxFleetPerBuild:     1000000,
		FactorUniversity:     8,
		FleetCdr:             30,
		DefsCdr:              0,
		MaxGalaxy:            9,
		MaxSystem:            400,
		MaxPlanets:           15,
		MaxDMMissions:        1,
		SiloFactor:           1,
		DebrisMoon:           true,
		MaxFleetsPerACS:      16,
		VmodeMinTime:         259200,
		RefMaxReferals:       5,
		AllianceCreateMinPoints: 0,
		ChatClosed:           false,
		ChatAllowChan:        true,
		ChatAllowMes:         true,
		ChatLogMessage:       true,
		ChatBotName:          "2Moons",
		DelOldstuff:          7,
		Moduls:               strings.Repeat("1", 43),
		MailUse:              0,
		SMTPHost:             "",
		SMTPPort:             25,
		SMTPUser:             "",
		SMTPPass:             "",
		SMTPSSL:              "",
		SMTPSendmail:         "noreply@2moons.local",
		SmailPath:            "/usr/sbin/sendmail",
		StatSettings:         1000,
		Stat:                 0,
		StatLevel:            2,
	}
}

var (
	settingsMu sync.RWMutex
	settings   = DefaultSettings()
)

// SettingsSnapshot devuelve una copia consistente de la configuración actual.
func SettingsSnapshot() Settings {
	settingsMu.RLock()
	defer settingsMu.RUnlock()
	return settings
}

// LoadSettings siembra los valores por defecto en BD y los carga en memoria.
func LoadSettings(ctx context.Context, dbpool *pgxpool.Pool) error {
	s := DefaultSettings()
	values := map[string]any{
		"server_name": s.ServerName, "news_text": s.NewsText,
		"game_speed": s.GameSpeed, "fleet_speed": s.FleetSpeed,
		"resource_multiplier": s.ResourceMultiplier, "storage_multiplier": s.StorageMultiplier,
		"max_overflow": s.MaxOverflow, "metal_basic_income": s.MetalBasicIncome,
		"crystal_basic_income": s.CrystalBasicIncome, "deuterium_basic_income": s.DeuteriumBasicIncome,
		"min_build_time": s.MinBuildTime, "moon_factor": s.MoonFactor,
		"moon_chance": s.MoonChance, "gate_wait_time": s.GateWaitTime,
		"registration_open": s.RegistrationOpen, "max_players": s.MaxPlayers,
		"forum_url": s.ForumURL, "darkmatter_cost_trader": s.DarkmatterCostTrader,
		"trade_allowed_ships": s.TradeAllowedShips, "trade_charge": s.TradeCharge,
		"mail_active": s.MailActive, "del_user_sendmail": s.InactiveMailDays,
		"ref_active": s.RefActive, "ref_bonus": s.RefBonus, "ref_minpoints": s.RefMinPoints,
		"era_enabled": s.EraEnabled, "era_start": s.EraStart, "era2_day": s.Era2Day,
		"era3_day": s.Era3Day, "era_mine_cap": s.EraMineCap, "era_global_points": s.EraGlobalPoints,
		"commander_cost": s.CommanderCost, "commander_days": s.CommanderDays,
		"cosmetic_cost": s.CosmeticCost, "sector_zero_target": s.SectorZeroTarget,
		"sector_zero_siege_days": s.SectorZeroSiegeDays,
		"uni_name": s.UniName, "game_name": s.GameName, "game_disable": s.GameDisable,
		"close_reason": s.CloseReason, "lang": s.Lang,
		"adm_attack": s.AdmAttack, "overview_newsframe": s.OverviewNewsFrame,
		"message_delete_behavior": s.MessageDeleteBehavior, "message_delete_days": s.MessageDeleteDays,
		"noobprotection": s.NoobProtection, "noobprotectiontime": s.NoobProtectionTime,
		"noobprotectionmulti": s.NoobProtectionMulti, "energy_basic_income": s.EnergyBasicIncome,
		"initial_fields": s.InitialFields, "planet_factor": s.PlanetFactor,
		"metal_start": s.MetalStart, "crystal_start": s.CrystalStart,
		"deuterium_start": s.DeuteriumStart, "darkmatter_start": s.DarkmatterStart,
		"max_elements_build": s.MaxElementsBuild, "max_elements_tech": s.MaxElementsTech,
		"max_elements_ships": s.MaxElementsShips, "max_fleet_per_build": s.MaxFleetPerBuild,
		"factor_university": s.FactorUniversity, "fleet_cdr": s.FleetCdr, "defs_cdr": s.DefsCdr,
		"max_galaxy": s.MaxGalaxy, "max_system": s.MaxSystem, "max_planets": s.MaxPlanets,
		"max_dm_missions": s.MaxDMMissions,
		"silo_factor": s.SiloFactor, "debris_moon": s.DebrisMoon,
		"max_fleets_per_acs": s.MaxFleetsPerACS, "vmode_min_time": s.VmodeMinTime,
		"ref_max_referals": s.RefMaxReferals, "alliance_create_min_points": s.AllianceCreateMinPoints,
		"chat_closed": s.ChatClosed, "chat_allowchan": s.ChatAllowChan,
		"chat_allowmes": s.ChatAllowMes, "chat_logmessage": s.ChatLogMessage,
		"chat_botname": s.ChatBotName, "del_oldstuff": s.DelOldstuff, "moduls": s.Moduls,
		"mail_use": s.MailUse, "smtp_host": s.SMTPHost, "smtp_port": s.SMTPPort,
		"smtp_user": s.SMTPUser, "smtp_pass": s.SMTPPass, "smtp_ssl": s.SMTPSSL,
		"smtp_sendmail": s.SMTPSendmail, "smail_path": s.SmailPath,
		"stat_settings": s.StatSettings, "stat": s.Stat, "stat_level": s.StatLevel,
	}
	for key, value := range values {
		val, err := json.Marshal(value)
		if err != nil {
			return err
		}
		if _, err := dbpool.Exec(ctx, `INSERT INTO server_config (key, value)
			VALUES ($1, $2) ON CONFLICT (key) DO NOTHING`, key, string(val)); err != nil {
			return err
		}
	}

	rows, err := dbpool.Query(ctx, `SELECT key, value FROM server_config`)
	if err != nil {
		return err
	}
	defer rows.Close()

	data, err := json.Marshal(s)
	if err != nil {
		return err
	}
	patch := make(map[string]json.RawMessage)
	stale := []string{}
	for rows.Next() {
		var key string
		var value []byte
		if err := rows.Scan(&key, &value); err != nil {
			return err
		}
		if _, known := values[key]; known {
			patch[key] = json.RawMessage(value)
		} else {
			stale = append(stale, key)
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	updated, err := applyPatch(s, data, patch)
	if err != nil {
		return err
	}
	// Las claves eliminadas de versiones anteriores no deben bloquear el arranque.
	for _, key := range stale {
		if _, err := dbpool.Exec(ctx, `DELETE FROM server_config WHERE key = $1`, key); err != nil {
			return err
		}
	}
	settingsMu.Lock()
	settings = updated
	settingsMu.Unlock()
	return nil
}

// UpdateSettings valida y persiste los cambios del panel admin y los aplica en vivo.
func UpdateSettings(ctx context.Context, dbpool *pgxpool.Pool, patch map[string]json.RawMessage) (Settings, error) {
	s := SettingsSnapshot()
	data, err := json.Marshal(s)
	if err != nil {
		return s, err
	}
	updated, err := applyPatch(s, data, patch)
	if err != nil {
		return s, err
	}

	for key, value := range patch {
		if _, err := dbpool.Exec(ctx, `INSERT INTO server_config (key, value)
			VALUES ($1, $2) ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = NOW()`,
			key, string(value)); err != nil {
			return s, err
		}
	}
	settingsMu.Lock()
	settings = updated
	settingsMu.Unlock()
	return updated, nil
}

func applyPatch(s Settings, base []byte, patch map[string]json.RawMessage) (Settings, error) {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(base, &raw); err != nil {
		return s, err
	}
	for key, value := range patch {
		if _, ok := raw[key]; !ok {
			return s, fmt.Errorf("parámetro desconocido: %s", key)
		}
		raw[key] = value
	}
	merged, err := json.Marshal(raw)
	if err != nil {
		return s, err
	}
	var out Settings
	if err := json.Unmarshal(merged, &out); err != nil {
		return s, fmt.Errorf("valor inválido en configuración: %w", err)
	}
	if out.GameSpeed < 100 || out.FleetSpeed < 100 {
		return s, fmt.Errorf("las velocidades deben ser >= 100")
	}
	if out.ResourceMultiplier <= 0 || out.StorageMultiplier <= 0 || out.MaxOverflow <= 0 {
		return s, fmt.Errorf("los multiplicadores deben ser > 0")
	}
	if out.MoonChance < 0 || out.MoonChance > 100 || out.MoonFactor < 0 {
		return s, fmt.Errorf("moon_chance debe estar entre 0 y 100 y moon_factor >= 0")
	}
	if out.MinBuildTime < 1 || out.GateWaitTime < 0 || out.MaxPlayers < 1 {
		return s, fmt.Errorf("valores de tiempo o límite de jugadores inválidos")
	}
	if out.ServerName == "" {
		return s, fmt.Errorf("server_name no puede estar vacío")
	}
	if out.DarkmatterCostTrader < 0 {
		return s, fmt.Errorf("darkmatter_cost_trader no puede ser negativo")
	}
	if out.TradeCharge < 0 || out.TradeCharge > 100 {
		return s, fmt.Errorf("trade_charge debe estar entre 0 y 100")
	}
	if out.ForumURL != "" && !strings.HasPrefix(out.ForumURL, "http://") && !strings.HasPrefix(out.ForumURL, "https://") {
		return s, fmt.Errorf("forum_url debe ser una URL http(s)")
	}
	if out.InactiveMailDays < 1 || out.RefBonus < 0 || out.RefMinPoints < 0 {
		return s, fmt.Errorf("valores de cronjob inválidos")
	}
	if out.Era2Day < 1 || out.Era3Day <= out.Era2Day || out.EraMineCap < 1 || out.EraGlobalPoints < 0 {
		return s, fmt.Errorf("valores de era inválidos")
	}
	if out.CommanderCost < 0 || out.CommanderDays < 1 || out.CosmeticCost < 0 ||
		out.SectorZeroTarget < 1 || out.SectorZeroSiegeDays < 1 {
		return s, fmt.Errorf("valores de Commander/Sector Cero inválidos")
	}
	if out.EraStart != "" {
		if _, err := time.Parse(time.RFC3339, out.EraStart); err != nil {
			return s, fmt.Errorf("era_start debe ser RFC3339 (ej. 2026-01-01T00:00:00Z)")
		}
	}
	if out.MaxElementsBuild < 1 || out.MaxElementsTech < 1 || out.MaxElementsShips < 1 ||
		out.MaxFleetPerBuild < 1 || out.FactorUniversity < 0 || out.FactorUniversity >= 100 {
		return s, fmt.Errorf("valores de colas o factor universidad inválidos")
	}
	if out.FleetCdr < 0 || out.FleetCdr > 100 || out.DefsCdr < 0 || out.DefsCdr > 100 {
		return s, fmt.Errorf("fleet_cdr y defs_cdr deben estar entre 0 y 100")
	}
	if out.MaxGalaxy < 1 || out.MaxGalaxy > 9 || out.MaxSystem < 1 || out.MaxPlanets < 1 ||
		out.MaxPlanets > 15 || out.MessageDeleteDays < 1 ||
		out.DelOldstuff < 1 || out.VmodeMinTime < 0 || out.MaxFleetsPerACS < 1 ||
		out.MaxDMMissions < 0 || out.SiloFactor < 0 ||
		out.InitialFields < 1 || out.PlanetFactor <= 0 ||
		out.NoobProtectionTime < 0 || out.NoobProtectionMulti < 1 || out.RefMaxReferals < 0 ||
		out.AllianceCreateMinPoints < 0 || out.EnergyBasicIncome < 0 {
		return s, fmt.Errorf("valores de universo, economía o protección inválidos")
	}
	if len(out.Moduls) != 43 || strings.Trim(out.Moduls, "01") != "" {
		return s, fmt.Errorf("moduls debe tener exactamente 43 caracteres 0/1")
	}
	if out.MailUse < 0 || out.MailUse > 1 || out.SMTPPort < 0 || out.SMTPPort > 65535 ||
		(out.SMTPSSL != "" && out.SMTPSSL != "ssl" && out.SMTPSSL != "tls") {
		return s, fmt.Errorf("configuración SMTP inválida")
	}
	if out.StatSettings < 1 || out.Stat < 0 || out.Stat > 2 || out.StatLevel < 0 {
		return s, fmt.Errorf("valores de estadísticas inválidos")
	}
	return out, nil
}

// IsModuleEnabled replica isModuleAvailable() del original: los administradores
// siempre ven todos los módulos.
func IsModuleEnabled(s Settings, id int, isAdmin bool) bool {
	if isAdmin || id < 0 || id >= len(s.Moduls) {
		return true
	}
	return s.Moduls[id] == '1'
}
