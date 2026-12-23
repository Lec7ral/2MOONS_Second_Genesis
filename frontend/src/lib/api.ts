const API_URL = import.meta.env.VITE_API_URL ?? 'http://localhost:8080';

export function universePrefix(): string {
	if (typeof localStorage === 'undefined') return '';
	const id = Number(localStorage.getItem('universe') ?? '1');
	return id > 1 ? `/u/${id}` : '';
}
export function setUniverse(id: number): void {
	localStorage.setItem('universe', String(id));
}
export function universeBase(): string {
	return `${API_URL}${universePrefix()}`;
}

export type Planet = {
	id: number;
	user_id: number;
	name: string;
	is_moon: boolean;
	galaxy: number;
	system: number;
	position: number;
	metal: number;
	crystal: number;
	deuterium: number;
	energy: number;
	energy_used: number;
	metal_perhour: number;
	crystal_perhour: number;
	deuterium_perhour: number;
	metal_max: number;
	crystal_max: number;
	deuterium_max: number;
	diameter: number;
	field_current: number;
	field_max: number;
	temp_min: number;
	temp_max: number;
	building_queue: string | null;
	hangar_queue: string | null;
	ships: string;
	defenses: string;
	metal_mine: number;
	crystal_mine: number;
	deuterium_synthesizer: number;
	solar_plant: number;
	fusion_plant: number;
	robot_factory: number;
	nano_factory: number;
	hangar: number;
	metal_storage: number;
	crystal_storage: number;
	deuterium_storage: number;
	laboratory: number;
	terraformer: number;
	alliance_depot: number;
	missile_silo: number;
	moon_base: number;
	phalanx: number;
	jump_gate: number;
	spy_tech: number;
	computer_tech: number;
	military_tech: number;
	defence_tech: number;
	shield_tech: number;
	energy_tech: number;
	hyperspace_tech: number;
	combustion_tech: number;
	impulse_motor_tech: number;
	hyperspace_motor_tech: number;
	laser_tech: number;
	ionic_tech: number;
	buster_tech: number;
	expedition_tech: number;
	metal_proc_tech: number;
	crystal_proc_tech: number;
	deuterium_proc_tech: number;
	graviton_tech: number;
};

export type FlyingFleet = {
	id: number;
	user_id: number;
	start_planet_id: number;
	target_galaxy: number;
	target_system: number;
	target_position: number;
	mission: number;
	ships: Record<string, number>;
	departure_at: string;
	arrival_at: string;
	return_at: string | null;
	status: string;
};

export type Me = {
	id: number;
	username: string;
	main_planet_id: number | null;
	alliance_id: number | null;
	alliance_rank_id: number;
	alloys: number;
	auth_level: number;
	banned: boolean;
	command_points?: number;
	commander_active?: boolean;
	cosmetic_skin?: string;
	talent_faction?: string | null;
	medals?: string[];
};

export type ServerSettings = {
	server_name: string;
	news_text: string;
	game_speed: number;
	fleet_speed: number;
	resource_multiplier: number;
	storage_multiplier: number;
	max_overflow: number;
	metal_basic_income: number;
	crystal_basic_income: number;
	deuterium_basic_income: number;
	min_build_time: number;
	moon_factor: number;
	moon_chance: number;
	gate_wait_time: number;
	registration_open: boolean;
	max_players: number;
	forum_url: string;
	darkmatter_cost_trader: number;
	trade_allowed_ships: string;
	trade_charge: number;
	mail_active: boolean;
	del_user_sendmail: number;
	ref_active: boolean;
	ref_bonus: number;
	ref_minpoints: number;
	era_enabled: boolean;
	era_start: string;
	era2_day: number;
	era3_day: number;
	era_mine_cap: number;
	era_global_points: number;
	commander_cost: number;
	commander_days: number;
	cosmetic_cost: number;
	sector_zero_target: number;
	sector_zero_siege_days: number;
	uni_name: string;
	game_name: string;
	game_disable: boolean;
	close_reason: string;
	lang: string;
	adm_attack: boolean;
	overview_newsframe: boolean;
	message_delete_behavior: number;
	message_delete_days: number;
	noobprotection: boolean;
	noobprotectiontime: number;
	noobprotectionmulti: number;
	energy_basic_income: number;
	initial_fields: number;
	planet_factor: number;
	metal_start: number;
	crystal_start: number;
	deuterium_start: number;
	darkmatter_start: number;
	max_elements_build: number;
	max_elements_tech: number;
	max_elements_ships: number;
	max_fleet_per_build: number;
	factor_university: number;
	fleet_cdr: number;
	defs_cdr: number;
	max_galaxy: number;
	max_system: number;
	max_planets: number;
	max_dm_missions: number;
	silo_factor: number;
	debris_moon: boolean;
	max_fleets_per_acs: number;
	vmode_min_time: number;
	ref_max_referals: number;
	alliance_create_min_points: number;
	chat_closed: boolean;
	chat_allowchan: boolean;
	chat_allowmes: boolean;
	chat_logmessage: boolean;
	chat_botname: string;
	del_oldstuff: number;
	moduls: string;
	mail_use: number;
	smtp_host: string;
	smtp_port: number;
	smtp_user: string;
	smtp_pass: string;
	smtp_ssl: string;
	smtp_sendmail: string;
	smail_path: string;
	stat_settings: number;
	stat: number;
	stat_level: number;
};

