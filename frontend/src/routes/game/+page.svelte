<script lang="ts">
	import { onMount } from 'svelte';
	import { api, clearToken, getToken, wsUrl, type Fleet, type FlyingFleet, type GalaxyPosition, type Me, type Message, type Note, type Planet, type PlanetSummary, type PveTarget, type QueueItem, type Report, type StatRow } from '$lib/api';
	import { compact, coords, countdown, elementImage, num, planetImage, planetThumbImage } from '$lib/format';
	import { elementAvailability, type EraState } from '$lib/availability';
	import { bbcodeToHtml } from '$lib/bbcode';
	import { MENU_LABEL_KEYS, SUPPORTED_LANGS, t, type SupportedLang } from '$lib/i18n';
	import { EMOTICONS, emoticonHtml } from '$lib/emoticons';
	import { elementsOf, elementByID, type ElementSpec } from '$lib/gamedata';
	import ResourceHud from '$lib/components/ResourceHud.svelte';
	import ModuleList from '$lib/components/ModuleList.svelte';

	type Tab = 'overview' | 'buildings' | 'research' | 'shipyard' | 'officiers' | 'talents' | 'sectorzero' | 'fleet' | 'colonies' | 'galaxy' | 'messages' | 'notes' | 'statistics' | 'simulator' | 'reports' | 'chat' | 'buddies' | 'tickets' | 'records' | 'trader' | 'battlehall' | 'techtree' | 'acs' | 'faq' | 'changelog' | 'bans' | 'settings';
	const menuGroups: { id: string; title: string; icon: string; items: { id: Tab; label: string; module: number }[] }[] = [
		{
			id: 'empire', title: 'Imperio', icon: 'menu_acc.png',
			items: [
				{ id: 'overview', label: 'Visión general', module: 15 },
				{ id: 'colonies', label: 'Colonias y PVE', module: 15 },
				{ id: 'buildings', label: 'Edificios', module: 2 },
				{ id: 'research', label: 'Investigación', module: 3 },
				{ id: 'shipyard', label: 'Astillero', module: 4 },
				{ id: 'officiers', label: 'Oficiales', module: 18 },
				{ id: 'talents', label: 'Talentos', module: 18 },
				{ id: 'trader', label: 'Comerciante', module: 13 },
				{ id: 'techtree', label: 'Árbol tecnológico', module: 28 },
				{ id: 'simulator', label: 'Simulador', module: 39 },
				{ id: 'reports', label: 'Informes', module: 10 }
			]
		},
		{
			id: 'ops', title: 'Galaxia y operaciones', icon: 'menu_wirt.png',
			items: [
				{ id: 'fleet', label: 'Flota', module: 9 },
				{ id: 'galaxy', label: 'Galaxia', module: 11 },
				{ id: 'acs', label: 'Ataque ACS', module: 42 },
				{ id: 'battlehall', label: 'Salón de batalla', module: 12 },
				{ id: 'statistics', label: 'Estadísticas', module: 25 },
				{ id: 'records', label: 'Récords', module: 22 },
				{ id: 'sectorzero', label: 'Sector Cero', module: 42 },
				{ id: 'faq', label: 'Preguntas', module: 28 },
				{ id: 'changelog', label: 'Cambios', module: 37 },
				{ id: 'bans', label: 'Baneos', module: 21 }
			]
		},
		{
			id: 'comms', title: 'Comunidad y cuenta', icon: 'menu_com.png',
			items: [
				{ id: 'messages', label: 'Mensajes', module: 16 },
				{ id: 'notes', label: 'Notas', module: 17 },
				{ id: 'chat', label: 'Chat global', module: 7 },
				{ id: 'buddies', label: 'Amigos', module: 6 },
				{ id: 'tickets', label: 'Soporte', module: 27 },
				{ id: 'settings', label: 'Ajustes', module: 23 }
			]
		}
	];

	const shipNames: Record<number, string> = {
		202: 'Carguero pequeño', 203: 'Carguero grande', 204: 'Caza ligero', 205: 'Caza pesado',
		206: 'Crucero', 207: 'Nave de batalla', 208: 'Colonizador', 209: 'Reciclador',
		210: 'Sonda de espionaje', 211: 'Bombardero', 212: 'Satélite solar', 213: 'Destructor',
		214: 'Estrella de la muerte', 215: 'Acorazado'
	};

	let uiLang = $state<SupportedLang>('es');
	let tab = $state<Tab>('overview');
	let menuOpen = $state(false);
	function selectTab(id: Tab): void {
		tab = id;
		menuOpen = false;
		if (id === 'galaxy') loadGalaxy().catch(() => {});
		if (id === 'messages') loadMessages().catch(() => {});
		if (id === 'notes') loadNotes().catch(() => {});
		if (id === 'statistics') loadStats().catch(() => {});
		if (id === 'officiers') loadOfficiers().catch(() => {});
		if (id === 'talents') loadTalents().catch(() => {});
		if (id === 'sectorzero') loadSectorZero().catch(() => {});
		if (id === 'chat') loadChat().catch(() => {});
		if (id === 'buddies') loadBuddies().catch(() => {});
		if (id === 'tickets') loadTickets().catch(() => {});
		if (id === 'records') loadRecords().catch(() => {});
		if (id === 'fleet' || id === 'acs') loadACS().catch(() => {});
		if (id === 'battlehall') loadBattleHall().catch(() => {});
		if (id === 'techtree') loadTechtree().catch(() => {});
		if (id === 'faq') loadFaq().catch(() => {});
		if (id === 'changelog') loadChangelog().catch(() => {});
		if (id === 'bans') loadBans().catch(() => {});
		if (id === 'settings') { loadAccount().catch(() => {}); loadPush().catch(() => {}); }
	}
	let me = $state<Me | null>(null);
	let planets = $state<PlanetSummary[]>([]);
	let activePlanetID = $state(0);
	let planet = $state<Planet | null>(null);
	let queue = $state<QueueItem[]>([]);
	let hangarQueue = $state<{ element_id: number; count: number; due_at: string }[]>([]);
	let fleets = $state<Fleet[]>([]);
	let reports = $state<Report[]>([]);
	let pveTargets = $state<PveTarget[]>([]);
	let connected = $state(false);
	let busy = $state(false);
	let error = $state('');
	let notice = $state('');
	let now = $state(Date.now());

	// Formularios
	let shipyardElement = $state(202);
	let shipyardCount = $state(1);
	let targetGalaxy = $state(1);
	let targetSystem = $state(1);
	let targetPosition = $state(1);
	let mission = $state(3);
	let fleetShipID = $state(202);
	let shipCount = $state(1);
	let cargoMetal = $state(0);
	let cargoCrystal = $state(0);
	let cargoDeuterium = $state(0);
	let speed = $state(10);
	let phalanxGalaxy = $state(1);
	let phalanxSystem = $state(1);
	let phalanxPosition = $state(1);
	let phalanxResult = $state<{ galaxy: number; system: number; fleets: FlyingFleet[] } | null>(null);
	let jumpTargetID = $state(0);
	let jumpShipID = $state(202);
	let jumpCount = $state(1);

	let ships = $derived(planet ? parseCounts(planet.ships) : {});
	let defenses = $derived(planet ? parseCounts(planet.defenses) : {});
	let buildingElements = $derived(elementsOf('building').filter((e) => planet ? (planet.is_moon ? e.id === 41 || e.id === 42 || e.id === 43 || e.id === 44 || e.id === 21 || e.id === 22 || e.id === 23 || e.id === 24 || e.id === 14 : !(e.id === 41 || e.id === 42 || e.id === 43)) : false));
	let researchElements = $derived(elementsOf('research'));

	function parseCounts(raw: string | undefined): Record<string, number> {
		if (!raw) return {};
		try { return JSON.parse(raw) as Record<string, number>; } catch { return {}; }
	}
	function parseQueue(p: Planet): QueueItem[] {
		if (!p.building_queue) return [];
		try { return JSON.parse(p.building_queue) as QueueItem[]; } catch { return []; }
	}
	function parseHangarQueue(p: Planet): { element_id: number; count: number; due_at: string }[] {
		if (!p.hangar_queue) return [];
		try { return JSON.parse(p.hangar_queue) as { element_id: number; count: number; due_at: string }[]; } catch { return []; }
	}
	function buildingLevel(id: number): number {
		if (!planet) return 0;
		const map: Record<number, number> = {
			1: planet.metal_mine, 2: planet.crystal_mine, 3: planet.deuterium_synthesizer,
			4: planet.solar_plant, 12: planet.fusion_plant, 14: planet.robot_factory,
			15: planet.nano_factory, 21: planet.hangar, 22: planet.metal_storage,
			23: planet.crystal_storage, 24: planet.deuterium_storage, 31: planet.laboratory,
			33: planet.terraformer, 34: planet.alliance_depot, 41: planet.moon_base, 42: planet.phalanx,
			43: planet.jump_gate, 44: planet.missile_silo
		};
		return map[id] ?? 0;
	}
	function researchLevel(id: number): number {
		if (!planet) return 0;
		const map: Record<number, number> = {
			106: planet.spy_tech, 108: planet.computer_tech, 109: planet.military_tech,
			110: planet.defence_tech, 111: planet.shield_tech, 113: planet.energy_tech,
			114: planet.hyperspace_tech, 115: planet.combustion_tech,
			117: planet.impulse_motor_tech, 118: planet.hyperspace_motor_tech,
			120: planet.laser_tech, 121: planet.ionic_tech, 122: planet.buster_tech,
			124: planet.expedition_tech, 131: planet.metal_proc_tech,
			132: planet.crystal_proc_tech, 133: planet.deuterium_proc_tech, 199: planet.graviton_tech
		};
		return map[id] ?? 0;
	}
	function unitCount(id: number): number {
		return ships[String(id)] ?? defenses[String(id)] ?? 0;
	}

	async function run(action: () => Promise<void>): Promise<void> {
		busy = true;
		error = '';
		notice = '';
		try {
			await action();
		} catch (err) {
			error = err instanceof Error ? err.message : String(err);
		} finally {
			busy = false;
		}
	}

	async function refresh(): Promise<void> {
		if (!planet) return;
		planet = await api<Planet>(`/api/planets/${planet.id}`);
		queue = parseQueue(planet);
		hangarQueue = parseHangarQueue(planet);
	}

	async function loadFleets(): Promise<void> {
		if (!planet) return;
		fleets = await api<Fleet[]>(`/api/planets/${planet.id}/fleets`);
	}
	async function loadReports(): Promise<void> {
		reports = await api<Report[]>('/api/reports');
	}

	async function selectPlanet(id: number): Promise<void> {
		activePlanetID = id;
		planet = await api<Planet>(`/api/planets/${id}`);
		queue = parseQueue(planet);
		hangarQueue = parseHangarQueue(planet);
		targetGalaxy = planet.galaxy;
		targetSystem = planet.system;
		targetPosition = planet.position;
		phalanxGalaxy = planet.galaxy;
		phalanxSystem = planet.system;
		phalanxPosition = planet.position;
		phalanxResult = null;
		jumpTargetID = 0;
		renameValue = planet.name;
		galaxyGalaxy = planet.galaxy;
		galaxySystem = planet.system;
		await loadFleets();
		await loadGalaxy();
	}

	async function load(): Promise<void> {
		me = await api<Me>('/api/me');
		planets = await api<PlanetSummary[]>('/api/planets');
		const initial = me.main_planet_id ?? planets[0]?.id;
		if (!initial) throw new Error('El comandante aún no tiene planetas');
		await selectPlanet(initial);
		await loadReports();
		pveTargets = await api<PveTarget[]>('/api/pve/targets');
	}

	async function build(elem: ElementSpec): Promise<void> {
		if (!planet) return;
		await run(async () => {
			await api(`/api/planets/${planet?.id}/build`, {
				method: 'POST', body: JSON.stringify({ element_id: elem.id })
			});
			notice = `${elem.name} añadido a la cola de construcción`;
			await refresh();
		});
	}
	async function research(elem: ElementSpec): Promise<void> {
		if (!planet) return;
		await run(async () => {
			await api(`/api/planets/${planet?.id}/research`, {
				method: 'POST', body: JSON.stringify({ element_id: elem.id })
			});
			notice = `Investigación de ${elem.name} iniciada`;
			await refresh();
		});
	}
	async function shipyardBuild(elem: ElementSpec, count: number): Promise<void> {
		if (!planet) return;
		await run(async () => {
			await api(`/api/planets/${planet?.id}/shipyard`, {
				method: 'POST', body: JSON.stringify({ element_id: elem.id, count })
			});
			notice = `${count} × ${elem.name} encolados en el astillero`;
			await refresh();
		});
	}
	async function sendFleet(): Promise<void> {
		if (!planet) return;
		await run(async () => {
			await api(`/api/planets/${planet?.id}/fleet/send`, {
				method: 'POST',
				body: JSON.stringify({
					target_galaxy: targetGalaxy, target_system: targetSystem, target_position: targetPosition,
					mission, ships: { [fleetShipID]: shipCount },
					metal: cargoMetal, crystal: cargoCrystal, deuterium: cargoDeuterium, speed,
					acs_group: mission === 2 ? acsGroup : 0
				})
			});
			notice = 'Flota desplegada';
			cargoMetal = 0; cargoCrystal = 0; cargoDeuterium = 0;
			await refresh();
			await loadFleets();
		});
	}
	async function scanPhalanx(): Promise<void> {
		if (!planet) return;
		await run(async () => {
			phalanxResult = await api(`/api/planets/${planet?.id}/phalanx`, {
				method: 'POST',
				body: JSON.stringify({ target_galaxy: phalanxGalaxy, target_system: phalanxSystem, target_position: phalanxPosition })
			});
			notice = 'Escaneo de falange completado';
			await refresh();
		});
	}
	async function jumpShips(): Promise<void> {
		if (!planet || jumpTargetID === 0) return;
		await run(async () => {
			await api(`/api/planets/${planet?.id}/jumpgate`, {
				method: 'POST', body: JSON.stringify({ target_planet_id: jumpTargetID, ships: { [jumpShipID]: jumpCount } })
			});
			notice = 'Salto hyperspacial completado';
			await refresh();
		});
	}
	function logout(): void {
		clearToken();
		location.href = '/';
	}

	onMount(() => {
		if (!getToken()) { location.href = '/'; return; }
		run(load).then(connect);
		loadEra().catch(() => {});
		api<{ lang: string }>('/api/settings')
			.then((s) => (uiLang = (s.lang as SupportedLang) || 'es'))
			.catch(() => {});
		loadLimits().catch(() => {});
		api<{ officiers: { id: number; level: number }[] }>('/api/officiers')
			.then((d) => (officerLevels = Object.fromEntries(d.officiers.map((o) => [o.id, o.level]))))
			.catch(() => {});
		const clock = setInterval(() => (now = Date.now()), 1000);
		return () => { clearInterval(clock); socket?.close(); };
	});

	let era = $state<{ enabled: boolean; era: number; name: string; day: number; days_to_next: number; next_unlock: string; global_points: number; global_points_threshold: number; mine_cap: number } | null>(null);
	let officerLevels = $state<Record<number, number>>({});
	let maxBuildQueue = $state(5);
	let maxTechQueue = $state(2);
	let maxShipQueue = $state(10);
	let maxFleetPerBuild = $state(1000000);
	let siloFactor = $state(1);
	let moduleFlags = $state('1'.repeat(43));
	const fieldBuildingIDs = [1, 2, 3, 4, 6, 12, 14, 15, 21, 22, 23, 24, 31, 33, 34, 41, 42, 43, 44];
	function maxPlanetFields(): number {
		return planet ? (planet.field_max ?? 163) + (planet.terraformer ?? 0) * 5 + (planet.moon_base ?? 0) * 3 : 163;
	}
	function usedPlanetFields(): number {
		if (!planet) return 0;
		let used = fieldBuildingIDs.reduce((sum, id) => sum + buildingLevel(id), 0);
		used += queue.length;
		return used;
	}
	function moduleEnabled(id: number): boolean {
		return (me?.auth_level ?? 0) >= 2 || moduleFlags[id] !== '0';
	}
	function fullLevelOf(id: number): number {
		return buildingLevel(id) || researchLevel(id) || officerLevels[id] || 0;
	}
	function eraState(): EraState {
		return era ? { enabled: era.enabled, era: era.era, mine_cap: era.mine_cap } : null;
	}
	function availabilityFor(kind: 'building' | 'research' | 'ship' | 'defense') {
		return (elem: ElementSpec) => {
			const queueLen = kind === 'building' ? queue.length : kind === 'ship' || kind === 'defense' ? hangarQueue.length : 0;
			const maxQueue = kind === 'building' ? maxBuildQueue + (me?.commander_active ? 5 : 0) :
				kind === 'research' ? maxTechQueue : maxShipQueue;
			const pending = kind === 'building'
				? queue.filter((q) => q.element_id === elem.id).length
				: kind === 'ship' || kind === 'defense'
					? hangarQueue.filter((q) => q.element_id === elem.id).length : 0;
			const pendingRocketSlots = elem.id === 502 || elem.id === 503
				? hangarQueue.reduce((sum, q) => sum + q.count * (q.element_id === 503 ? 2 : q.element_id === 502 ? 1 : 0), 0)
				: 0;
			return elementAvailability(elem, {
				planet, era: eraState(), levelOf: fullLevelOf,
				queueLen, maxQueue, pendingOf: pending,
				maxCount: kind === 'ship' || kind === 'defense' ? maxFleetPerBuild : undefined,
				siloFactor, pendingRocketSlots,
				maxFields: kind === 'building' ? maxPlanetFields() : undefined,
				usedFields: kind === 'building' ? usedPlanetFields() : undefined
			});
		};
	}
	async function loadEra(): Promise<void> {
		era = await api('/api/era');
	}
	async function loadLimits(): Promise<void> {
		try {
			const s = await api<{ max_elements_build: number; max_elements_tech: number; max_elements_ships: number; max_fleet_per_build: number; silo_factor: number; moduls: string }>('/api/status');
			maxBuildQueue = s.max_elements_build ?? 5;
			maxTechQueue = s.max_elements_tech ?? 2;
			maxShipQueue = s.max_elements_ships ?? 10;
			maxFleetPerBuild = s.max_fleet_per_build ?? 1000000;
			siloFactor = s.silo_factor ?? 1;
			moduleFlags = s.moduls ?? '1'.repeat(43);
		} catch { /* valores por defecto */ }
	}

	// Comunidad y utilidades
	let galaxyGalaxy = $state(1);
	let galaxySystem = $state(1);
	let galaxyData = $state<{ galaxy: number; system: number; positions: GalaxyPosition[] } | null>(null);
	let messages = $state<Message[]>([]);
	let msgTo = $state('');
	let msgSubject = $state('');
	let msgBody = $state('');
	let notes = $state<Note[]>([]);
	let noteTitle = $state('');
	let noteBody = $state('');
	let stats = $state<StatRow[]>([]);
	let simAttacker = $state('{"204": 10, "202": 2}');
	let simDefender = $state('{"204": 5}');
	let simDefenses = $state('{"401": 2}');
	let simResult = $state<any>(null);
	let renameValue = $state('');
	let officiersData = $state<{ darkmatter: number; officiers: { id: number; name: string; level: number; max_level: number; cost_dm: number }[] } | null>(null);

	let chatMessages = $state<{ id: number; username: string; role: number; text: string; created_at: string }[]>([]);
	let chatText = $state('');
	let chatChannel = $state(1);
	let soundEnabled = $state(true);
	let soundEl = $state<HTMLAudioElement | null>(null);
	function playAlertSound(): void {
		if (soundEnabled && soundEl) {
			soundEl.currentTime = 0;
			soundEl.play().catch(() => {});
		}
	}
	let chatOnline = $state<{ user_id: number; username: string; role: number; channel: number }[]>([]);
	let chatInvites = $state<{ user_id: number; username: string; channel: number }[]>([]);
	let chatBans = $state<{ user_id: number; username: string; date_time: string }[]>([]);
	let chatTargetID = $state(0);
	let chatTargetChannel = $state(2);
	let buddies = $state<{ friends: { id: number; user_id: number; username: string }[]; incoming: { id: number; user_id: number; username: string }[]; outgoing: { id: number; user_id: number; username: string }[] } | null>(null);
	let buddyName = $state('');
	let tickets = $state<{ id: number; subject: string; category: string; status: string; answer_count: number }[]>([]);
	let ticketSubject = $state('');
	let ticketMessage = $state('');
	let ticketCategory = $state('general');
	let ticketDetail = $state<{ ticket: { id: number; subject: string; status: string; category: string }; answers: { id: number; owner_name: string; message: string; is_staff: boolean; created_at: string }[] } | null>(null);
	let ticketAnswer = $state('');
	let records = $state<{ element_id: number; user_id: number; username: string; level: number }[]>([]);
	let account = $state<{ username: string; email: string; lang: string; theme: string; spy_count: number; vacation_mode: boolean } | null>(null);
	let accountEmail = $state('');
	let accountLang = $state('es');
	let accountTheme = $state('genesis');
	let accountSpyCount = $state(1);
	let currentPassword = $state('');
	let newPassword = $state('');
	let traderFrom = $state('metal');
	let traderTo = $state('crystal');
	let traderAmount = $state(100);
	let dealerElement = $state(202);
	let dealerCount = $state(1);
	let searchQuery = $state('');
	let searchResult = $state<{ players: { id: number; username: string; alliance: string }[]; planets: { id: number; name: string; galaxy: number; system: number; position: number }[]; alliances: { id: number; name: string; tag: string; members: number }[] } | null>(null);
	let playerCard = $state<{ id: number; username: string; alliance_tag: string; alliance_name: string; planets: number; moons: number; created_at: string; last_login: string; vacation_mode: boolean } | null>(null);
	let battleHall = $state<{ id: number; attacker_id: number; attacker_name: string; defender_id: number; defender_name: string; units: number; result: string; created_at: string }[]>([]);
	let battleOrder = $state('units');
	let techtree = $state<{ id: number; name: string; kind: string; cost: { Metal: number; Crystal: number; Deuterium: number }; requirements: Record<string, number>; missing: { ElementID: number; Required: number; Current: number }[]; available: boolean; level: number }[]>([]);
	let acsGroups = $state<{ id: number; name: string; target_galaxy: number; target_system: number; target_position: number; planet_type: number; arrival_at: string; creator_name: string; fleets: number }[]>([]);
	let acsName = $state('');
	let acsGalaxy = $state(1);
	let acsSystem = $state(1);
	let acsPosition = $state(1);
	let acsGroup = $state(0);
	let faq = $state<{ category: string; question: string; answer: string }[]>([]);
	let changelog = $state<{ version: string; date: string; text: string }[]>([]);
	let bans = $state<{ id: number; username: string; banned_at: string }[]>([]);
	let talentData = $state<{
		faction: string; active: boolean; active_until: string | null; cooldown_until: string | null;
		account_level: number; points: number; unlock_level: number; unlocked: boolean;
		talents: { id: string; name: string; description: string; resource_bonus: number; ship_build_bonus: number; teleport: boolean; active_name: string; active_description: string; active_seconds: number; cooldown_seconds: number }[];
	} | null>(null);
	let commanderData = $state<{ active: boolean; until: string | null; cost: number; days: number; darkmatter: number; queue_slots: number; perks: string[] } | null>(null);
	let cosmeticData = $state<{ active: string; darkmatter: number; skins: { id: string; name: string; cost: number }[] } | null>(null);
	let teleportTarget = $state(0);
	let teleportMetal = $state(0);
	let teleportCrystal = $state(0);
	let teleportDeuterium = $state(0);
	let sectorZero = $state<{ status: string; alliance_id: number | null; alliance_name: string | null; resources: number; target_resources: number; siege_ends_at: string | null; winner_alliance_id: number | null; winner_alliance_name: string | null; attacks_repelled: number; ended_at: string | null; unlocked: boolean; era: number } | null>(null);
	let szMetal = $state(1000);
	let szCrystal = $state(1000);
	let szDeuterium = $state(1000);
	let szResult = $state<{ destroyed: boolean; attacker_power: number; defender_power: number } | null>(null);
	let pushPermission = $state<string>(typeof Notification === 'undefined' ? 'unsupported' : Notification.permission);
	let vapidKey = $state('');
	let pushSubs = $state<{ id: number; endpoint: string }[]>([]);
	let pushRegistered = $state(false);

	function urlBase64ToUint8Array(key: string): Uint8Array {
		const pad = '='.repeat((4 - (key.length % 4)) % 4);
		const raw = atob((key + pad).replace(/-/g, '+').replace(/_/g, '/'));
		const out = new Uint8Array(raw.length);
		for (let i = 0; i < raw.length; i++) out[i] = raw.charCodeAt(i);
		return out;
	}
	async function loadPush(): Promise<void> {
		if (typeof Notification === 'undefined') return;
		pushPermission = Notification.permission;
		const info = await api<{ enabled: boolean; public_key: string }>('/api/push/vapid');
		vapidKey = info.enabled ? info.public_key : '';
		pushSubs = await api<{ id: number; endpoint: string }[]>('/api/push/subscriptions');
		pushRegistered = pushSubs.length > 0;
	}
	function pushNotify(title: string, body: string): void {
		if (typeof Notification === 'undefined' || Notification.permission !== 'granted') return;
		navigator.serviceWorker?.ready
			.then((reg) => reg.showNotification(title, { body, icon: '/images/orbital-dock.svg' }))
			.catch(() => {});
	}
	async function enablePush(): Promise<void> {
		await run(async () => {
			if (typeof Notification === 'undefined') {
				error = 'Este navegador no admite notificaciones';
				return;
			}
			pushPermission = await Notification.requestPermission();
			if (pushPermission !== 'granted') {
				error = 'Permiso de notificaciones denegado';
				return;
			}
			if (!vapidKey) await loadPush();
			if (!vapidKey) {
				error = 'El servidor no tiene configurada la clave VAPID';
				return;
			}
			const reg = await navigator.serviceWorker.ready;
			const sub = await reg.pushManager.subscribe({
				userVisibleOnly: true,
				applicationServerKey: urlBase64ToUint8Array(vapidKey) as BufferSource
			});
			const json = sub.toJSON();
			await api('/api/push/subscriptions', {
				method: 'POST',
				body: JSON.stringify({ endpoint: json.endpoint, keys: json.keys })
			});
			await loadPush();
			notice = 'Web Push VAPID activado: recibirás alertas incluso con la pestaña cerrada';
		});
	}
	async function disablePush(): Promise<void> {
		await run(async () => {
			const reg = await navigator.serviceWorker.ready;
			const sub = await reg.pushManager.getSubscription();
			if (sub) await sub.unsubscribe();
			await api('/api/push/subscriptions', { method: 'DELETE' });
			await loadPush();
			notice = 'Web Push desactivado';
		});
	}
	async function testPush(): Promise<void> {
		await run(async () => {
			const res = await api<{ sent: number }>('/api/push/test', { method: 'POST' });
			notice = `Notificación de prueba entregada a ${res.sent} dispositivo(s)`;
		});
	}

	async function loadGalaxy(): Promise<void> {
		galaxyData = await api(`/api/galaxy/${galaxyGalaxy}/${galaxySystem}`);
	}
	async function loadMessages(): Promise<void> {
		messages = await api<Message[]>('/api/messages');
	}
	async function sendMessage(): Promise<void> {
		await run(async () => {
			await api('/api/messages', { method: 'POST', body: JSON.stringify({ to_username: msgTo, subject: msgSubject, body: msgBody }) });
			msgTo = ''; msgSubject = ''; msgBody = '';
			await loadMessages();
			notice = 'Mensaje transmitido';
		});
	}
	async function removeMessage(id: number): Promise<void> {
		await run(async () => { await api(`/api/messages/${id}`, { method: 'DELETE' }); await loadMessages(); });
	}
	async function loadNotes(): Promise<void> {
		notes = await api<Note[]>('/api/notes');
	}
	async function addNote(): Promise<void> {
		await run(async () => {
			await api('/api/notes', { method: 'POST', body: JSON.stringify({ title: noteTitle, body: noteBody }) });
			noteTitle = ''; noteBody = '';
			await loadNotes();
		});
	}
	async function loadStats(): Promise<void> {
		stats = await api<StatRow[]>('/api/statistics');
	}
	async function runSim(): Promise<void> {
		await run(async () => {
			simResult = await api('/api/combat/simulate', {
				method: 'POST',
				body: JSON.stringify({ attacker_ships: JSON.parse(simAttacker), defender_ships: JSON.parse(simDefender), defender_defenses: JSON.parse(simDefenses) })
			});
		});
	}
	async function renamePlanet(): Promise<void> {
		if (!planet || !renameValue.trim()) return;
		await run(async () => {
			await api(`/api/planets/${planet?.id}`, { method: 'PUT', body: JSON.stringify({ name: renameValue.trim() }) });
			await refresh();
			notice = 'Planeta renombrado';
		});
	}

	async function loadOfficiers(): Promise<void> {
		officiersData = await api('/api/officiers');
	}
	async function loadChat(): Promise<void> {
		chatMessages = await api(`/api/chat?channel=${chatChannel}`);
		chatOnline = await api(`/api/chat/online?channel=${chatChannel}`);
		chatInvites = await api('/api/chat/invitations');
		if ((me?.auth_level ?? 0) >= 2) chatBans = await api('/api/chat/bans');
	}
	async function sendChat(): Promise<void> {
		if (!chatText.trim()) return;
		await run(async () => {
			await api('/api/chat', { method: 'POST', body: JSON.stringify({ channel: chatChannel, text: chatText.trim() }) });
			chatText = '';
			await loadChat();
		});
	}
	async function chatBan(id: number): Promise<void> {
		await run(async () => {
			await api('/api/chat/bans', { method: 'POST', body: JSON.stringify({ user_id: id }) });
			chatTargetID = 0;
			await loadChat();
			notice = 'Comandante baneado del chat';
		});
	}
	async function chatUnban(id: number): Promise<void> {
		await run(async () => { await api(`/api/chat/bans/${id}`, { method: 'DELETE' }); await loadChat(); });
	}
	async function chatInvite(): Promise<void> {
		if (!chatTargetID) return;
		await run(async () => {
			await api('/api/chat/invitations', { method: 'POST', body: JSON.stringify({ user_id: chatTargetID, channel: chatTargetChannel }) });
			chatTargetID = 0;
			await loadChat();
			notice = 'Invitación enviada';
		});
	}
	async function chatLeaveChannel(channel: number): Promise<void> {
		await run(async () => { await api(`/api/chat/invitations/${channel}`, { method: 'DELETE' }); await loadChat(); });
	}
	async function loadBuddies(): Promise<void> {
		buddies = await api('/api/buddies');
	}
	async function addBuddy(): Promise<void> {
		const found = searchResult?.players.find((p) => p.username.toLowerCase() === buddyName.trim().toLowerCase());
		if (!found) { error = 'Busca primero al comandante en la pestaña Galaxia'; return; }
		await run(async () => {
			await api('/api/buddies', { method: 'POST', body: JSON.stringify({ user_id: found.id }) });
			buddyName = '';
			await loadBuddies();
			notice = 'Solicitud enviada';
		});
	}
	async function acceptBuddy(id: number): Promise<void> {
		await run(async () => { await api(`/api/buddies/${id}/accept`, { method: 'POST' }); await loadBuddies(); });
	}
	async function removeBuddy(id: number): Promise<void> {
		await run(async () => { await api(`/api/buddies/${id}`, { method: 'DELETE' }); await loadBuddies(); });
	}
	async function loadTickets(): Promise<void> {
		tickets = await api('/api/tickets');
	}
	async function createTicket(): Promise<void> {
		await run(async () => {
			const created = await api<{ id: number }>('/api/tickets', { method: 'POST', body: JSON.stringify({ category: ticketCategory, subject: ticketSubject, message: ticketMessage }) });
			ticketSubject = ''; ticketMessage = '';
			await loadTickets();
			await openTicket(created.id);
		});
	}
	async function openTicket(id: number): Promise<void> {
		ticketDetail = await api(`/api/tickets/${id}`);
	}
	async function answerTicket(): Promise<void> {
		if (!ticketDetail) return;
		await run(async () => {
			await api(`/api/tickets/${ticketDetail!.ticket.id}/answers`, { method: 'POST', body: JSON.stringify({ message: ticketAnswer }) });
			ticketAnswer = '';
			await openTicket(ticketDetail!.ticket.id);
		});
	}
	async function closeTicket(id: number): Promise<void> {
		await run(async () => {
			await api(`/api/tickets/${id}/close`, { method: 'POST' });
			await loadTickets();
			if (ticketDetail?.ticket.id === id) await openTicket(id);
		});
	}
	async function loadRecords(): Promise<void> {
		records = await api('/api/records');
	}
	async function loadAccount(): Promise<void> {
		const a = await api<{ username: string; email: string; lang: string; theme: string; spy_count: number; vacation_mode: boolean }>('/api/settings');
		account = a;
		uiLang = (a.lang as SupportedLang) || 'es';
		accountEmail = a.email;
		accountLang = a.lang;
		accountTheme = a.theme;
		accountSpyCount = a.spy_count;
	}
	async function saveAccount(): Promise<void> {
		await run(async () => {
			await api('/api/settings', { method: 'PUT', body: JSON.stringify({ email: accountEmail, lang: accountLang, theme: accountTheme, spy_count: accountSpyCount }) });
			await loadAccount();
			notice = 'Preferencias guardadas';
		});
	}
	async function changePassword(): Promise<void> {
		await run(async () => {
			await api('/api/settings/password', { method: 'POST', body: JSON.stringify({ current_password: currentPassword, new_password: newPassword }) });
			currentPassword = ''; newPassword = '';
			notice = 'Contraseña actualizada';
		});
	}
	async function trade(): Promise<void> {
		if (!planet) return;
		await run(async () => {
			await api(`/api/planets/${planet!.id}/trader`, { method: 'POST', body: JSON.stringify({ from: traderFrom, to: traderTo, amount: traderAmount }) });
			await refresh();
			notice = 'Intercambio completado';
		});
	}
	async function sellUnits(): Promise<void> {
		if (!planet) return;
		await run(async () => {
			await api(`/api/planets/${planet!.id}/dealer`, { method: 'POST', body: JSON.stringify({ element_id: dealerElement, count: dealerCount }) });
			await refresh();
			notice = 'Unidades vendidas';
		});
	}
	async function search(): Promise<void> {
		if (searchQuery.trim().length < 2) return;
		await run(async () => { searchResult = await api(`/api/search?q=${encodeURIComponent(searchQuery.trim())}`); });
	}
	async function loadPlayerCard(id: number): Promise<void> {
		await run(async () => { playerCard = await api(`/api/players/${id}`); });
	}
	async function loadBattleHall(): Promise<void> {
		battleHall = await api(`/api/battlehall?order=${battleOrder}`);
	}
	async function loadTechtree(): Promise<void> {
		techtree = await api('/api/techtree');
	}
	async function loadACS(): Promise<void> {
		acsGroups = await api('/api/acs');
	}
	async function createACS(): Promise<void> {
		await run(async () => {
			await api('/api/acs', { method: 'POST', body: JSON.stringify({ name: acsName || 'ACS', target_galaxy: acsGalaxy, target_system: acsSystem, target_position: acsPosition }) });
			acsName = '';
			await loadACS();
			notice = 'Grupo ACS creado';
		});
	}
	async function loadFaq(): Promise<void> {
		faq = await api('/api/questions');
	}
	async function loadChangelog(): Promise<void> {
		changelog = await api('/api/changelog');
	}
	async function loadBans(): Promise<void> {
		bans = await api('/api/bans');
	}
	async function hireOfficier(id: number): Promise<void> {
		await run(async () => {
			await api('/api/officiers', { method: 'POST', body: JSON.stringify({ element_id: id }) });
			await loadOfficiers();
			notice = 'Oficial contratado';
		});
	}
	async function loadTalents(): Promise<void> {
		await run(async () => {
			talentData = await api('/api/talents');
			commanderData = await api('/api/commander');
			cosmeticData = await api('/api/cosmetics');
		});
	}
	async function chooseTalent(faction: string): Promise<void> {
		await run(async () => {
			await api('/api/talents/faction', { method: 'POST', body: JSON.stringify({ faction }) });
			await loadTalents();
			notice = 'Facción elegida';
		});
	}
	async function activateTalent(): Promise<void> {
		await run(async () => {
			await api('/api/talents/activate', { method: 'POST' });
			await loadTalents();
			notice = 'Habilidad de facción activada';
		});
	}
	async function buyCommander(): Promise<void> {
		await run(async () => {
			await api('/api/commander', { method: 'POST' });
			await loadTalents();
			notice = 'Cuenta Commander activada';
		});
	}
	async function chooseSkin(skin: string): Promise<void> {
		await run(async () => {
			await api('/api/cosmetics', { method: 'POST', body: JSON.stringify({ skin }) });
			await loadTalents();
			notice = 'Cosmético aplicado';
		});
	}
	async function teleportResources(): Promise<void> {
		if (!planet || !teleportTarget) return;
		await run(async () => {
			await api(`/api/planets/${planet!.id}/teleport`, {
				method: 'POST',
				body: JSON.stringify({ target_planet_id: teleportTarget, metal: teleportMetal, crystal: teleportCrystal, deuterium: teleportDeuterium })
			});
			teleportMetal = 0; teleportCrystal = 0; teleportDeuterium = 0;
			await refresh();
			notice = 'Recursos teletransportados';
		});
	}
	async function loadSectorZero(): Promise<void> {
		await run(async () => {
			sectorZero = await api('/api/sector-zero');
			szResult = null;
		});
	}
	async function donateSectorZero(): Promise<void> {
		await run(async () => {
			sectorZero = await api('/api/sector-zero/donate', {
				method: 'POST',
				body: JSON.stringify({ metal: szMetal, crystal: szCrystal, deuterium: szDeuterium })
			});
			await refresh();
			notice = 'Donación entregada al Sector Cero';
		});
	}
	async function attackSectorZero(): Promise<void> {
		await run(async () => {
			szResult = await api('/api/sector-zero/attack', { method: 'POST' });
			sectorZero = await api('/api/sector-zero');
			notice = szResult?.destroyed ? 'Antena Hiperespacial destruida' : 'Ataque repelido';
		});
	}

	let socket: WebSocket | undefined;
	function connect(): void {
		socket = new WebSocket(wsUrl());
		socket.onopen = () => (connected = true);
		socket.onclose = () => (connected = false);
		socket.onerror = () => (connected = false);
		socket.onmessage = (event) => {
			const message = JSON.parse(event.data);
			if (!planet) return;
			if (message.type === 'resource_update' && message.payload.planet_id === planet.id) {
				planet = {
					...planet,
					metal: message.payload.metal, crystal: message.payload.crystal, deuterium: message.payload.deuterium,
					energy: message.payload.energy, energy_used: message.payload.energy_used,
					metal_perhour: message.payload.metal_perhour, crystal_perhour: message.payload.crystal_perhour,
					deuterium_perhour: message.payload.deuterium_perhour,
					metal_max: message.payload.metal_max, crystal_max: message.payload.crystal_max,
					deuterium_max: message.payload.deuterium_max
				};
			}
			if (message.type === 'incoming_attack') {
				playAlertSound();
				const p = message.payload;
				const body = `Flota enemiga en camino a ${coords(p.galaxy, p.system, p.position)} · impacto en ${countdown(p.arrival_at, now)}`;
				notice = body;
				pushNotify('¡Alerta roja: ataque inminente!', body);
			}
			if (['building_complete', 'shipyard_complete', 'fleet_arrived', 'fleet_returned', 'attack_resolved', 'spy_report', 'colonization_result', 'colonization_failed', 'deployment_result', 'deployment_failed', 'recycle_result', 'expedition_result'].includes(message.type)) {
				if (message.type === 'attack_resolved' || message.type === 'building_complete' || message.type === 'shipyard_complete') playAlertSound();
				refresh().catch(() => {});
				loadFleets().catch(() => {});
				loadReports().catch(() => {});
				api<PveTarget[]>('/api/pve/targets').then((targets) => (pveTargets = targets)).catch(() => {});
			}
		};
	}
