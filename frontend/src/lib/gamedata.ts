// Catálogo ligero para la UI: nombres, costes base y factores del original.
// El servidor sigue siendo la única fuente de verdad para validar y cobrar.

export type ElementKind = 'building' | 'research' | 'ship' | 'defense';

export interface ElementSpec {
	id: number;
	name: string;
	kind: ElementKind;
	metal: number;
	crystal: number;
	deuterium: number;
	factor: number;
}

export const ELEMENTS: ElementSpec[] = [
	// Edificios
	{ id: 1, name: 'Mina de metal', kind: 'building', metal: 60, crystal: 15, deuterium: 0, factor: 1.5 },
	{ id: 2, name: 'Mina de cristal', kind: 'building', metal: 48, crystal: 24, deuterium: 0, factor: 1.5 },
	{ id: 3, name: 'Sintetizador de deuterio', kind: 'building', metal: 225, crystal: 75, deuterium: 0, factor: 1.5 },
	{ id: 4, name: 'Planta solar', kind: 'building', metal: 75, crystal: 30, deuterium: 0, factor: 1.5 },
	{ id: 12, name: 'Planta de fusión', kind: 'building', metal: 900, crystal: 360, deuterium: 180, factor: 2 },
	{ id: 14, name: 'Fábrica de robots', kind: 'building', metal: 400, crystal: 120, deuterium: 200, factor: 2 },
	{ id: 15, name: 'Nanofábrica', kind: 'building', metal: 1000000, crystal: 500000, deuterium: 100000, factor: 2 },
	{ id: 21, name: 'Astillero', kind: 'building', metal: 400, crystal: 200, deuterium: 100, factor: 2 },
	{ id: 22, name: 'Almacén de metal', kind: 'building', metal: 2000, crystal: 0, deuterium: 0, factor: 2 },
	{ id: 23, name: 'Almacén de cristal', kind: 'building', metal: 2000, crystal: 1000, deuterium: 0, factor: 2 },
	{ id: 24, name: 'Almacén de deuterio', kind: 'building', metal: 2000, crystal: 2000, deuterium: 0, factor: 2 },
	{ id: 31, name: 'Laboratorio', kind: 'building', metal: 200, crystal: 400, deuterium: 200, factor: 2 },
	{ id: 33, name: 'Terraformador', kind: 'building', metal: 0, crystal: 50000, deuterium: 100000, factor: 2 },
	{ id: 34, name: 'Depósito de alianza', kind: 'building', metal: 20000, crystal: 40000, deuterium: 0, factor: 2 },
	{ id: 41, name: 'Base lunar', kind: 'building', metal: 20000, crystal: 40000, deuterium: 20000, factor: 2 },
	{ id: 42, name: 'Falange', kind: 'building', metal: 20000, crystal: 40000, deuterium: 20000, factor: 2 },
	{ id: 43, name: 'Puerta de salto', kind: 'building', metal: 2000000, crystal: 4000000, deuterium: 2000000, factor: 2 },
	{ id: 44, name: 'Silo de misiles', kind: 'building', metal: 20000, crystal: 20000, deuterium: 1000, factor: 2 },

	// Tecnologías
	{ id: 106, name: 'Espionaje', kind: 'research', metal: 200, crystal: 1000, deuterium: 200, factor: 2 },
	{ id: 108, name: 'Ordenador', kind: 'research', metal: 0, crystal: 400, deuterium: 600, factor: 2 },
	{ id: 109, name: 'Tecnología militar', kind: 'research', metal: 800, crystal: 200, deuterium: 0, factor: 2 },
	{ id: 110, name: 'Tecnología de defensa', kind: 'research', metal: 200, crystal: 600, deuterium: 0, factor: 2 },
	{ id: 111, name: 'Blindaje', kind: 'research', metal: 1000, crystal: 0, deuterium: 0, factor: 2 },
	{ id: 113, name: 'Energía', kind: 'research', metal: 0, crystal: 800, deuterium: 400, factor: 2 },
	{ id: 114, name: 'Hiperespacio', kind: 'research', metal: 0, crystal: 4000, deuterium: 2000, factor: 2 },
	{ id: 115, name: 'Propulsión de combustión', kind: 'research', metal: 400, crystal: 0, deuterium: 600, factor: 2 },
	{ id: 117, name: 'Motor de impulso', kind: 'research', metal: 2000, crystal: 4000, deuterium: 600, factor: 2 },
	{ id: 118, name: 'Motor hiperespacial', kind: 'research', metal: 10000, crystal: 20000, deuterium: 6000, factor: 2 },
	{ id: 120, name: 'Láser', kind: 'research', metal: 200, crystal: 100, deuterium: 0, factor: 2 },
	{ id: 121, name: 'Iones', kind: 'research', metal: 1000, crystal: 300, deuterium: 100, factor: 2 },
	{ id: 122, name: 'Plasma', kind: 'research', metal: 2000, crystal: 4000, deuterium: 1000, factor: 2 },
	{ id: 123, name: 'Tecnología intergaláctica', kind: 'research', metal: 240000, crystal: 400000, deuterium: 160000, factor: 2 },
	{ id: 124, name: 'Expedición', kind: 'research', metal: 4000, crystal: 8000, deuterium: 4000, factor: 1.75 },
	{ id: 131, name: 'Metalúrgia', kind: 'research', metal: 750, crystal: 500, deuterium: 250, factor: 2 },
	{ id: 132, name: 'Cristalografía', kind: 'research', metal: 1000, crystal: 750, deuterium: 500, factor: 2 },
	{ id: 133, name: 'Procesado de deuterio', kind: 'research', metal: 1250, crystal: 1000, deuterium: 750, factor: 2 },
	{ id: 199, name: 'Gravitón', kind: 'research', metal: 0, crystal: 0, deuterium: 0, factor: 3 },

	// Naves
	{ id: 202, name: 'Carguero pequeño', kind: 'ship', metal: 2000, crystal: 2000, deuterium: 0, factor: 1 },
	{ id: 203, name: 'Carguero grande', kind: 'ship', metal: 6000, crystal: 6000, deuterium: 0, factor: 1 },
	{ id: 204, name: 'Caza ligero', kind: 'ship', metal: 3000, crystal: 1000, deuterium: 0, factor: 1 },
	{ id: 205, name: 'Caza pesado', kind: 'ship', metal: 6000, crystal: 4000, deuterium: 0, factor: 1 },
	{ id: 206, name: 'Crucero', kind: 'ship', metal: 20000, crystal: 7000, deuterium: 2000, factor: 1 },
	{ id: 207, name: 'Nave de batalla', kind: 'ship', metal: 45000, crystal: 15000, deuterium: 0, factor: 1 },
	{ id: 208, name: 'Colonizador', kind: 'ship', metal: 10000, crystal: 20000, deuterium: 10000, factor: 1 },
	{ id: 209, name: 'Reciclador', kind: 'ship', metal: 10000, crystal: 6000, deuterium: 2000, factor: 1 },
	{ id: 210, name: 'Sonda de espionaje', kind: 'ship', metal: 0, crystal: 1000, deuterium: 0, factor: 1 },
	{ id: 211, name: 'Bombardero', kind: 'ship', metal: 50000, crystal: 25000, deuterium: 15000, factor: 1 },
	{ id: 212, name: 'Satélite solar', kind: 'ship', metal: 0, crystal: 2000, deuterium: 500, factor: 1 },
	{ id: 213, name: 'Destructor', kind: 'ship', metal: 60000, crystal: 50000, deuterium: 15000, factor: 1 },
	{ id: 214, name: 'Estrella de la muerte', kind: 'ship', metal: 5000000, crystal: 4000000, deuterium: 1000000, factor: 1 },
	{ id: 215, name: 'Acorazado', kind: 'ship', metal: 30000, crystal: 40000, deuterium: 15000, factor: 1 },
	{ id: 216, name: 'Lune noir', kind: 'ship', metal: 8000000, crystal: 2000000, deuterium: 1500000, factor: 1 },
	{ id: 217, name: 'Transporte EV', kind: 'ship', metal: 35000, crystal: 20000, deuterium: 1500, factor: 1 },
	{ id: 218, name: 'Star crasher', kind: 'ship', metal: 275000000, crystal: 130000000, deuterium: 60000000, factor: 1 },
	{ id: 219, name: 'Giga reciclador', kind: 'ship', metal: 1000000, crystal: 600000, deuterium: 200000, factor: 1 },
	{ id: 220, name: 'Nave DM', kind: 'ship', metal: 6000000, crystal: 7000000, deuterium: 3000000, factor: 1 },
	{ id: 502, name: 'Interceptor de misiles', kind: 'ship', metal: 8000, crystal: 0, deuterium: 2000, factor: 1 },
	{ id: 503, name: 'Misil interplanetario', kind: 'ship', metal: 12500, crystal: 2500, deuterium: 10000, factor: 1 },

	// Defensas
	{ id: 401, name: 'Lanzamisiles', kind: 'defense', metal: 2000, crystal: 0, deuterium: 0, factor: 1 },
	{ id: 402, name: 'Láser pequeño', kind: 'defense', metal: 1500, crystal: 500, deuterium: 0, factor: 1 },
	{ id: 403, name: 'Láser grande', kind: 'defense', metal: 6000, crystal: 2000, deuterium: 0, factor: 1 },
	{ id: 404, name: 'Cañón de Gauss', kind: 'defense', metal: 20000, crystal: 15000, deuterium: 2000, factor: 1 },
	{ id: 405, name: 'Cañón iónico', kind: 'defense', metal: 2000, crystal: 6000, deuterium: 0, factor: 1 },
	{ id: 406, name: 'Cañón de plasma', kind: 'defense', metal: 50000, crystal: 50000, deuterium: 30000, factor: 1 },
	{ id: 407, name: 'Escudo pequeño', kind: 'defense', metal: 10000, crystal: 10000, deuterium: 0, factor: 1 },
	{ id: 408, name: 'Escudo grande', kind: 'defense', metal: 50000, crystal: 50000, deuterium: 0, factor: 1 },
	{ id: 409, name: 'Protector planetario', kind: 'defense', metal: 10000000, crystal: 5000000, deuterium: 2500000, factor: 1 },
	{ id: 410, name: 'Cañón gravitón', kind: 'defense', metal: 15000000, crystal: 15000000, deuterium: 0, factor: 1 },
	{ id: 411, name: 'Estación orbital', kind: 'defense', metal: 5000000000, crystal: 2000000000, deuterium: 500000000, factor: 1 }
];

