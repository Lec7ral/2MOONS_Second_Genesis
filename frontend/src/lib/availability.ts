import { costFor, type ElementSpec } from './gamedata';
import { ELEMENT_NAMES, REQUIREMENTS } from './requirements';

const MOON_ONLY = new Set([41, 42, 43]);
const PLANET_ONLY = new Set([1, 2, 3, 4, 6, 12, 15, 31, 33, 44]);
const ERA1_BLOCKED = new Set([206, 207, 211, 213, 214, 215, 216, 217, 218, 219, 408, 409, 410, 411]);
const ERA2_BLOCKED = new Set([214, 216, 218, 411]);
const MINES = new Set([1, 2, 3]);

function parseCounts(raw: string | undefined): Record<string, number> {
	if (!raw) return {};
	try { return JSON.parse(raw) as Record<string, number>; } catch { return {}; }
}

export type EraState = { enabled: boolean; era: number; mine_cap: number } | null;

export type AvailabilityContext = {
	planet: any;
	era: EraState;
	levelOf: (id: number) => number;
	queueLen?: number;
	maxQueue?: number;
	pendingOf?: number;
	count?: number;
	maxCount?: number;
	siloFactor?: number;
	pendingRocketSlots?: number;
	maxFields?: number;
	usedFields?: number;
};

export type Availability = { allowed: boolean; reason: string };

/** Refleja en el cliente las mismas validaciones que aplican los handlers Go. */
export function elementAvailability(elem: ElementSpec, ctx: AvailabilityContext): Availability {
	const { planet, era, levelOf } = ctx;

	if (ctx.queueLen !== undefined && ctx.maxQueue !== undefined && ctx.queueLen >= ctx.maxQueue) {
		return { allowed: false, reason: 'Cola de producción llena' };
	}
	if (ctx.count !== undefined && ctx.maxCount !== undefined && ctx.count > ctx.maxCount) {
		return { allowed: false, reason: `Máximo ${ctx.maxCount} unidades por orden` };
	}
	if (era?.enabled) {
		if (era.era === 1 && ERA1_BLOCKED.has(elem.id)) {
			return { allowed: false, reason: 'Bloqueado hasta la Era 2 (Conflicto)' };
		}
		if (era.era === 2 && ERA2_BLOCKED.has(elem.id)) {
			return { allowed: false, reason: 'Bloqueado hasta la Era 3 (Supremacía)' };
		}
		if (era.era === 1 && MINES.has(elem.id)) {
			const target = levelOf(elem.id) + (ctx.pendingOf ?? 0) + 1;
			if (target > era.mine_cap) {
				return { allowed: false, reason: `Era 1: minas limitadas al nivel ${era.mine_cap}` };
			}
		}
	}
	if (MOON_ONLY.has(elem.id) && !planet.is_moon) {
		return { allowed: false, reason: 'Solo en lunas' };
	}
	if (PLANET_ONLY.has(elem.id) && planet.is_moon) {
		return { allowed: false, reason: 'Solo en planetas' };
	}
	if ((elem.kind === 'ship' || elem.kind === 'defense') && (planet.hangar ?? 0) < 1) {
		return { allowed: false, reason: 'Necesitas astillero Nv. 1' };
	}
	if (elem.id === 502 || elem.id === 503) {
		if ((planet.missile_silo ?? 0) < 4) {
			return { allowed: false, reason: 'Necesitas silo de misiles Nv. 4' };
		}
	}
	const reqs = REQUIREMENTS[elem.id] ?? {};
	for (const [rid, needed] of Object.entries(reqs)) {
		const id = Number(rid);
		const current = levelOf(id);
		if (current < needed) {
			return { allowed: false, reason: `Requiere ${ELEMENT_NAMES[id] ?? 'elemento ' + id} Nv. ${needed} (tienes ${current})` };
		}
	}
	if (elem.kind === 'building' && ctx.usedFields !== undefined && ctx.maxFields !== undefined && ctx.usedFields + 1 > ctx.maxFields) {
		return { allowed: false, reason: 'Campos insuficientes en el planeta' };
	}
	if (elem.id === 502 || elem.id === 503) {
		const ships = parseCounts(planet.ships);
		const max = (planet.missile_silo ?? 0) * 10 * Math.max(1, Math.floor(ctx.siloFactor ?? 1));
		const used = (ships['502'] ?? 0) + 2 * (ships['503'] ?? 0) + (ctx.pendingRocketSlots ?? 0);
		const need = (ctx.count ?? 1) * (elem.id === 503 ? 2 : 1);
		if (used + need > max) {
			return { allowed: false, reason: `Límite de misiles del silo (${max})` };
		}
	}
	const level = elem.kind === 'ship' || elem.kind === 'defense' ? 0 : levelOf(elem.id);
	const cost = costFor(elem, level, ctx.count ?? 1);
	if (planet.metal < cost.metal || planet.crystal < cost.crystal || planet.deuterium < cost.deuterium) {
		return { allowed: false, reason: 'Recursos insuficientes' };
	}
	return { allowed: true, reason: '' };
}