export type AdminUser = {
	id: number;
	username: string;
	email: string;
	auth_level: number;
	banned: boolean;
	created_at: string;
	last_login: string;
	alliance_id: number | null;
	planet_count: number;
};

export type ServerStatus = {
	online: boolean;
	server_name: string;
	news_text: string;
	players: number;
	planets: number;
	alliances: number;
	era: string;
};

export type GalaxyPosition = {
	position: number;
	planet_id: number | null;
	planet_name: string;
	is_moon: boolean;
	moon_name: string;
	user_id: number | null;
	username: string;
	alliance_tag: string;
	is_pve: boolean;
	debris_metal: number;
	debris_crystal: number;
};

export type Message = {
	id: number;
	sender_id: number;
	sender: string;
	subject: string;
	body: string;
	read_at: string | null;
	created_at: string;
};

export type Note = {
	id: number;
	title: string;
	body: string;
	created_at: string;
};

export type StatRow = {
	rank: number;
	user_id: number;
	username: string;
	alliance_tag: string;
	planets: number;
	building_levels: number;
	tech_levels: number;
	points: number;
};

export type AllianceSummary = {
	id: number;
	tag: string;
	name: string;
	owner_id: number;
	owner_name: string;
	member_count: number;
	ally_request: string;
	ally_request_notallow: boolean;
	ally_max_members: number;
};

export type AllianceRank = {
	id: number;
	name: string;
	permissions: number;
};

export type AllianceMember = {
	user_id: number;
	username: string;
	rank_id: number;
	rank_name: string;
};

export type AllianceDetail = {
	id: number;
	tag: string;
	name: string;
	owner_id: number;
	owner_name: string;
	ally_request: string;
	ally_request_notallow: boolean;
	ally_request_min_points: number;
	ally_max_members: number;
	ranks: AllianceRank[];
	members: AllianceMember[];
};

export type AllianceChatMessage = {
	id: number;
	user_id: number;
	username: string;
	message: string;
	created_at: string;
};

export type PveTarget = {
	planet_id: number;
	name: string;
	galaxy: number;
	system: number;
	position: number;
	difficulty: number;
	respawn_at: string | null;
};

export type PlanetSummary = {
	id: number;
	name: string;
	is_moon: boolean;
	galaxy: number;
	system: number;
	position: number;
	planet_type: number;
};

export type QueueItem = {
	element_id: number;
	level: number;
	due_at: string;
};

export type Fleet = {	id: number;
	start_planet_id: number;
	target_galaxy: number;
	target_system: number;
	target_position: number;
	mission: number;
	ships: Record<string, number>;
	metal: number;
	crystal: number;
	deuterium: number;
	departure_at: string;
	arrival_at: string;
	return_at: string | null;
	status: string;
};

export type Report = {
	id: number;
	type: string;
	planet_id: number | null;
	payload: Record<string, unknown>;
	created_at: string;
};

export function getToken(): string | null {
	return localStorage.getItem('token');
}

export function setToken(token: string): void {
	localStorage.setItem('token', token);
}

export function clearToken(): void {
	localStorage.removeItem('token');
}

/** Llama a la API añadiendo el token JWT si existe. */
export async function api<T>(path: string, options: RequestInit = {}): Promise<T> {
	const token = getToken();
	const response = await fetch(`${universeBase()}${path}`, {
		...options,
		headers: {
			'Content-Type': 'application/json',
			...(token ? { Authorization: `Bearer ${token}` } : {}),
			...options.headers
		}
	});

	if (!response.ok) {
		const text = (await response.text()).trim();
		throw new Error(text || `Error ${response.status}`);
	}

	return (await response.json()) as T;
}

export function wsUrl(): string {
	return `${(import.meta.env.VITE_WS_URL ?? 'ws://localhost:8080').replace(/\/$/, '')}${universePrefix()}/ws?token=${getToken() ?? ''}`;
}
