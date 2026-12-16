<script lang="ts">
	import { onMount } from 'svelte';
	import {
		api,
		clearToken,
		getToken,
		wsUrl,
		type Fleet,
		type Me,
		type Planet,
		type PlanetSummary,
		type PveTarget,
		type QueueItem,
		type Report
	} from '$lib/api';

	const buildings = [
		{ id: 1, name: 'Mina de metal', field: 'metal_mine' },
		{ id: 2, name: 'Mina de cristal', field: 'crystal_mine' },
		{ id: 3, name: 'Sintetizador de deuterio', field: 'deuterium_synthesizer' },
		{ id: 4, name: 'Planta solar', field: 'solar_plant' },
		{ id: 22, name: 'Almacén de metal', field: 'metal_storage' },
		{ id: 23, name: 'Almacén de cristal', field: 'crystal_storage' },
		{ id: 24, name: 'Almacén de deuterio', field: 'deuterium_storage' }
	] as const;

	const shipNames: Record<number, string> = {
		202: 'Carguero pequeño',
		203: 'Carguero grande',
		204: 'Caza ligero',
		205: 'Caza pesado',
		206: 'Crucero',
		207: 'Nave de batalla',
		208: 'Colonizador',
		209: 'Reciclador',
		210: 'Sonda de espionaje',
		211: 'Bombardero',
		213: 'Destructor',
		214: 'Estrella de la muerte',
		215: 'Acorazado'
	};

	let me = $state<Me | null>(null);
	let planets = $state<PlanetSummary[]>([]);
	let activePlanetID = $state<number | null>(null);
	let planet = $state<Planet | null>(null);
	let queue = $state<QueueItem[]>([]);
	let hangarQueue = $state<{ element_id: number; count: number; due_at: string }[]>([]);
	let fleets = $state<Fleet[]>([]);
	let reports = $state<Report[]>([]);
	let pveTargets = $state<PveTarget[]>([]);
	let shipyardElement = $state(202);
	let shipyardCount = $state(1);
	let error = $state('');
	let socket: WebSocket | undefined;

	// Formulario de flota
	let targetGalaxy = $state(1);
	let targetSystem = $state(1);
	let targetPosition = $state(1);
	let shipCount = $state(1);
	let fleetShipID = $state(202);
	let mission = $state(3);
	let cargoMetal = $state(0);
	let cargoCrystal = $state(0);
	let cargoDeuterium = $state(0);
	let speed = $state(10);

	function parseCounts(raw: string | undefined): Record<string, number> {
		if (!raw) return {};
		try {
			return JSON.parse(raw) as Record<string, number>;
		} catch {
			return {};
		}
	}

	let ships = $derived(parseCounts(planet?.ships));

	function level(field: (typeof buildings)[number]['field']): number {
		return planet ? planet[field] : 0;
	}

	function parseQueue(p: Planet): QueueItem[] {
		if (!p.building_queue) return [];
		try {
			return JSON.parse(p.building_queue) as QueueItem[];
		} catch {
			return [];
		}
	}

	function parseHangarQueue(p: Planet): { element_id: number; count: number; due_at: string }[] {
		if (!p.hangar_queue) return [];
		try {
			return JSON.parse(p.hangar_queue) as { element_id: number; count: number; due_at: string }[];
		} catch {
			return [];
		}
	}

	async function selectPlanet(id: number): Promise<void> {
		activePlanetID = id;
		planet = await api<Planet>(`/api/planets/${id}`);
		queue = parseQueue(planet);
		hangarQueue = parseHangarQueue(planet);
		targetGalaxy = planet.galaxy;
		targetSystem = planet.system;
		targetPosition = planet.position;
		await loadFleets();
	}

	async function load(): Promise<void> {
		me = await api<Me>('/api/me');
		planets = await api<PlanetSummary[]>('/api/planets');
		const initial = me.main_planet_id ?? planets[0]?.id;
		if (!initial) {
			throw new Error('El usuario no tiene ningún planeta');
		}
		await selectPlanet(initial);
		await loadReports();
		pveTargets = await api<PveTarget[]>('/api/pve/targets');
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

	async function build(elementID: number): Promise<void> {
		if (!planet) return;
		error = '';
		try {
			await api(`/api/planets/${planet.id}/build`, {
				method: 'POST',
				body: JSON.stringify({ element_id: elementID })
			});
			await refresh();
		} catch (err) {
			error = err instanceof Error ? err.message : String(err);
		}
	}

	async function buildShips(): Promise<void> {
		if (!planet) return;
		error = '';
		try {
			await api(`/api/planets/${planet.id}/shipyard`, {
				method: 'POST',
				body: JSON.stringify({ element_id: shipyardElement, count: shipyardCount })
			});
			await refresh();
		} catch (err) {
			error = err instanceof Error ? err.message : String(err);
		}
	}

	async function sendFleet(): Promise<void> {
		if (!planet) return;
		error = '';
		try {
			await api(`/api/planets/${planet.id}/fleet/send`, {
				method: 'POST',
				body: JSON.stringify({
					target_galaxy: targetGalaxy,
					target_system: targetSystem,
					target_position: targetPosition,
					mission,
					ships: { [fleetShipID]: shipCount },
					metal: cargoMetal,
					crystal: cargoCrystal,
					deuterium: cargoDeuterium,
					speed
				})
			});
			cargoMetal = 0;
			cargoCrystal = 0;
			cargoDeuterium = 0;
			await refresh();
			await loadFleets();
		} catch (err) {
			error = err instanceof Error ? err.message : String(err);
		}
	}

	function connect(): void {
		if (!getToken()) {
			location.href = '/';
			return;
		}
		socket = new WebSocket(wsUrl());
		socket.onmessage = (event) => {
			const message = JSON.parse(event.data);
			if (!planet) return;

			if (message.type === 'resource_update' && message.payload.planet_id === planet.id) {
				planet = {
					...planet,
					metal: message.payload.metal,
					crystal: message.payload.crystal,
					deuterium: message.payload.deuterium,
					energy: message.payload.energy,
					energy_used: message.payload.energy_used,
					metal_perhour: message.payload.metal_perhour,
					crystal_perhour: message.payload.crystal_perhour,
					deuterium_perhour: message.payload.deuterium_perhour
				};
			}

			if (
				(message.type === 'building_complete' ||
					message.type === 'shipyard_complete' ||
					message.type === 'fleet_arrived' ||
					message.type === 'fleet_returned' ||
					message.type === 'attack_resolved' ||
					message.type === 'spy_report' ||
					message.type === 'colonization_result' ||
					message.type === 'colonization_failed' ||
					message.type === 'deployment_result' ||
					message.type === 'deployment_failed' ||
					message.type === 'recycle_result' ||
					message.type === 'expedition_result') &&
				(message.payload.planet_id === planet.id || message.payload.planet_id === undefined)
			) {
				refresh().catch((err) => (error = String(err)));
				loadFleets().catch((err) => (error = String(err)));
				loadReports().catch((err) => (error = String(err)));
			}
		};
	}

	function logout(): void {
		clearToken();
		location.href = '/';
	}

	onMount(() => {
		load()
			.then(connect)
			.catch((err) => (error = err instanceof Error ? err.message : String(err)));

		return () => socket?.close();
	});
</script>

<main style="font-family: sans-serif; max-width: 900px; margin: auto; padding: 2rem;">
	<header style="display: flex; justify-content: space-between; align-items: center; gap: 1rem;">
		<h1>Imperio de {me?.username ?? '…'}</h1>
		<span>Aleaciones: {Math.floor(me?.alloys ?? 0)}</span>
		{#if planets.length > 0}
			<select
				bind:value={activePlanetID}
				onchange={() => {
					if (activePlanetID !== null) {
						selectPlanet(activePlanetID).catch((err) => (error = String(err)));
					}
				}}
			>
				{#each planets as p (p.id)}
					<option value={p.id}>
						{p.is_moon ? '🌙' : '🪐'} {p.name} [{p.galaxy}:{p.system}:{p.position}]
					</option>
				{/each}
			</select>
		{/if}
		<button onclick={logout}>Salir</button>
	</header>

	{#if error}
		<p style="color: #b00020;">{error}</p>
	{/if}

	{#if planet}
		<section style="display: grid; grid-template-columns: repeat(auto-fit, minmax(180px, 1fr)); gap: 1rem; margin: 1rem 0;">
			<div style="border: 1px solid #ccc; padding: 1rem;">
				<h2>{planet.name}</h2>
				<p>[{planet.galaxy}:{planet.system}:{planet.position}]</p>
				<p>Energía: {Math.floor(planet.energy - planet.energy_used)}</p>
			</div>
			<div style="border: 1px solid #ccc; padding: 1rem;">
				<h2>Metal</h2>
				<p>{Math.floor(planet.metal)} / {Math.floor(planet.metal_max)}</p>
				<p>+{Math.floor(planet.metal_perhour)}/h</p>
			</div>
			<div style="border: 1px solid #ccc; padding: 1rem;">
				<h2>Cristal</h2>
				<p>{Math.floor(planet.crystal)} / {Math.floor(planet.crystal_max)}</p>
				<p>+{Math.floor(planet.crystal_perhour)}/h</p>
			</div>
			<div style="border: 1px solid #ccc; padding: 1rem;">
				<h2>Deuterio</h2>
				<p>{Math.floor(planet.deuterium)} / {Math.floor(planet.deuterium_max)}</p>
				<p>+{Math.floor(planet.deuterium_perhour)}/h</p>
			</div>
		</section>

		<section>
			<h2>Edificios</h2>
			<ul style="list-style: none; padding: 0;">
				{#each buildings as building (building.id)}
					<li style="display: flex; justify-content: space-between; align-items: center; border-bottom: 1px solid #eee; padding: 0.5rem 0;">
						<span>{building.name} · nivel {level(building.field)}</span>
						<button onclick={() => build(building.id)}>Construir</button>
					</li>
				{/each}
			</ul>
		</section>

		<section>
			<h2>Cola de construcción</h2>
			{#if queue.length === 0}
				<p>Vacía.</p>
			{:else}
				<ol>
					{#each queue as item}
						<li>
							Elemento {item.element_id} → nivel {item.level}
							({new Date(item.due_at).toLocaleTimeString()})
						</li>
					{/each}
				</ol>
			{/if}
		</section>

		<section>
			<h2>Astillero</h2>
			<form
				onsubmit={(event) => {
					event.preventDefault();
					buildShips();
				}}
				style="display: flex; gap: 0.5rem; align-items: end;"
			>
				<select bind:value={shipyardElement}>
					<option value={202}>Carguero pequeño</option>
					<option value={204}>Caza ligero</option>
					<option value={401}>Lanzamisiles</option>
				</select>
				<input type="number" min="1" bind:value={shipyardCount} style="width: 6rem;" />
				<button type="submit">Construir</button>
			</form>

			{#if hangarQueue.length > 0}
				<ol>
					{#each hangarQueue as item}
						<li>
							Elemento {item.element_id} × {item.count}
							({new Date(item.due_at).toLocaleTimeString()})
						</li>
					{/each}
				</ol>
			{/if}
		</section>

		<section>
			<h2>Hangar</h2>
			{#if Object.keys(ships).length === 0}
				<p>Sin naves.</p>
			{:else}
				<ul style="list-style: none; padding: 0;">
					{#each Object.entries(ships) as [shipID, count]}
						<li>{shipNames[Number(shipID)] ?? `Nave ${shipID}`}: {count}</li>
					{/each}
				</ul>
			{/if}
		</section>

		<section>
			<h2>Enviar flota (transporte)</h2>
			<form
				onsubmit={(event) => {
					event.preventDefault();
					sendFleet();
				}}
				style="display: flex; flex-wrap: wrap; gap: 0.5rem; align-items: end;"
			>
				<label>Destino<br /><input type="number" min="1" max="9" bind:value={targetGalaxy} style="width: 5rem;" /></label>
				<label>·<br /><input type="number" min="1" max="400" bind:value={targetSystem} style="width: 5rem;" /></label>
				<label>·<br /><input type="number" min="1" max="15" bind:value={targetPosition} style="width: 5rem;" /></label>
				<label>Misión<br />
					<select bind:value={mission}>
						<option value={3}>Transporte</option>
						<option value={4}>Desplegar</option>
						<option value={8}>Reciclar</option>
						<option value={1}>Ataque</option>
						<option value={6}>Espionaje</option>
						<option value={7}>Colonizar</option>
						<option value={15}>Expedición</option>
						<option value={9}>Destruir luna</option>
					</select>
				</label>
				<label>Nave<br />
					<select bind:value={fleetShipID}>
						<option value={202}>Carguero</option>
						<option value={210}>Sonda</option>
						<option value={208}>Colonizador</option>
						<option value={209}>Reciclador</option>
						<option value={214}>Estrella de la muerte</option>
					</select>
				</label>
				<label>Cantidad<br /><input type="number" min="1" bind:value={shipCount} style="width: 6rem;" /></label>
				<label>Metal<br /><input type="number" min="0" bind:value={cargoMetal} style="width: 7rem;" /></label>
				<label>Cristal<br /><input type="number" min="0" bind:value={cargoCrystal} style="width: 7rem;" /></label>
				<label>Deuterio<br /><input type="number" min="0" bind:value={cargoDeuterium} style="width: 7rem;" /></label>
				<label>Velocidad<br /><input type="number" min="1" max="10" bind:value={speed} style="width: 4rem;" /></label>
				<button type="submit">Enviar</button>
			</form>
		</section>

		<section>
			<h2>Flotas activas</h2>
			{#if fleets.length === 0}
				<p>Ninguna.</p>
			{:else}
				<ul>
					{#each fleets as activeFleet (activeFleet.id)}
						<li>
							#{activeFleet.id} · {activeFleet.status} · destino
							[{activeFleet.target_galaxy}:{activeFleet.target_system}:{activeFleet.target_position}]
							· llega {new Date(activeFleet.arrival_at).toLocaleTimeString()}
							{#if activeFleet.return_at}
								· vuelve {new Date(activeFleet.return_at).toLocaleTimeString()}
							{/if}
						</li>
					{/each}
				</ul>
			{/if}
		</section>

		<section>
			<h2>El Frente Fronterizo (PVE)</h2>
			{#if pveTargets.length === 0}
				<p>Sin objetivos Renegados.</p>
			{:else}
				<ul>
					{#each pveTargets as target (target.planet_id)}
						<li>
							{target.name} · dificultad {target.difficulty}
							· [{target.galaxy}:{target.system}:{target.position}]
							{#if target.respawn_at}
								· respawn {new Date(target.respawn_at).toLocaleTimeString()}
							{:else}
								<button
									onclick={() => {
										targetGalaxy = target.galaxy;
										targetSystem = target.system;
										targetPosition = target.position;
										mission = 1;
									}}>Fijar ataque</button>
							{/if}
						</li>
					{/each}
				</ul>
			{/if}
		</section>

		<section>
			<h2>Informes</h2>
			{#if reports.length === 0}
				<p>Sin informes.</p>
			{:else}
				{#each reports as report (report.id)}
					<details style="margin-bottom: 0.5rem;">
						<summary>
							#{report.id} · {report.type}
							{#if report.payload.detected}
								· detectado
							{/if}
							· {new Date(report.created_at).toLocaleString()}
						</summary>
						<pre style="overflow: auto; background: #f6f6f6; padding: 0.5rem;">{JSON.stringify(report.payload, null, 2)}</pre>
					</details>
				{/each}
			{/if}
		</section>
	{/if}
</main>