</script>

<svelte:head><title>Consola · 2MOONS Second Genesis</title></svelte:head>

<div class="shell">
	<header class="topbar panel">
		<div class="brand row">
			<button class="menu-toggle" aria-label="Abrir menú" onclick={() => (menuOpen = !menuOpen)}>☰</button>
			<a href="/game" class="logo">2MOONS <span>SECOND GENESIS</span></a>
			{#if planet}
				<div class="planet-picker row">
					<img src={planetThumbImage(planet.is_moon, planet.position, planet.id)} alt="" class="thumb" />
					<select
						aria-label="Seleccionar planeta o luna"
						bind:value={activePlanetID}
						onchange={() => activePlanetID && run(() => selectPlanet(activePlanetID))}
					>
						{#each planets as p (p.id)}
							<option value={p.id}>{p.is_moon ? 'Luna' : 'Planeta'} {p.name} {coords(p.galaxy, p.system, p.position)}</option>
						{/each}
					</select>
				</div>
			{/if}
		</div>
		<div class="row">
			<span class="badge">Aleaciones: {num(me?.alloys)}</span>
			{#if era?.enabled}<span class="badge">Era {era.era}: {era.name} · Día {era.day}</span>{/if}
			{#if me?.commander_active}<span class="badge warn">Commander</span>{/if}
			{#if me?.medals?.length}<span class="badge live" title={me.medals.join(', ')}>Medallas: {me.medals.length}</span>{/if}
			{#if (me?.auth_level ?? 0) >= 2}
				<a class="btn secondary" href="/admin">Admin</a>
			{/if}
			<a class="btn secondary" href="/alliance">Alianza</a>
			<button class="secondary" onclick={logout}>Salir</button>
		</div>
	</header>

	{#if planet}
		<ResourceHud {planet} {connected} />

		{#if error}
			<p class="error-box" role="alert">{error}</p>
		{/if}
		{#if notice}
			<p class="notice" role="status">{notice}</p>
		{/if}

		<div class="game-body">
			{#if menuOpen}
				<button class="menu-backdrop" aria-label="Cerrar menú" onclick={() => (menuOpen = false)}></button>
			{/if}
			<aside class="sidebar panel" class:open={menuOpen} aria-label="Navegación del juego">
				<div class="sidebar-head" style:background-image="url('/images/menu/menu-top.png')">
					<span>COMANDO ORBITAL</span>
				</div>
				{#each menuGroups as group (group.id)}
					<div class="menu-group">
						<div class="menu-cat" style:background-image={`url('/images/menu/${group.icon}')`}>
							<span>{group.title}</span>
						</div>
						{#each group.items as item (item.id)}
							{#if moduleEnabled(item.module)}
							<button
								type="button"
								class="menu-item"
								class:active={tab === item.id}
								aria-current={tab === item.id ? 'page' : undefined}
								onclick={() => selectTab(item.id)}
							>
								<img src={`/images/ui/${item.id}.svg`} alt="" />
								<span>{t(uiLang, MENU_LABEL_KEYS[item.id] ?? '', item.label)}</span>
							</button>
							{/if}
						{/each}
					</div>
				{/each}
				<div class="menu-links">
					<a href="/alliance" class="menu-item"><img src="/images/ui/battlehall.svg" alt="" /><span>Alianza</span></a>
					<a href="/board" target="_blank" rel="noopener" class="menu-item"><img src="/images/ui/chat.svg" alt="" /><span>Foro</span></a>
					{#if (me?.auth_level ?? 0) >= 2}
						<a href="/admin" class="menu-item admin-link"><img src="/images/ui/settings.svg" alt="" /><span>Administración</span></a>
					{/if}
					<button class="menu-item" onclick={logout}><img src="/images/ui/settings.svg" alt="" /><span>Salir</span></button>
				</div>
				<img class="sidebar-foot" src="/images/menu/menu-foot.png" alt="" />
			</aside>
			<main class="game-main">

		{#if tab === 'overview'}
			<div class="stack">
				<div class="module-banner">
					<div>
						<p class="eyebrow">COMANDO ORBITAL · {me?.username}</p>
						<h1>{planet.name}</h1>
						<p class="muted mono">{coords(planet.galaxy, planet.system, planet.position)} · {planet.is_moon ? 'Luna' : 'Planeta'}</p>
					</div>
				</div>

				<div class="grid two-col">
					<section class="panel planet-card">
						<div class="panel-head"><h2>Telemetría del mundo</h2></div>
						<div class="planet-visual">
							<img src={planetImage(planet.is_moon, planet.position, planet.id)} alt={`Imagen de ${planet.name}`} class="planet-art" />
						</div>
						<dl class="stats">
							<div><dt>Diámetro</dt><dd class="mono">{num(planet.diameter)} km</dd></div>
							<div><dt>Campos</dt><dd class="mono">{planet.field_current} / {planet.field_max}</dd></div>
							<div><dt>Temperatura</dt><dd class="mono">{planet.temp_min}° a {planet.temp_max}°</dd></div>
							<div><dt>Energía</dt><dd class="mono">{num(planet.energy - planet.energy_used)} / {num(planet.energy)}</dd></div>
						</dl>
						<form class="row" style="margin-top: 1rem;" onsubmit={(e) => { e.preventDefault(); renamePlanet(); }}>
							<input bind:value={renameValue} aria-label="Nombre del planeta" placeholder="Nombre del planeta" style="flex: 1;" />
							<button type="submit" class="secondary" disabled={busy}>Renombrar</button>
						</form>
					</section>

					<div class="stack">
						<section class="panel">
							<div class="panel-head"><h2>Colas activas</h2><span class="badge">Worker en vivo</span></div>
							{#if queue.length === 0 && hangarQueue.length === 0}
								<p class="muted">Sin construcciones en curso.</p>
							{:else}
								<ul class="timers">
									{#each queue as item}
										<li><span>{elementByID(item.element_id)?.name ?? `Elemento ${item.element_id}`} → Nv. {item.level}</span><span class="mono">{countdown(item.due_at, now)}</span></li>
									{/each}
									{#each hangarQueue as item}
										<li><span>{elementByID(item.element_id)?.name ?? `Unidad ${item.element_id}`} × {item.count}</span><span class="mono">{countdown(item.due_at, now)}</span></li>
									{/each}
								</ul>
							{/if}
						</section>

						<section class="panel">
							<div class="panel-head"><h2>Flotas en vuelo</h2><span class="badge">{fleets.length} activas</span></div>
							{#if fleets.length === 0}
								<p class="muted">Ninguna flota en movimiento.</p>
							{:else}
								<ul class="timers">
									{#each fleets as f (f.id)}
										<li>
											<span>#{f.id} · misión {f.mission} → {coords(f.target_galaxy, f.target_system, f.target_position)}</span>
											<span class="mono">{f.status === 'returning' ? 'regreso' : countdown(f.arrival_at, now)}</span>
										</li>
									{/each}
								</ul>
							{/if}
						</section>

						<section class="panel">
							<div class="panel-head"><h2>Frente Fronterizo</h2><span class="badge warn">PVE</span></div>
							{#each pveTargets.slice(0, 3) as target (target.planet_id)}
								<div class="row pve-row">
									<span>{target.name} · Nivel {target.difficulty} · {coords(target.galaxy, target.system, target.position)}</span>
									<button class="secondary" onclick={() => {
										targetGalaxy = target.galaxy; targetSystem = target.system; targetPosition = target.position;
										mission = 1; tab = 'fleet';
									}}>Atacar</button>
								</div>
							{/each}
						</section>
					</div>
				</div>
			</div>

		{:else if tab === 'buildings'}
			<div class="stack">
				<ModuleList title="Edificios" elements={buildingElements} levelOf={buildingLevel} {planet} actionLabel="Construir" {busy} onAction={build} availability={availabilityFor('building')} />
				{#if queue.length}
					<section class="panel">
						<div class="panel-head"><h2>Cola de construcción</h2></div>
						<ul class="timers">
							{#each queue as item}<li><span>Nv. {item.level}</span><span class="mono">{countdown(item.due_at, now)}</span></li>{/each}
						</ul>
					</section>
				{/if}
			</div>

		{:else if tab === 'research'}
			<ModuleList title="Investigación" elements={researchElements} levelOf={researchLevel} {planet} actionLabel="Investigar" {busy} onAction={research} availability={availabilityFor('research')} />

		{:else if tab === 'shipyard'}
			<div class="stack">
				<section class="panel">
					<div class="panel-head"><h2>Producción de unidades</h2><span class="badge">Astillero Nv. {planet.hangar}</span></div>
					<form class="row" onsubmit={(e) => { e.preventDefault(); shipyardBuild(elementByID(shipyardElement) ?? elementsOf('ship')[0], shipyardCount); }}>
						<label>Unidad<select bind:value={shipyardElement}>
							{#each [...elementsOf('ship'), ...elementsOf('defense')] as elem (elem.id)}<option value={elem.id}>{elem.name}</option>{/each}
						</select></label>
						<img class="preview-icon" src={elementImage(shipyardElement)} alt="" />
						<label>Cantidad<input type="number" min="1" max="1000" bind:value={shipyardCount} style="width: 6rem;" /></label>
						<button type="submit" disabled={busy}>Construir</button>
					</form>
					{#if hangarQueue.length}
						<ul class="timers" style="margin-top: 1rem;">
							{#each hangarQueue as item}
								<li><span>{elementByID(item.element_id)?.name ?? item.element_id} × {item.count}</span><span class="mono">{countdown(item.due_at, now)}</span></li>
							{/each}
						</ul>
					{/if}
				</section>
				<div class="grid two-col">
					<ModuleList title="Naves" elements={elementsOf('ship')} levelOf={unitCount} {planet} actionLabel="Construir" {busy} onAction={(e: ElementSpec) => shipyardBuild(e, 1)} availability={availabilityFor('ship')} />
					<ModuleList title="Defensas" elements={elementsOf('defense')} levelOf={unitCount} {planet} actionLabel="Construir" {busy} onAction={(e: ElementSpec) => shipyardBuild(e, 1)} availability={availabilityFor('defense')} />
				</div>
			</div>

		{:else if tab === 'fleet'}
			<div class="stack">
				<section class="panel">
					<div class="panel-head"><h2>Despliegue de flota</h2><span class="badge">{fleets.length} en vuelo</span></div>
					<form class="form-grid" onsubmit={(e) => { e.preventDefault(); sendFleet(); }}>
						<label>Misión<select bind:value={mission}>
							<option value={3}>Transporte</option><option value={4}>Desplegar</option>
							<option value={5}>Estacionar</option><option value={1}>Ataque</option>
							<option value={2}>Ataque ACS</option>
							<option value={6}>Espionaje</option><option value={7}>Colonizar</option>
							<option value={8}>Reciclar</option><option value={15}>Expedición</option>
							<option value={10}>Misil interplanetario</option><option value={9}>Destruir luna</option>
							<option value={11}>Buscador de materia oscura</option>
						</select></label>
						{#if mission === 2}
							<label>Grupo ACS<select bind:value={acsGroup}>
								<option value={0}>Selecciona un grupo…</option>
								{#each acsGroups as g (g.id)}<option value={g.id}>{g.name} → {coords(g.target_galaxy, g.target_system, g.target_position)}</option>{/each}
							</select></label>
						{/if}
						<label>Nave<select bind:value={fleetShipID}>
							{#each elementsOf('ship') as e (e.id)}<option value={e.id}>{e.name} ({ships[String(e.id)] ?? 0})</option>{/each}
							<option value={503}>Misil interplanetario</option>
						</select></label>
						<img class="preview-icon" src={elementImage(fleetShipID)} alt="" />
						<label>Cantidad<input type="number" min="1" bind:value={shipCount} /></label>
						<label>Galaxia<input type="number" min="1" max="9" bind:value={targetGalaxy} /></label>
						<label>Sistema<input type="number" min="1" max="400" bind:value={targetSystem} /></label>
						<label>Posición<input type="number" min="1" max="15" bind:value={targetPosition} /></label>
						<label>Metal<input type="number" min="0" bind:value={cargoMetal} /></label>
						<label>Cristal<input type="number" min="0" bind:value={cargoCrystal} /></label>
						<label>Deuterio<input type="number" min="0" bind:value={cargoDeuterium} /></label>
						<label>Velocidad (%)<input type="number" min="1" max="10" bind:value={speed} /></label>
						<button type="submit" disabled={busy}>Enviar flota</button>
					</form>
				</section>

				<section class="panel">
					<div class="panel-head"><h2>Flotas activas</h2></div>
					{#if fleets.length === 0}<p class="muted">Sin movimientos.</p>
					{:else}
						<ul class="timers">
							{#each fleets as f (f.id)}
								<li>
									<span>#{f.id} · {f.status} · misión {f.mission} → {coords(f.target_galaxy, f.target_system, f.target_position)} · {Object.entries(f.ships).map(([id, n]) => `${n}× ${shipNames[Number(id)] ?? id}`).join(', ')}</span>
									<span class="mono">{countdown(f.return_at ?? f.arrival_at, now)}</span>
								</li>
							{/each}
						</ul>
					{/if}
				</section>

				{#if planet.is_moon}
					<div class="grid two-col">
						{#if planet.phalanx > 0}
							<section class="panel">
								<div class="panel-head"><h2>Falange Nv. {planet.phalanx}</h2><span class="badge warn">5.000 D</span></div>
								<form class="row" onsubmit={(e) => { e.preventDefault(); scanPhalanx(); }}>
									<input type="number" min="1" max="9" bind:value={phalanxGalaxy} aria-label="Galaxia destino" />
									<input type="number" min="1" max="400" bind:value={phalanxSystem} aria-label="Sistema destino" />
									<input type="number" min="1" max="15" bind:value={phalanxPosition} aria-label="Posición destino" />
									<button type="submit">Escanear</button>
								</form>
								{#if phalanxResult}
									<p class="muted" style="margin-top: 0.75rem;">{phalanxResult.fleets.length} flotas detectadas en {coords(phalanxResult.galaxy, phalanxResult.system, 0)}</p>
									<ul class="timers">
										{#each phalanxResult.fleets as f (f.id)}
											<li><span>#{f.id} · misión {f.mission} · usuario {f.user_id}</span><span class="mono">{countdown(f.arrival_at, now)}</span></li>
										{/each}
									</ul>
								{/if}
							</section>
						{/if}
						{#if planet.jump_gate > 0}
							<section class="panel">
								<div class="panel-head"><h2>Puerta de salto</h2></div>
								<form class="row" onsubmit={(e) => { e.preventDefault(); jumpShips(); }}>
									<select bind:value={jumpTargetID} aria-label="Luna destino">
										<option value={0}>Luna destino…</option>
										{#each planets.filter((p) => p.is_moon && p.id !== planet?.id) as p (p.id)}
											<option value={p.id}>{p.name} {coords(p.galaxy, p.system, p.position)}</option>
										{/each}
									</select>
									<select bind:value={jumpShipID} aria-label="Nave a transferir">
										{#each Object.entries(ships) as [id, count]}<option value={Number(id)}>{shipNames[Number(id)] ?? id} ({count})</option>{/each}
									</select>
									<input type="number" min="1" bind:value={jumpCount} style="width: 5rem;" aria-label="Cantidad" />
									<button type="submit">Saltar</button>
								</form>
							</section>
						{/if}
					</div>
				{/if}
			</div>

		{:else if tab === 'colonies'}
			<div class="stack">
				<section class="panel">
					<div class="panel-head"><h2>Tus mundos</h2><span class="badge">{planets.length} colonias</span></div>
					<div class="colony-grid">
						{#each planets as p (p.id)}
							<button class="colony" class:selected={p.id === activePlanetID} onclick={() => run(() => selectPlanet(p.id))}>
								<img src={planetThumbImage(p.is_moon, p.position, p.id)} alt="" />
								<span>{p.name}</span>
								<span class="muted mono">{coords(p.galaxy, p.system, p.position)}</span>
							</button>
						{/each}
					</div>
				</section>
				<section class="panel">
					<div class="panel-head"><h2>El Frente Fronterizo</h2><span class="badge warn">Renegados · {pveTargets.length} objetivos</span></div>
					<ul class="timers">
						{#each pveTargets as target (target.planet_id)}
							<li>
								<span>{target.name} · dificultad {target.difficulty} · {coords(target.galaxy, target.system, target.position)} {#if target.respawn_at}<span class="muted">(respawn {countdown(target.respawn_at, now)})</span>{/if}</span>
								{#if !target.respawn_at}
									<button class="secondary" onclick={() => {
										targetGalaxy = target.galaxy; targetSystem = target.system; targetPosition = target.position;
										mission = 1; tab = 'fleet';
									}}>Fijar ataque</button>
								{/if}
							</li>
						{/each}
					</ul>
				</section>
			</div>

		{:else if tab === 'officiers'}
			<section class="panel">
				<div class="panel-head">
					<h2>Oficiales de mando</h2>
					<span class="badge warn">Materia oscura: {num(officiersData?.darkmatter)}</span>
				</div>
				{#if !officiersData}
					<p class="muted">Cargando oficiales…</p>
				{:else}
					<div class="colony-grid">
						{#each officiersData.officiers as o (o.id)}
							<div class="officier">
								<img class="officier-icon" src={elementImage(o.id)} alt="" loading="lazy" />
								<h3>{o.name}</h3>
								<p class="badge mono">Nivel {o.level} / {o.max_level}</p>
								{#if o.level < o.max_level}
									<button class="secondary" disabled={busy || (officiersData?.darkmatter ?? 0) < o.cost_dm} onclick={() => hireOfficier(o.id)}>
										Contratar · {num(o.cost_dm)} DM
									</button>
								{:else}
									<span class="badge live">Máximo</span>
								{/if}
							</div>
						{/each}
					</div>
				{/if}
			</section>

		{:else if tab === 'talents'}
			<div class="grid two-col">
				<section class="panel">
					<div class="panel-head">
						<h2>Talentos de cuenta</h2>
						<span class="badge">Nivel {talentData?.account_level ?? 1}</span>
					</div>
					{#if !talentData}
						<p class="muted">Cargando talentos…</p>
					{:else}
						<p class="muted">Puntos: {num(talentData.points)} · Facción desbloqueada en nivel {talentData.unlock_level}.</p>
						{#if !talentData.unlocked}
							<p class="muted">Alcanza el nivel {talentData.unlock_level} para elegir una facción.</p>
						{/if}
						{#if talentData.faction}
							<p class="badge live">Facción: {talentData.talents.find((t) => t.id === talentData?.faction)?.name ?? talentData.faction}</p>
						{/if}
						<div class="colony-grid">
							{#each talentData.talents as t (t.id)}
								<div class="officier">
									<h3>{t.name}</h3>
									<p class="muted">{t.description}</p>
									{#if talentData.faction === t.id}
										<span class="badge live">Elegida</span>
										{#if t.active_seconds > 0}
											<p class="muted">{t.active_name}: {t.active_description}</p>
											{#if talentData.active && talentData.active_until}
												<span class="badge live">Activa · {countdown(talentData.active_until, now)}</span>
											{:else if talentData.cooldown_until && new Date(talentData.cooldown_until).getTime() > now}
												<span class="badge warn">Recarga · {countdown(talentData.cooldown_until, now)}</span>
											{:else}
												<button class="secondary" disabled={busy} onclick={activateTalent}>Activar habilidad</button>
											{/if}
										{/if}
									{:else if !talentData.faction && talentData.unlocked}
										<button class="secondary" disabled={busy} onclick={() => chooseTalent(t.id)}>Elegir facción</button>
									{/if}
								</div>
							{/each}
						</div>
					{/if}
				</section>
				<div class="stack">
					<section class="panel">
						<div class="panel-head">
							<h2>Cuenta Commander</h2>
							{#if commanderData?.active}<span class="badge live">Activa</span>{:else}<span class="badge">Inactiva</span>{/if}
						</div>
						{#if commanderData}
							<p class="muted">Materia oscura: {num(commanderData.darkmatter)} DM · Cola de construcción: {commanderData.queue_slots} huecos.</p>
							{#if commanderData.active && commanderData.until}
								<p class="badge live">Hasta {new Date(commanderData.until).toLocaleString('es-ES')}</p>
							{/if}
							<ul class="muted">
								{#each commanderData.perks as perk}<li>{perk}</li>{/each}
							</ul>
							<button class="secondary" disabled={busy || commanderData.darkmatter < commanderData.cost} onclick={buyCommander}>
								{commanderData.active ? 'Renovar' : 'Activar'} · {num(commanderData.cost)} DM / {commanderData.days} días
							</button>
						{/if}
					</section>
					<section class="panel">
						<div class="panel-head">
							<h2>Cosméticos de planeta</h2>
							{#if cosmeticData}<span class="badge warn">{num(cosmeticData.darkmatter)} DM</span>{/if}
						</div>
						{#if cosmeticData}
							<div class="row" style="flex-wrap: wrap;">
								{#each cosmeticData.skins as s (s.id)}
									<button class:secondary={cosmeticData.active !== s.id} disabled={busy || cosmeticData.active === s.id} onclick={() => chooseSkin(s.id)}>
										{s.name}{#if s.cost > 0} · {num(s.cost)} DM{/if}
									</button>
								{/each}
							</div>
						{:else}
							<p class="muted">Cargando cosméticos…</p>
						{/if}
					</section>
					{#if talentData?.faction === 'mercante'}
						<section class="panel">
							<div class="panel-head"><h2>Teletransporte mercante</h2><span class="badge">Comisión 5%</span></div>
							<form class="stack" onsubmit={(e) => { e.preventDefault(); teleportResources(); }}>
								<label>Planeta destino
									<select bind:value={teleportTarget} required>
										<option value={0}>Selecciona…</option>
										{#each planets.filter((p) => p.id !== planet?.id) as p (p.id)}
											<option value={p.id}>{p.name} {coords(p.galaxy, p.system, p.position)}</option>
										{/each}
									</select>
								</label>
								<div class="form-grid">
									<label>Metal<input type="number" min="0" bind:value={teleportMetal} /></label>
									<label>Cristal<input type="number" min="0" bind:value={teleportCrystal} /></label>
									<label>Deuterio<input type="number" min="0" bind:value={teleportDeuterium} /></label>
								</div>
								<button type="submit" disabled={busy || teleportTarget === 0}>Teletransportar</button>
							</form>
						</section>
					{/if}
				</div>
			</div>

		{:else if tab === 'sectorzero'}
			<section class="panel">
				<div class="panel-head">
					<h2>Sector Cero · Antena Hiperespacial</h2>
					{#if sectorZero}
						<span class="badge" class:warn={!sectorZero.unlocked}>
							{sectorZero.unlocked ? sectorZero.status : `Bloqueado · Era ${sectorZero.era}`}
						</span>
					{/if}
				</div>
				{#if !sectorZero}
					<p class="muted">Cargando Sector Cero…</p>
				{:else if !sectorZero.unlocked}
					<p class="muted">El Sector Cero se desbloquea en la Era 3 (Supremacía).</p>
				{:else}
					<p class="muted">
						Alianza constructora: {sectorZero.alliance_name ?? 'ninguna'} ·
						Recursos: {compact(sectorZero.resources)} / {compact(sectorZero.target_resources)} ·
						Ataques repelidos: {sectorZero.attacks_repelled}.
					</p>
					{#if sectorZero.status === 'building'}
						<form class="stack" onsubmit={(e) => { e.preventDefault(); donateSectorZero(); }}>
							<div class="form-grid">
								<label>Metal<input type="number" min="0" bind:value={szMetal} /></label>
								<label>Cristal<input type="number" min="0" bind:value={szCrystal} /></label>
								<label>Deuterio<input type="number" min="0" bind:value={szDeuterium} /></label>
							</div>
							<div class="row">
								<button type="submit" disabled={busy || !me?.alliance_id}>Donar a la Antena</button>
								{#if !me?.alliance_id}<span class="muted">Debes pertenecer a una alianza.</span>{/if}
							</div>
						</form>
					{:else if sectorZero.status === 'siege'}
						<p class="badge warn">
							Asedio activo{#if sectorZero.siege_ends_at} · termina en {countdown(sectorZero.siege_ends_at, now)}{/if}
						</p>
						<button type="button" disabled={busy || !me?.alliance_id} onclick={attackSectorZero}>Atacar la Antena Hiperespacial</button>
						{#if szResult}
							<p class="muted">
								Poder atacante: {compact(szResult.attacker_power)} · Poder defensor: {compact(szResult.defender_power)} ·
								{szResult.destroyed ? 'Antena destruida' : 'Ataque repelido'}.
							</p>
						{/if}
					{:else if sectorZero.status === 'victory'}
						<p class="badge live">Victoria de temporada: {sectorZero.winner_alliance_name ?? '—'}</p>
						<p class="muted">La temporada se reinicia automáticamente 7 días después de la victoria.</p>
					{/if}
				{/if}
			</section>

		{:else if tab === 'galaxy'}
			<section class="panel">
				<div class="panel-head"><h2>Cartografía galactónica</h2><span class="badge">15 posiciones</span></div>
				<form class="row" style="margin-bottom: 1rem;" onsubmit={(e) => { e.preventDefault(); loadGalaxy(); }}>
					<label>Galaxia<input type="number" min="1" max="9" bind:value={galaxyGalaxy} /></label>
					<label>Sistema<input type="number" min="1" max="400" bind:value={galaxySystem} /></label>
					<button type="submit">Explorar {coords(galaxyGalaxy, galaxySystem, 0)}</button>
				</form>
				{#if galaxyData}
					<div style="overflow-x: auto;">
						<table class="data-table">
							<thead><tr><th>Pos.</th><th>Planeta</th><th>Luna</th><th>Comandante</th><th>Alianza</th><th>Escombros</th><th></th></tr></thead>
							<tbody>
								{#each galaxyData.positions as row (row.position)}
									<tr class:empty={!row.planet_id}>
										<td class="mono">{row.position}</td>
										<td>{row.planet_name || '—'} {#if row.is_pve}<span class="badge warn">PVE</span>{/if}</td>
										<td class="muted">{row.moon_name || ''}</td>
										<td>{row.username || '—'}</td>
										<td>{row.alliance_tag ? `[${row.alliance_tag}]` : ''}</td>
										<td class="mono muted">{compact(row.debris_metal)} M / {compact(row.debris_crystal)} C</td>
										<td><button class="secondary" onclick={() => {
											targetGalaxy = galaxyData?.galaxy ?? 1;
											targetSystem = galaxyData?.system ?? 1;
											targetPosition = row.position;
											mission = row.is_pve || row.user_id !== me?.id ? 1 : 3;
											tab = 'fleet';
										}}>Fijar</button></td>
									</tr>
								{/each}
							</tbody>
						</table>
					</div>
				{/if}
			</section>

		{:else if tab === 'messages'}
			<div class="grid two-col">
				<section class="panel">
					<div class="panel-head"><h2>Transmitir mensaje</h2></div>
					<form class="stack" onsubmit={(e) => { e.preventDefault(); sendMessage(); }}>
						<label>Destinatario<input bind:value={msgTo} placeholder="Nombre de comandante" required /></label>
						<label>Asunto<input bind:value={msgSubject} placeholder="Asunto" maxlength="100" required /></label>
						<label>Mensaje<textarea bind:value={msgBody} rows="4" maxlength="4000" required></textarea></label>
						<button type="submit" disabled={busy}>Enviar</button>
					</form>
				</section>
				<section class="panel">
					<div class="panel-head"><h2>Bandeja de entrada</h2><span class="badge">{messages.length}</span></div>
					{#if messages.length === 0}<p class="muted">No tienes mensajes.</p>
					{:else}
						{#each messages as m (m.id)}
							<details class="report">
								<summary>{m.subject} · de {m.sender} · {new Date(m.created_at).toLocaleString('es-ES')}</summary>
								<p>{@html bbcodeToHtml(m.body)}</p>
								<button class="secondary" onclick={() => removeMessage(m.id)}>Eliminar</button>
							</details>
						{/each}
					{/if}
				</section>
			</div>

		{:else if tab === 'notes'}
			<div class="grid two-col">
				<section class="panel">
					<div class="panel-head"><h2>Nueva nota</h2></div>
					<form class="stack" onsubmit={(e) => { e.preventDefault(); addNote(); }}>
						<label>Título<input bind:value={noteTitle} maxlength="100" required /></label>
						<label>Contenido<textarea bind:value={noteBody} rows="5" maxlength="4000"></textarea></label>
						<button type="submit" disabled={busy}>Guardar nota</button>
					</form>
				</section>
				<section class="panel">
					<div class="panel-head"><h2>Bloc de notas</h2><span class="badge">{notes.length}</span></div>
					{#if notes.length === 0}<p class="muted">Sin notas.</p>
					{:else}
						{#each notes as n (n.id)}
							<details class="report"><summary>{n.title}</summary><p>{@html bbcodeToHtml(n.body)}</p></details>
						{/each}
					{/if}
				</section>
			</div>

		{:else if tab === 'statistics'}
			<section class="panel">
				<div class="panel-head"><h2>Ranking de comandantes</h2><span class="badge">Puntos por imperio</span></div>
				<div style="overflow-x: auto;">
					<table class="data-table">
						<thead><tr><th>#</th><th>Comandante</th><th>Alianza</th><th>Mundos</th><th>Edificios</th><th>Tecnologías</th><th>Puntos</th></tr></thead>
						<tbody>
							{#each stats as s (s.user_id)}
								<tr><td class="mono muted">{s.rank}</td><td>{s.username}</td><td>{s.alliance_tag ? `[${s.alliance_tag}]` : ''}</td><td class="mono">{s.planets}</td><td class="mono">{s.building_levels}</td><td class="mono">{s.tech_levels}</td><td class="mono" style="color: var(--amber);">{num(s.points)}</td></tr>
							{/each}
						</tbody>
					</table>
				</div>
			</section>

		{:else if tab === 'simulator'}
			<div class="grid two-col">
				<section class="panel stack">
					<div class="panel-head"><h2>Simulador de batalla</h2><span class="badge">Sin coste</span></div>
					<label>Flota atacante (JSON)<textarea bind:value={simAttacker} rows="3" class="mono"></textarea></label>
					<label>Flota defensora (JSON)<textarea bind:value={simDefender} rows="3" class="mono"></textarea></label>
					<label>Defensas (JSON)<textarea bind:value={simDefenses} rows="2" class="mono"></textarea></label>
					<button type="submit" onclick={runSim} disabled={busy}>Simular</button>
				</section>
				<section class="panel">
					<div class="panel-head"><h2>Resultado</h2></div>
					{#if !simResult}<p class="muted">Introduce las flotas y pulsa Simular.</p>
					{:else}
						<p>Ganador: <strong>{simResult.winner === 'attacker' ? 'Atacante' : simResult.winner === 'defender' ? 'Defensor' : 'Empate'}</strong> · rondas: {simResult.rounds}</p>
						<h3 style="margin-top: 1rem;">Escombros</h3>
						<p class="mono">Metal: {num(simResult.debris.metal)} · Cristal: {num(simResult.debris.crystal)}</p>
						<h3 style="margin-top: 1rem;">Supervivientes atacantes</h3>
						<pre class="mono">{JSON.stringify(simResult.attacker_survivors, null, 2)}</pre>
					{/if}
				</section>
			</div>

		{:else if tab === 'reports'}
			<section class="panel">
				<div class="panel-head"><h2>Informes</h2><span class="badge">{reports.length}</span></div>
				{#if reports.length === 0}<p class="muted">Todavía no hay informes.</p>
				{:else}
					{#each reports as report (report.id)}
						<details class="report">
							<summary>#{report.id} · {report.type} · {new Date(report.created_at).toLocaleString('es-ES')}</summary>
							<pre>{JSON.stringify(report.payload, null, 2)}</pre>
						</details>
					{/each}
				{/if}
			</section>
		{:else if tab === 'chat'}
			<div class="grid two-col">
				<section class="panel">
					<div class="panel-head">
						<h2>Chat del servidor</h2>
						<div class="row">
							<label>Canal
								<select bind:value={chatChannel} onchange={() => loadChat().catch(() => {})}>
									{#each Array.from({ length: 10 }, (_, i) => i + 1) as ch}
										<option value={ch}>Canal {ch}</option>
									{/each}
								</select>
							</label>
							<span class="badge">{chatOnline.length} en línea</span>
						</div>
					</div>
					<div class="chat-log">
						{#if chatMessages.length === 0}<p class="muted">Sin mensajes todavía.</p>{/if}
						{#each chatMessages as m (m.id)}
							<p class="chat-msg"><strong>{m.username}</strong> <span class="muted mono">{new Date(m.created_at).toLocaleTimeString('es-ES')}</span><br />{@html emoticonHtml(m.text)}</p>
						{/each}
					</div>
					<div class="form-grid">
						<label>Mensaje<input bind:value={chatText} maxlength="500" placeholder="Escribe al canal…" /></label>
						<button onclick={() => run(sendChat)} disabled={busy}>Enviar</button>
					</div>
					<div class="row" style="margin-top: 0.5rem;">
						<div class="emoji-row" aria-label="Emoticones">
							{#each EMOTICONS as name (name)}
								<button type="button" class="emoji-btn" title={name} onclick={() => (chatText += `:${name}:`)}>
									<img src={`/original/chat/img/emoticons/${name}.png`} alt={name} />
								</button>
							{/each}
						</div>
						<label class="check"><input type="checkbox" bind:checked={soundEnabled} /> Sonido de alertas</label>
						<audio bind:this={soundEl} src="/original/chat/sounds/sound_2.mp3" preload="none"></audio>
					</div>
				</section>
				<div class="stack">
					<section class="panel">
						<div class="panel-head"><h2>En línea en canal {chatChannel}</h2><span class="badge">{chatOnline.length}</span></div>
						{#if chatOnline.length === 0}<p class="muted">Nadie conectado.</p>
						{:else}
							<ul class="list">
								{#each chatOnline as u (`${u.user_id}-${u.channel}`)}
									<li>
										<span>{u.username}{#if u.role >= 2} <span class="badge warn">Staff</span>{/if}</span>
										{#if (me?.auth_level ?? 0) >= 2 && u.user_id !== me?.id}
											<div class="row">
												<button class="secondary" onclick={() => { chatTargetID = u.user_id; }}>Invitar</button>
												<button class="danger" onclick={() => chatBan(u.user_id)}>Banear</button>
											</div>
										{/if}
									</li>
								{/each}
							</ul>
						{/if}
					</section>
					<section class="panel">
						<div class="panel-head"><h2>Mis invitaciones a canales</h2><span class="badge">{chatInvites.length}</span></div>
						{#if chatInvites.length === 0}<p class="muted">Sin invitaciones privadas.</p>
						{:else}
							<ul class="list">
								{#each chatInvites as inv (`${inv.user_id}-${inv.channel}`)}
									<li>
										<span>Canal {inv.channel}</span>
										<div class="row">
											<button class="secondary" onclick={() => { chatChannel = inv.channel; loadChat(); }}>Entrar</button>
											<button class="danger" onclick={() => chatLeaveChannel(inv.channel)}>Salir</button>
										</div>
									</li>
								{/each}
							</ul>
						{/if}
					</section>
					{#if (me?.auth_level ?? 0) >= 2}
						<section class="panel">
							<div class="panel-head"><h2>Moderación del chat</h2></div>
							<div class="form-grid">
								<label>ID de comandante<input type="number" min="1" bind:value={chatTargetID} /></label>
								<label>Canal privado<input type="number" min="2" max="10" bind:value={chatTargetChannel} /></label>
							</div>
							<div class="row" style="margin-top: 0.75rem; flex-wrap: wrap;">
								<button class="secondary" disabled={busy || !chatTargetID} onclick={chatInvite}>Invitar a canal</button>
								<button class="danger" disabled={busy || !chatTargetID} onclick={() => chatBan(chatTargetID)}>Banear del chat</button>
							</div>
							{#if chatBans.length > 0}
								<h3 style="margin-top: 1rem;">Baneos activos</h3>
								<ul class="list">
									{#each chatBans as b (b.user_id)}
										<li><span>{b.username}</span><button class="secondary" onclick={() => chatUnban(b.user_id)}>Levantar</button></li>
									{/each}
								</ul>
							{/if}
						</section>
					{/if}
				</div>
			</div>
		{:else if tab === 'buddies'}
			<div class="grid two-col">
				<section class="panel">
					<div class="panel-head"><h2>Buscar comandante</h2></div>
					<div class="form-grid">
						<label>Nombre<input bind:value={searchQuery} placeholder="Al menos 2 letras" /></label>
						<button onclick={() => run(search)} disabled={busy}>Buscar</button>
					</div>
					{#if searchResult}
						<h3 style="margin-top: 1rem;">Jugadores</h3>
						{#each searchResult.players as p (p.id)}
							<p class="row"><span>{p.username} <span class="muted">{p.alliance}</span></span>
								<span class="row">
									<button class="secondary" onclick={() => loadPlayerCard(p.id)}>Ficha</button>
									<button class="secondary" onclick={() => { buddyName = p.username; addBuddy(); }}>Añadir amigo</button>
								</span></p>
						{/each}
						{#if playerCard}
							<div class="chat-msg">
								<strong>{playerCard.username}</strong> {#if playerCard.alliance_tag}<span class="badge">{playerCard.alliance_tag}</span>{/if}
								<span class="muted"> · {playerCard.planets} planetas · {playerCard.moons} lunas{#if playerCard.vacation_mode} · vacaciones{/if}</span>
							</div>
						{/if}
						<h3 style="margin-top: 1rem;">Planetas</h3>
						{#each searchResult.planets as p (p.id)}
							<p class="muted mono">{p.name} · {coords(p.galaxy, p.system, p.position)}</p>
						{/each}
					{/if}
				</section>
				<section class="panel">
					<div class="panel-head"><h2>Lista de amigos</h2></div>
					{#if buddies}
						{#each buddies.friends as f (f.id)}
							<p class="row"><span>{f.username}</span><button class="secondary" onclick={() => removeBuddy(f.id)}>Eliminar</button></p>
						{/each}
						{#if buddies.incoming.length}<h3>Solicitudes recibidas</h3>{/if}
						{#each buddies.incoming as f (f.id)}
							<p class="row"><span>{f.username}</span>
								<span class="row"><button onclick={() => acceptBuddy(f.id)}>Aceptar</button>
								<button class="secondary" onclick={() => removeBuddy(f.id)}>Rechazar</button></span></p>
						{/each}
						{#if buddies.outgoing.length}<h3>Enviadas</h3>{/if}
						{#each buddies.outgoing as f (f.id)}
							<p class="row"><span>{f.username} <span class="muted">pendiente</span></span><button class="secondary" onclick={() => removeBuddy(f.id)}>Cancelar</button></p>
						{/each}
						{#if buddies.friends.length + buddies.incoming.length + buddies.outgoing.length === 0}<p class="muted">Sin amigos aún.</p>{/if}
					{/if}
				</section>
			</div>
		{:else if tab === 'tickets'}
			<div class="grid two-col">
				<section class="panel">
					<div class="panel-head"><h2>Soporte</h2><span class="badge">{tickets.length}</span></div>
					<div class="form-grid">
						<label>Categoría<select bind:value={ticketCategory}><option value="general">General</option><option value="bug">Error</option><option value="account">Cuenta</option><option value="payment">Pagos</option></select></label>
						<label>Asunto<input bind:value={ticketSubject} maxlength="200" /></label>
					</div>
					<label>Mensaje<textarea bind:value={ticketMessage} rows="3"></textarea></label>
					<button onclick={() => run(createTicket)} disabled={busy}>Abrir ticket</button>
					<table class="data-table" style="margin-top: 1rem;">
						<thead><tr><th>#</th><th>Asunto</th><th>Estado</th><th>Respuestas</th><th></th></tr></thead>
						<tbody>
							{#each tickets as t (t.id)}
								<tr><td class="mono">{t.id}</td><td>{t.subject}</td><td><span class="badge">{t.status}</span></td><td>{t.answer_count}</td>
									<td><button class="secondary" onclick={() => run(() => openTicket(t.id))}>Abrir</button></td></tr>
							{/each}
						</tbody>
					</table>
				</section>
				<section class="panel">
					<div class="panel-head"><h2>Conversación</h2></div>
					{#if ticketDetail}
						<h3>#{ticketDetail.ticket.id} · {ticketDetail.ticket.subject} <span class="badge">{ticketDetail.ticket.status}</span></h3>
						{#each ticketDetail.answers as a (a.id)}
							<p class="chat-msg"><strong>{a.owner_name}{#if a.is_staff} <span class="badge">staff</span>{/if}</strong> <span class="muted mono">{new Date(a.created_at).toLocaleString('es-ES')}</span><br />{a.message}</p>
						{/each}
						{#if ticketDetail.ticket.status !== 'closed'}
							<label>Respuesta<textarea bind:value={ticketAnswer} rows="2"></textarea></label>
							<div class="row">
								<button onclick={() => run(answerTicket)} disabled={busy}>Responder</button>
								<button class="secondary" onclick={() => run(() => closeTicket(ticketDetail!.ticket.id))}>Cerrar ticket</button>
							</div>
						{/if}
					{:else}
						<p class="muted">Selecciona un ticket para ver la conversación.</p>
					{/if}
				</section>
			</div>
		{:else if tab === 'records'}
			<section class="panel">
				<div class="panel-head"><h2>Récords del servidor</h2></div>
				<table class="data-table">
					<thead><tr><th>Elemento</th><th>Comandante</th><th>Nivel / unidades</th></tr></thead>
					<tbody>
						{#each records as rec (rec.element_id + '-' + rec.user_id)}
							<tr><td>{elementByID(rec.element_id)?.name ?? rec.element_id}</td><td>{rec.username}</td><td class="mono">{num(rec.level)}</td></tr>
						{/each}
						{#if records.length === 0}<tr class="empty"><td colspan="3">Aún no hay récords registrados.</td></tr>{/if}
					</tbody>
				</table>
			</section>
		{:else if tab === 'trader'}
			<div class="grid two-col">
				<section class="panel">
					<div class="panel-head"><h2>Comerciante</h2></div>
					<p class="muted">Intercambia recursos en tu planeta actual pagando materia oscura.</p>
					<div class="form-grid">
						<label>Entrego<select bind:value={traderFrom}><option value="metal">Metal</option><option value="crystal">Cristal</option><option value="deuterium">Deuterio</option></select></label>
						<label>Recibo<select bind:value={traderTo}><option value="metal">Metal</option><option value="crystal">Cristal</option><option value="deuterium">Deuterio</option></select></label>
						<label>Cantidad a recibir<input type="number" min="1" bind:value={traderAmount} /></label>
					</div>
					<button onclick={() => run(trade)} disabled={busy}>Intercambiar</button>
				</section>
				<section class="panel">
					<div class="panel-head"><h2>Vender flota y defensas</h2></div>
					<p class="muted">Vende unidades permitidas a cambio de recursos (se aplica comisión).</p>
					<div class="form-grid">
						<label>Elemento<select bind:value={dealerElement}><option value={202}>Cazador ligero</option><option value={204}>Carguero ligero</option><option value={401}>Lanzamisiles</option><option value={402}>Láser pequeño</option></select></label>
						<label>Cantidad<input type="number" min="1" bind:value={dealerCount} /></label>
					</div>
					<button onclick={() => run(sellUnits)} disabled={busy}>Vender</button>
				</section>
			</div>
		{:else if tab === 'battlehall'}
			<section class="panel">
				<div class="panel-head"><h2>Salón de batalla</h2>
					<select bind:value={battleOrder} onchange={() => loadBattleHall().catch(() => {})} aria-label="Ordenar">
						<option value="units">Unidades perdidas</option><option value="date">Más recientes</option>
						<option value="units_asc">Menos unidades</option><option value="date_asc">Más antiguas</option>
					</select>
				</div>
				<table class="data-table">
					<thead><tr><th>Resultado</th><th>Atacante</th><th>Defensor</th><th>Unidades</th><th>Fecha</th></tr></thead>
					<tbody>
						{#each battleHall as b (b.id)}
							<tr><td><span class="badge">{b.result}</span></td><td>{b.attacker_name}</td><td>{b.defender_name}</td><td class="mono">{num(b.units)}</td><td class="muted">{new Date(b.created_at).toLocaleString('es-ES')}</td></tr>
						{/each}
						{#if battleHall.length === 0}<tr class="empty"><td colspan="5">Sin batallas registradas.</td></tr>{/if}
					</tbody>
				</table>
			</section>
		{:else if tab === 'techtree'}
			<section class="panel">
				<div class="panel-head"><h2>Árbol tecnológico</h2><span class="badge">{techtree.filter((t) => t.available).length} disponibles</span></div>
				<table class="data-table">
					<thead><tr><th>Elemento</th><th>Tipo</th><th>Nivel</th><th>Coste base</th><th>Requisitos</th><th>Estado</th></tr></thead>
					<tbody>
						{#each techtree as t (t.id)}
							<tr>
								<td><img class="table-icon" src={elementImage(t.id)} alt="" loading="lazy" /> {t.name} <span class="muted mono">#{t.id}</span></td>
								<td class="muted">{t.kind}</td>
								<td class="mono">{t.level}</td>
								<td class="muted mono">{num(t.cost.Metal)} / {num(t.cost.Crystal)} / {num(t.cost.Deuterium)}</td>
								<td class="muted mono">{Object.entries(t.requirements).map(([id, lvl]) => `${elementByID(Number(id))?.name ?? id} ${lvl}`).join(', ') || '—'}</td>
								<td>{#if t.available}<span class="badge">Disponible</span>{:else}<span class="badge warn">Falta: {t.missing.map((m) => `${elementByID(m.ElementID)?.name ?? m.ElementID} ${m.Current}/${m.Required}`).join(', ')}</span>{/if}</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</section>
		{:else if tab === 'acs'}
			<div class="grid two-col">
				<section class="panel">
					<div class="panel-head"><h2>Crear grupo ACS</h2></div>
					<p class="muted">Agrupa flotas propias o aliadas para impactar el mismo objetivo a la vez.</p>
					<div class="form-grid">
						<label>Nombre<input bind:value={acsName} maxlength="50" /></label>
						<label>Galaxia<input type="number" min="1" max="9" bind:value={acsGalaxy} /></label>
						<label>Sistema<input type="number" min="1" max="400" bind:value={acsSystem} /></label>
						<label>Posición<input type="number" min="1" max="15" bind:value={acsPosition} /></label>
					</div>
					<button onclick={() => run(createACS)} disabled={busy}>Crear grupo</button>
				</section>
				<section class="panel">
					<div class="panel-head"><h2>Grupos activos</h2><span class="badge">{acsGroups.length}</span></div>
					{#each acsGroups as g (g.id)}
						<p class="row"><span>{g.name} · {coords(g.target_galaxy, g.target_system, g.target_position)} · {g.fleets} flotas · {g.creator_name}</span>
							<button class="secondary" onclick={() => { acsGroup = g.id; targetGalaxy = g.target_galaxy; targetSystem = g.target_system; targetPosition = g.target_position; mission = 2; tab = 'fleet'; }}>Unirse</button></p>
					{/each}
					{#if acsGroups.length === 0}<p class="muted">Sin grupos activos.</p>{/if}
				</section>
			</div>
		{:else if tab === 'faq'}
			<section class="panel">
				<div class="panel-head"><h2>Preguntas frecuentes</h2></div>
				{#each faq as item (item.category + item.question)}
					<div class="report">
						<p class="eyebrow">{item.category}</p>
						<strong>{item.question}</strong>
						<p class="muted">{item.answer}</p>
					</div>
				{/each}
			</section>
		{:else if tab === 'changelog'}
			<section class="panel">
				<div class="panel-head"><h2>Registro de cambios</h2></div>
				{#each changelog as entry (entry.version)}
					<div class="report">
						<strong>{entry.version}</strong> <span class="muted mono">{entry.date}</span>
						<p class="muted">{entry.text}</p>
					</div>
				{/each}
			</section>
		{:else if tab === 'bans'}
			<section class="panel">
				<div class="panel-head"><h2>Cuentas suspendidas</h2><span class="badge warn">{bans.length}</span></div>
				<table class="data-table">
					<thead><tr><th>#</th><th>Comandante</th><th>Fecha de sanción</th></tr></thead>
					<tbody>
						{#each bans as b (b.id)}
							<tr><td class="mono">{b.id}</td><td>{b.username}</td><td class="muted">{new Date(b.banned_at).toLocaleString('es-ES')}</td></tr>
						{/each}
						{#if bans.length === 0}<tr class="empty"><td colspan="3">No hay cuentas suspendidas.</td></tr>{/if}
					</tbody>
				</table>
			</section>
		{:else if tab === 'settings'}
			<div class="grid two-col">
				<section class="panel">
					<div class="panel-head"><h2>Preferencias de cuenta</h2></div>
					{#if account}
						<div class="form-grid">
							<label>Email<input type="email" bind:value={accountEmail} /></label>
							<label>Idioma<select bind:value={accountLang} onchange={() => (uiLang = accountLang as SupportedLang)}>
								{#each SUPPORTED_LANGS as l (l)}<option value={l}>{l.toUpperCase()}</option>{/each}
							</select></label>
							<label>Tema<select bind:value={accountTheme}><option value="genesis">Second Genesis</option><option value="classic">Clásico</option></select></label>
							<label>Sondas de espionaje por defecto<input type="number" min="1" max="1000" bind:value={accountSpyCount} /></label>
						</div>
						<button onclick={() => run(saveAccount)} disabled={busy}>Guardar preferencias</button>
					{/if}
				</section>
				<section class="panel">
					<div class="panel-head"><h2>Cambiar contraseña</h2></div>
					<div class="form-grid">
						<label>Contraseña actual<input type="password" bind:value={currentPassword} /></label>
						<label>Nueva contraseña<input type="password" bind:value={newPassword} /></label>
					</div>
					<button onclick={() => run(changePassword)} disabled={busy}>Cambiar contraseña</button>
				</section>
				<section class="panel">
					<div class="panel-head"><h2>PWA y alertas push VAPID</h2><span class="badge">{pushPermission}</span></div>
					<p class="muted">Instala la consola y activa las notificaciones para recibir alertas de ataques inminentes incluso con la pestaña cerrada.</p>
					<p class="muted">Dispositivos suscritos: <strong>{pushSubs.length}</strong> · Clave VAPID: <span class="mono">{vapidKey ? 'activa' : 'no disponible'}</span></p>
					<div class="row" style="margin-top: 0.75rem;">
						{#if !pushRegistered}
							<button onclick={enablePush} disabled={busy || !vapidKey || pushPermission === 'unsupported'}>Activar Web Push</button>
						{:else}
							<button class="secondary" onclick={testPush} disabled={busy}>Enviar notificación de prueba</button>
							<button class="danger" onclick={disablePush} disabled={busy}>Desactivar</button>
						{/if}
					</div>
				</section>
			</div>
		{/if}
			</main>
		</div>
	{:else}
		<p class="panel">Cargando consola orbital…</p>
	{/if}
</div>

<style>
	.shell { max-width: 1280px; margin: 0 auto; padding: var(--s4); display: flex; flex-direction: column; gap: var(--s4); }
	.topbar { display: flex; justify-content: space-between; align-items: center; gap: var(--s4); flex-wrap: wrap; padding: var(--s3) var(--s4); }
	.logo { font-weight: 700; letter-spacing: 0.08em; color: var(--text); font-size: 1.05rem; }
	.logo span { display: block; font-size: 0.6rem; letter-spacing: 0.3em; color: var(--amber); }
	.planet-picker { gap: var(--s2); }
	.thumb { width: 34px; height: 34px; object-fit: contain; }
	.eyebrow { margin: 0 0 var(--s2); font-size: 0.72rem; letter-spacing: 0.25em; color: var(--amber); }
	.menu-toggle { display: none; }
	.game-body { display: grid; grid-template-columns: 224px minmax(0, 1fr); gap: var(--s4); align-items: start; }
	.game-main { min-width: 0; }
	.sidebar {
		padding: 0;
		position: sticky;
		top: var(--s4);
		max-height: calc(100vh - 2 * var(--s4));
		overflow-y: auto;
		background: linear-gradient(180deg, rgba(7, 15, 29, 0.94), rgba(5, 11, 22, 0.97)),
			url('/images/menu/menu-item-bg.png') repeat;
		border-left: 2px solid var(--border-strong);
		box-shadow: 0 18px 48px rgba(0, 0, 0, 0.55), 0 0 32px rgba(56, 189, 248, 0.06) inset;
	}
	.sidebar-head {
		height: 84px;
		display: flex;
		align-items: flex-end;
		padding: var(--s2) var(--s3);
		background-size: cover;
		background-position: center;
		border-bottom: 1px solid var(--border-strong);
		position: relative;
	}
	.sidebar-head::after {
		content: '';
		position: absolute;
		inset: 0;
		background: linear-gradient(180deg, rgba(5, 10, 20, 0.35), rgba(5, 10, 20, 0.95));
	}
	.sidebar-head span { position: relative; z-index: 1; font-size: 0.68rem; letter-spacing: 0.18em; color: var(--amber); font-weight: 700; }
	.menu-group { padding: var(--s2) 0; }
	.menu-cat {
		height: 30px;
		display: flex;
		align-items: center;
		padding: 0 var(--s3);
		background-size: 100% 100%;
		background-repeat: no-repeat;
		position: relative;
		border-top: 1px solid rgba(86, 190, 240, 0.15);
		border-bottom: 1px solid rgba(86, 190, 240, 0.15);
		font-size: 0.66rem;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: #f1f5f9;
		text-shadow: 0 1px 4px #000, 0 0 8px #000;
	}
	.menu-cat::before {
		content: '';
		position: absolute;
		inset: 0;
		background: linear-gradient(90deg, rgba(4, 9, 20, 0.94), rgba(4, 9, 20, 0.78));
	}
	.menu-cat span { position: relative; z-index: 1; font-weight: 700; }
	.menu-item {
		display: flex;
		align-items: center;
		justify-content: flex-start;
		gap: var(--s2);
		width: 100%;
		padding: 0.42rem var(--s3);
		border: 0;
		border-left: 2px solid transparent;
		border-radius: 0;
		background: transparent;
		color: #a9bed6;
		font-size: 0.84rem;
		text-align: left;
	}
	.menu-item img { width: 20px; height: 20px; object-fit: contain; flex: 0 0 auto; }
	.menu-item:hover { background: rgba(56, 189, 248, 0.08); color: var(--text); border-left-color: var(--accent); }
	.menu-item.active {
		background: linear-gradient(90deg, rgba(56, 189, 248, 0.22), rgba(56, 189, 248, 0.04));
		color: #fff;
		border-left-color: var(--amber);
		box-shadow: 0 0 18px rgba(56, 189, 248, 0.08) inset;
	}
	.menu-item.active img { filter: brightness(1.35) drop-shadow(0 0 4px rgba(56, 189, 248, 0.6)); }
	.menu-links { border-top: 1px solid var(--border); padding: var(--s2) 0; }
	.menu-links .admin-link { color: var(--amber); }
	.sidebar-foot { display: block; width: 100%; height: 30px; object-fit: cover; opacity: 0.8; }
	.menu-backdrop { display: none; }
	@media (max-width: 960px) {
		.menu-toggle { display: inline-flex; padding: 0.45rem 0.7rem; font-size: 1.1rem; }
		.game-body { grid-template-columns: 1fr; }
		.sidebar {
			position: fixed;
			z-index: 40;
			top: 0;
			left: 0;
			bottom: 0;
			width: 250px;
			max-height: none;
			transform: translateX(-105%);
			transition: transform 0.2s ease;
		}
		.sidebar.open { transform: translateX(0); }
		.menu-backdrop { display: block; position: fixed; inset: 0; z-index: 30; background: rgba(2, 6, 16, 0.7); border: 0; }
	}
	.notice { padding: var(--s2) var(--s4); border-radius: var(--radius-sm); border: 1px solid rgba(52, 211, 153, 0.4); background: rgba(52, 211, 153, 0.1); color: #a7f3d0; margin: 0; }
	.grid.two-col { display: grid; grid-template-columns: 1fr; gap: var(--s4); }
	@media (min-width: 900px) { .grid.two-col { grid-template-columns: 1fr 1fr; } }
	.planet-card { display: flex; flex-direction: column; }
	.planet-visual { display: flex; justify-content: center; padding: var(--s3) 0; }
	.planet-art { width: min(220px, 60vw); animation: orbitFloat 9s ease-in-out infinite; }
	@keyframes orbitFloat { 0%, 100% { transform: translateY(0); } 50% { transform: translateY(-4px); } }
	@media (prefers-reduced-motion: reduce) { .planet-art { animation: none; } }
	.stats { margin: 0; display: grid; grid-template-columns: 1fr 1fr; gap: var(--s2); }
	.stats div { background: var(--surface-2); border-radius: var(--radius-sm); padding: var(--s2) var(--s3); }
	.stats dt { font-size: 0.7rem; text-transform: uppercase; letter-spacing: 0.08em; color: var(--muted); }
	.stats dd { margin: 0; font-size: 0.95rem; }
	.timers { list-style: none; padding: 0; margin: 0; }
	.timers li { display: flex; justify-content: space-between; align-items: center; gap: var(--s3); padding: var(--s2) 0; border-top: 1px solid var(--border); font-size: 0.88rem; }
	.timers li:first-child { border-top: 0; }
	.pve-row { justify-content: space-between; padding: var(--s2) 0; border-top: 1px solid var(--border); font-size: 0.88rem; }
	.form-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(140px, 1fr)); gap: var(--s3); align-items: end; }
	.form-grid label, form label { display: flex; flex-direction: column; gap: var(--s2); font-size: 0.75rem; text-transform: uppercase; letter-spacing: 0.08em; color: var(--muted); }
	.colony-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(150px, 1fr)); gap: var(--s3); }
	.colony { display: flex; flex-direction: column; align-items: center; gap: var(--s2); padding: var(--s3); background: var(--surface-2); }
	.colony img { width: 76px; height: 76px; object-fit: contain; }
	.colony.selected { border-color: var(--accent); box-shadow: 0 0 0 1px var(--accent) inset; }
	.officier { display: flex; flex-direction: column; align-items: flex-start; gap: var(--s2); padding: var(--s3); background: var(--surface-2); border: 1px solid var(--border); border-radius: var(--radius-sm); }
	.officier button { width: 100%; }
	.report { border-top: 1px solid var(--border); padding: var(--s2) 0; }
	.chat-log { max-height: 340px; overflow-y: auto; display: flex; flex-direction: column; gap: var(--s2); margin-bottom: var(--s3); }
	.chat-msg { margin: 0; padding: var(--s2) var(--s3); background: var(--surface-2); border-radius: var(--radius-sm); font-size: 0.88rem; white-space: pre-wrap; }
	.emoji-row { display: flex; gap: 0.15rem; flex-wrap: wrap; }
	.emoji-btn { padding: 0.1rem; background: transparent; border-color: transparent; }
	.emoji-btn img { width: 18px; height: 18px; object-fit: contain; }
	.report summary { cursor: pointer; }
	.report pre { overflow: auto; background: rgba(2, 6, 23, 0.7); padding: var(--s3); border-radius: var(--radius-sm); font-size: 0.78rem; }
	.data-table { width: 100%; border-collapse: collapse; font-size: 0.85rem; }
	.data-table th, .data-table td { text-align: left; padding: var(--s2) var(--s3); border-bottom: 1px solid var(--border); }
	.data-table th { font-size: 0.7rem; text-transform: uppercase; letter-spacing: 0.08em; color: var(--muted); }
	.data-table tr.empty td { opacity: 0.45; }
	textarea { padding: 0.5rem 0.65rem; border: 1px solid var(--border); border-radius: var(--radius-sm); background: rgba(6, 12, 24, 0.8); color: var(--text); resize: vertical; }
	.officier-icon { width: 64px; height: 64px; object-fit: contain; border-radius: 6px; border: 1px solid var(--border); }
	.preview-icon { width: 48px; height: 48px; object-fit: contain; align-self: center; }
	.table-icon { width: 32px; height: 32px; object-fit: contain; vertical-align: middle; margin-right: 0.35rem; }
</style>
