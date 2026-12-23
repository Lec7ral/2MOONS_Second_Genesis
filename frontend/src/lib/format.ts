export function num(value: number | undefined | null): string {
	if (value === undefined || value === null || !Number.isFinite(value)) return '0';
	return Math.floor(value).toLocaleString('es-ES');
}

export function compact(value: number | undefined | null): string {
	if (value === undefined || value === null || !Number.isFinite(value)) return '0';
	const n = Math.floor(value);
	if (n >= 1_000_000_000) return `${(n / 1_000_000_000).toFixed(1)} B`;
	if (n >= 1_000_000) return `${(n / 1_000_000).toFixed(1)} M`;
	if (n >= 10_000) return `${(n / 1_000).toFixed(1)} k`;
	return num(n);
}

export function coords(galaxy: number, system: number, position: number): string {
	return `[${galaxy}:${system}:${position}]`;
}

const originalPlanetFamilies = [
	{ name: 'normaltempplanet', count: 7 },
	{ name: 'eisplanet', count: 10 },
	{ name: 'wasserplanet', count: 9 },
	{ name: 'dschjungelplanet', count: 10 },
	{ name: 'trockenplanet', count: 10 },
	{ name: 'wuestenplanet', count: 10 },
	{ name: 'gasplanet', count: 8 }
];

export function planetImage(isMoon: boolean, position: number, seed = 0): string {
	if (isMoon) return '/images/planets/mond.jpg';
	const pos = Math.abs(Number(position) || 0);
	const s = Math.abs(Number(seed) || 0);
	const family = originalPlanetFamilies[pos % originalPlanetFamilies.length] ?? originalPlanetFamilies[0];
	const variant = 1 + ((pos * 3 + s) % family.count);
	return `/images/planets/${family.name}${String(variant).padStart(2, '0')}.jpg`;
}

export function planetThumbImage(isMoon: boolean, position: number, seed = 0): string {
	if (isMoon) return '/images/planets-small/s_mond.jpg';
	const pos = Math.abs(Number(position) || 0);
	const s = Math.abs(Number(seed) || 0);
	const family = originalPlanetFamilies[pos % originalPlanetFamilies.length] ?? originalPlanetFamilies[0];
	const variant = 1 + ((pos * 3 + s) % family.count);
	return `/images/planets-small/s_${family.name}${String(variant).padStart(2, '0')}.jpg`;
}

// Copias ilustradas del arte original con el tratamiento visual Second Genesis.
export function elementImage(id: number): string {
	return `/images/elements/${id}.jpg`;
}

export function resourceImage(kind: 'metal' | 'crystal' | 'deuterium' | 'energy' | 'darkmatter'): string {
	return `/images/resources/${kind}.jpg`;
}

export function countdown(iso: string, now = Date.now()): string {
	const seconds = Math.max(0, Math.floor((new Date(iso).getTime() - now) / 1000));
	if (seconds === 0) return 'completado';
	const h = Math.floor(seconds / 3600);
	const m = Math.floor((seconds % 3600) / 60);
	const s = seconds % 60;
	return h > 0
		? `${h}h ${String(m).padStart(2, '0')}m ${String(s).padStart(2, '0')}s`
		: `${String(m).padStart(2, '0')}m ${String(s).padStart(2, '0')}s`;
}
