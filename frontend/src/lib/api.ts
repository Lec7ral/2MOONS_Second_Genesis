const API_URL = 'http://localhost:8080';

export type Planet = {
	id: number;
	user_id: number;
	name: string;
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
};

export type Me = {
	id: number;
	username: string;
	main_planet_id: number | null;
	alloys: number;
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
	const response = await fetch(`${API_URL}${path}`, {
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
	return `ws://localhost:8080/ws?token=${getToken() ?? ''}`;
}