const byKind: Record<ElementKind, ElementSpec[]> = {
	building: ELEMENTS.filter((e) => e.kind === 'building'),
	research: ELEMENTS.filter((e) => e.kind === 'research'),
	ship: ELEMENTS.filter((e) => e.kind === 'ship'),
	defense: ELEMENTS.filter((e) => e.kind === 'defense')
};

export function elementsOf(kind: ElementKind): ElementSpec[] {
	return byKind[kind];
}

export function elementByID(id: number): ElementSpec | undefined {
	return ELEMENTS.find((e) => e.id === id);
}

export function costFor(spec: ElementSpec, level: number, count = 1) {
	const m = Math.pow(spec.factor, level);
	return {
		metal: spec.metal * m * count,
		crystal: spec.crystal * m * count,
		deuterium: spec.deuterium * m * count
	};
}

/** Segundos estimados con game_speed 2500; orientativo, el servidor calcula el real. */
export function secondsFor(spec: ElementSpec, cost: ReturnType<typeof costFor>, planet: { robot_factory: number; nano_factory: number; hangar: number; laboratory: number; university: number }): number {
	const total = cost.metal + cost.crystal;
	let seconds = 0;
	if (spec.kind === 'building') {
		seconds = (total / (2500 * (1 + planet.robot_factory))) * Math.pow(0.5, planet.nano_factory) * 3600;
	} else if (spec.kind === 'research') {
		seconds = (total / (1000 * (1 + planet.laboratory))) * Math.pow(0.92, planet.university) * 3600;
	} else {
		seconds = (total / (2500 * (1 + planet.hangar))) * Math.pow(0.5, planet.nano_factory) * 3600;
	}
	return Math.max(1, Math.floor(seconds));
}
