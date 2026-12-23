<script lang="ts">
	import { onMount } from 'svelte';
	import { api, getToken, type AdminUser, type Me, type ServerSettings } from '$lib/api';

	interface AdminMetrics {
		system: { started_at: string; uptime_seconds: number; go_version: string; goroutines: number; heap_alloc_mb: number; sys_mem_mb: number };
		users: { total: number; humans: number; npcs: number; online: number; banned: number };
		world: { planets: number; moons: number; alliances: number; debris_metal: number; debris_crystal: number; ships_total: number; defenses_total: number; galaxies: { galaxy: number; planets: number; moons: number }[] };
		fleets: { active: number; by_mission: Record<string, number> };
		queues: { buildings: number; research: number; shipyard: number; pending_events: number };
		economy: { metal: number; crystal: number; deuterium: number; darkmatter: number; alloys: number; metal_per_hour: number; crystal_per_hour: number; deuterium_per_hour: number };
		social: { messages: number; reports: number; battle_hall: number; chat_messages: number; open_tickets: number };
	}

	let tab = $state<'metrics' | 'config' | 'users' | 'tools'>('metrics');
	let metrics = $state<AdminMetrics | null>(null);
	let settings = $state<ServerSettings | null>(null);
	let modules = $state<boolean[]>(Array(43).fill(true));
	let toolsFleets = $state<{ id: number; username: string; mission: number; arrival_at: string; galaxy: number; system: number; position: number }[]>([]);
	let toolsLogs = $state<{ id: number; user_id: number; type: string; payload: string; due_at: string; attempts: number }[]>([]);
	let universes = $state<{ id: number; name: string; prefix: string }[]>([]);
	let newUniID = $state(2);
	let newUniName = $state('Universo 2');
	let giveUser = $state('');
	let giveMetal = $state(0);
	let giveCrystal = $state(0);
	let giveDeuterium = $state(0);
	let giveDM = $state(0);
	let massSubject = $state('');
	let massBody = $state('');
	const moduleNames = ['Alianzas','Ataques','Edificios','Investigación','Flota de astillero','Defensas','Amigos','Chat','DM extras','Tabla de flotas','Eventos de flota','Galaxia','Comerciante','Información','Imperio','Mensajes','Notas','Oficiales','Falange','Ficha jugador','Baneos','Récords','Lista recursos','Espionaje','Estadísticas','Búsqueda','Soporte','Árbol tecnológico','Destrucción','Expedición','Materia oscura','Reciclaje','Estacionar','Transporte','Colonización','Estación aliada','Salón de batalla','Vendedor flotas','Simulador','Misiles MIP','Atajos','ACS'];
	let users = $state<AdminUser[]>([]);
	let error = $state('');
	let notice = $state('');
	let busy = $state(false);

	async function loadMetrics(): Promise<void> {
		metrics = await api<AdminMetrics>('/api/admin/metrics');
	}

	async function load(): Promise<void> {
		settings = await api<ServerSettings>('/api/admin/config');
		modules = settings.moduls.padEnd(43, '1').slice(0, 43).split('').map((c) => c === '1');
		users = await api<AdminUser[]>('/api/admin/users');
	}

	function fmtUptime(sec: number): string {
		const h = Math.floor(sec / 3600);
		const m = Math.floor((sec % 3600) / 60);
		return `${h}h ${String(m).padStart(2, '0')}m`;
	}

	function fmt(n: number): string {
		return Math.floor(n || 0).toLocaleString('es-ES');
	}

	function galaxyBarPct(planets: number, moons: number, list: { planets: number; moons: number }[]): number {
		const maxPop = Math.max(1, ...list.map((x) => x.planets + x.moons));
		return Math.round(((planets + moons) / maxPop) * 100);
	}

	async function save(): Promise<void> {
		if (!settings) return;
		settings.moduls = modules.map((m) => (m ? '1' : '0')).join('');
		busy = true;
		error = '';
		notice = '';
		try {
			settings = await api<ServerSettings>('/api/admin/config', {
				method: 'PUT',
				body: JSON.stringify(settings)
			});
			notice = 'Configuración aplicada en caliente';
		} catch (err) {
			error = err instanceof Error ? err.message : String(err);
		} finally {
			busy = false;
		}
	}

	async function loadTools(): Promise<void> {
		toolsFleets = await api('/api/admin/fleets');
		toolsLogs = await api('/api/admin/logs');
		universes = await api('/api/universes');
	}
	async function createUniverse(): Promise<void> {
		await run(async () => {
			const u = await api<{ name: string; prefix: string }>('/api/admin/universes', {
				method: 'POST', body: JSON.stringify({ id: newUniID, name: newUniName })
			});
			notice = `Universo "${u.name}" creado en ${u.prefix}`;
			await loadTools();
		});
	}
	async function run(action: () => Promise<void>): Promise<void> {
		busy = true; error = ''; notice = '';
		try { await action(); }
		catch (err) { error = err instanceof Error ? err.message : String(err); }
		finally { busy = false; }
	}

	async function giveaway(): Promise<void> {
		await run(async () => {
			const ids = giveUser.split(',').map((s) => Number(s.trim())).filter((n) => n > 0);
			const res = await api<{ delivered_to: number }>('/api/admin/giveaway', {
				method: 'POST',
				body: JSON.stringify({ user_ids: ids, metal: giveMetal, crystal: giveCrystal, deuterium: giveDeuterium, darkmatter: giveDM })
			});
			notice = `Recursos entregados a ${res.delivered_to} comandante(s)`;
		});
	}
	async function sendMassMessage(): Promise<void> {
		await run(async () => {
			const res = await api<{ sent: number }>('/api/admin/massmessage', {
				method: 'POST', body: JSON.stringify({ subject: massSubject, body: massBody })
			});
			massSubject = ''; massBody = '';
			notice = `Mensaje enviado a ${res.sent} comandante(s)`;
		});
	}
	async function cancelFleet(id: number): Promise<void> {
		await run(async () => {
			await api(`/api/admin/fleets/${id}`, { method: 'DELETE' });
			await loadTools();
			notice = 'Flota cancelada';
		});
	}
	async function runCron(name: 'daily' | 'clean'): Promise<void> {
		await run(async () => {
			await api('/api/admin/cron', { method: 'POST', body: JSON.stringify({ name }) });
			notice = `Cron "${name}" ejecutado`;
		});
	}

	async function toggleBan(user: AdminUser): Promise<void> {		error = '';
		try {
			await api(`/api/admin/users/${user.id}/ban`, {
				method: 'POST',
				body: JSON.stringify({ banned: !user.banned })
			});
			notice = `${user.username} ${user.banned ? 'reactivada' : 'suspendida'}`;
			users = await api<AdminUser[]>('/api/admin/users');
		} catch (err) {
			error = err instanceof Error ? err.message : String(err);
		}
	}

	onMount(() => {
		if (!getToken()) { location.href = '/'; return; }
		api<Me>('/api/me').then((me) => {
			if (me.auth_level < 2) location.href = '/game';
			else {
				load().catch((err) => (error = String(err)));
				loadMetrics().catch((err) => (error = String(err)));
			}
		}).catch((err) => (error = String(err)));
	});
</script>

<svelte:head><title>Administración · 2MOONS Second Genesis</title></svelte:head>

<div class="shell">
	<header class="panel topbar">
		<div class="row">
			<a href="/game" class="btn secondary">← Consola</a>
			<div>
				<p class="eyebrow">Mando de servidor · acceso restringido</p>
				<h1>Administración</h1>
			</div>
		</div>
		<span class="badge warn">ADMIN</span>
	</header>

	{#if error}<p class="error-box" role="alert">{error}</p>{/if}
	{#if notice}<p class="notice" role="status">{notice}</p>{/if}

	<nav class="tabs panel" aria-label="Secciones de administración">
		<button type="button" class:active={tab === 'metrics'} aria-current={tab === 'metrics' ? 'page' : undefined} onclick={() => { tab = 'metrics'; loadMetrics().catch((e) => (error = String(e))); }}>Métricas</button>
		<button type="button" class:active={tab === 'config'} aria-current={tab === 'config' ? 'page' : undefined} onclick={() => (tab = 'config')}>Configuración</button>
		<button type="button" class:active={tab === 'users'} aria-current={tab === 'users' ? 'page' : undefined} onclick={() => (tab = 'users')}>Usuarios ({users.length})</button>
		<button type="button" class:active={tab === 'tools'} aria-current={tab === 'tools' ? 'page' : undefined} onclick={() => { tab = 'tools'; loadTools().catch((e) => (error = String(e))); }}>Herramientas</button>
	</nav>

	{#if tab === 'metrics'}
		<div class="row" style="justify-content: space-between;">
			<p class="muted small" style="margin: 0;">Telemetría agregada del universo · sin credenciales ni datos sensibles</p>
			<button type="button" class="secondary" onclick={() => loadMetrics().catch((e) => (error = String(e)))}>Actualizar métricas</button>
		</div>
		{#if metrics}
			<div class="kpi-grid">
				<article class="panel kpi"><span class="k">Comandantes</span><strong class="mono">{fmt(metrics.users.humans)}</strong><span class="muted small">{metrics.users.online} en línea · {metrics.users.banned} suspendidos · {metrics.users.npcs} NPC</span></article>
				<article class="panel kpi"><span class="k">Mundos y alianzas</span><strong class="mono">{fmt(metrics.world.planets)} / {fmt(metrics.world.moons)}</strong><span class="muted small">Planetas / Lunas · {metrics.world.alliances} alianzas</span></article>
				<article class="panel kpi"><span class="k">Flotas y colas</span><strong class="mono">{fmt(metrics.fleets.active)}</strong><span class="muted small">Edif. {metrics.queues.buildings} · Inv. {metrics.queues.research} · Hangar {metrics.queues.shipyard}</span></article>
				<article class="panel kpi"><span class="k">Proceso Go</span><strong class="mono">{fmtUptime(metrics.system.uptime_seconds)}</strong><span class="muted small">{metrics.system.go_version} · {metrics.system.goroutines} goroutines · {metrics.system.heap_alloc_mb.toFixed(1)} MB</span></article>
			</div>

			<div class="grid two-col">
				<section class="panel">
					<div class="panel-head"><h2>Economía global</h2></div>
					<div class="stat-rows mono">
						<div><span>Metal almacenado</span><strong>{fmt(metrics.economy.metal)}</strong></div>
						<div><span>Cristal almacenado</span><strong>{fmt(metrics.economy.crystal)}</strong></div>
						<div><span>Deuterio almacenado</span><strong>{fmt(metrics.economy.deuterium)}</strong></div>
						<div><span>Materia oscura</span><strong>{fmt(metrics.economy.darkmatter)}</strong></div>
						<div><span>Aleaciones PVE</span><strong>{fmt(metrics.economy.alloys)}</strong></div>
						<div><span>Producción / hora (M · C · D)</span><strong>{fmt(metrics.economy.metal_per_hour)} · {fmt(metrics.economy.crystal_per_hour)} · {fmt(metrics.economy.deuterium_per_hour)}</strong></div>
						<div><span>Escombros orbitales (M · C)</span><strong>{fmt(metrics.world.debris_metal)} · {fmt(metrics.world.debris_crystal)}</strong></div>
					</div>
				</section>

				<section class="panel">
					<div class="panel-head"><h2>Fuerzas y actividad social</h2></div>
					<div class="stat-rows mono">
						<div><span>Naves totales</span><strong>{fmt(metrics.world.ships_total)}</strong></div>
						<div><span>Defensas totales</span><strong>{fmt(metrics.world.defenses_total)}</strong></div>
						<div><span>Eventos pendientes</span><strong>{fmt(metrics.queues.pending_events)}</strong></div>
						<div><span>Mensajes / Reportes</span><strong>{fmt(metrics.social.messages)} / {fmt(metrics.social.reports)}</strong></div>
						<div><span>Salón de batalla</span><strong>{fmt(metrics.social.battle_hall)}</strong></div>
						<div><span>Mensajes de chat</span><strong>{fmt(metrics.social.chat_messages)}</strong></div>
						<div><span>Tickets abiertos</span><strong>{fmt(metrics.social.open_tickets)}</strong></div>
					</div>
				</section>

				<section class="panel config-extra">
					<div class="panel-head"><h2>Población por galaxia (1–9)</h2></div>
					<div class="gal-grid">
						{#each metrics.world.galaxies as g (g.galaxy)}
							<div class="gal-row">
								<span class="mono small">G{g.galaxy}</span>
								<div class="gal-bar"><span style={`width: ${galaxyBarPct(g.planets, g.moons, metrics.world.galaxies)}%`}></span></div>
								<span class="mono small muted">{g.planets}P · {g.moons}L</span>
							</div>
						{/each}
					</div>
				</section>
			</div>
		{:else}
			<section class="panel"><p class="muted" style="margin: 0;">Cargando métricas del universo…</p></section>
		{/if}
	{/if}

	{#if tab === 'config' && settings}
		<div class="grid two-col">
			<section class="panel">
				<div class="panel-head"><h2>Identidad y acceso</h2></div>
				<div class="stack">
					<label>Nombre del servidor<input bind:value={settings.server_name} /></label>
					<label>Noticias de la galaxia<textarea bind:value={settings.news_text} rows="3"></textarea></label>
					<label class="check"><input type="checkbox" bind:checked={settings.registration_open} /> Registro abierto</label>
					<label>Máximo de comandantes<input type="number" min="1" bind:value={settings.max_players} /></label>
				</div>
			</section>

			<section class="panel">
				<div class="panel-head"><h2>Velocidades y economía</h2></div>
				<div class="form-grid">
					<label>Velocidad de juego<input type="number" min="100" bind:value={settings.game_speed} /></label>
					<label>Velocidad de flotas<input type="number" min="100" bind:value={settings.fleet_speed} /></label>
					<label>Multiplicador recursos<input type="number" step="0.1" min="0.1" bind:value={settings.resource_multiplier} /></label>
					<label>Multiplicador almacenes<input type="number" step="0.1" min="0.1" bind:value={settings.storage_multiplier} /></label>
					<label>Max overflow<input type="number" step="0.1" min="1" bind:value={settings.max_overflow} /></label>
					<label>Ingreso base metal<input type="number" min="0" bind:value={settings.metal_basic_income} /></label>
					<label>Ingreso base cristal<input type="number" min="0" bind:value={settings.crystal_basic_income} /></label>
					<label>Ingreso base deuterio<input type="number" min="0" bind:value={settings.deuterium_basic_income} /></label>
					<label>Tiempo mínimo (s)<input type="number" min="1" bind:value={settings.min_build_time} /></label>
				</div>
			</section>

			<section class="panel">
				<div class="panel-head"><h2>Lunas y puerta de salto</h2></div>
				<div class="form-grid">
					<label>Factor lunar<input type="number" step="0.1" min="0" bind:value={settings.moon_factor} /></label>
					<label>Probabilidad máx. luna (%)<input type="number" min="0" max="100" bind:value={settings.moon_chance} /></label>
					<label>Espera puerta (s)<input type="number" min="0" bind:value={settings.gate_wait_time} /></label>
				</div>
			</section>

			<section class="panel">
				<div class="panel-head"><h2>Eras galácticas</h2></div>
				<div class="form-grid">
					<label>Inicio de temporada (RFC3339)<input bind:value={settings.era_start} placeholder="2026-01-01T00:00:00Z" /></label>
					<label>Día de inicio Era 2<input type="number" min="1" bind:value={settings.era2_day} /></label>
					<label>Día de inicio Era 3<input type="number" min="2" bind:value={settings.era3_day} /></label>
					<label>Tope de minas Era 1<input type="number" min="1" bind:value={settings.era_mine_cap} /></label>
					<label>Puntos globales para Era 2<input type="number" min="0" bind:value={settings.era_global_points} /></label>
				</div>
				<div class="row" style="margin-top: 0.75rem;">
					<label class="check"><input type="checkbox" bind:checked={settings.era_enabled} /> Eras activas</label>
				</div>
			</section>

			<section class="panel">
				<div class="panel-head"><h2>Cuenta Commander, cosméticos y Sector Cero</h2></div>
				<div class="form-grid">
					<label>Coste Commander (DM)<input type="number" min="0" bind:value={settings.commander_cost} /></label>
					<label>Días de Commander<input type="number" min="1" bind:value={settings.commander_days} /></label>
					<label>Coste cosmético (DM)<input type="number" min="0" bind:value={settings.cosmetic_cost} /></label>
					<label>Objetivo Sector Cero<input type="number" min="1" bind:value={settings.sector_zero_target} /></label>
					<label>Días de asedio<input type="number" min="1" bind:value={settings.sector_zero_siege_days} /></label>
				</div>
			</section>

			<section class="panel">
				<div class="panel-head"><h2>Comerciante, foro y cronjobs</h2></div>
				<div class="form-grid">
					<label>URL del foro<input bind:value={settings.forum_url} /></label>
					<label>Coste DM comerciante<input type="number" min="0" bind:value={settings.darkmatter_cost_trader} /></label>
					<label>Naves comerciables<input bind:value={settings.trade_allowed_ships} /></label>
					<label>Comisión (%)<input type="number" min="0" max="100" bind:value={settings.trade_charge} /></label>
					<label>Días para email inactivo<input type="number" min="1" bind:value={settings.del_user_sendmail} /></label>
					<label>Recompensa referido (DM)<input type="number" min="0" bind:value={settings.ref_bonus} /></label>
					<label>Puntos mínimos referido<input type="number" min="0" bind:value={settings.ref_minpoints} /></label>
				</div>
				<div class="row" style="margin-top: 0.75rem;">
					<label class="check"><input type="checkbox" bind:checked={settings.mail_active} /> Email inactivo activo</label>
					<label class="check"><input type="checkbox" bind:checked={settings.ref_active} /> Referidos activos</label>
				</div>
			</section>

			<details class="panel config-extra" open>
				<summary>Universo, acceso y protección (config original)</summary>
				<div class="form-grid" style="margin-top: var(--s3);">
					<label>Universo<input bind:value={settings.uni_name} /></label>
					<label>Nombre del juego<input bind:value={settings.game_name} /></label>
					<label>Idioma<input bind:value={settings.lang} maxlength="2" /></label>
					<label>Motivo de cierre<input bind:value={settings.close_reason} /></label>
					<label>Máx. galaxia<input type="number" min="1" max="9" bind:value={settings.max_galaxy} /></label>
					<label>Máx. sistema<input type="number" min="1" bind:value={settings.max_system} /></label>
					<label>Máx. planetas por jugador<input type="number" min="1" max="15" bind:value={settings.max_planets} /></label>
					<label>Campos iniciales<input type="number" min="1" bind:value={settings.initial_fields} /></label>
					<label>Factor diámetro planetario<input type="number" step="0.1" min="0.1" bind:value={settings.planet_factor} /></label>
					<label>Duración vacaciones (s)<input type="number" min="0" bind:value={settings.vmode_min_time} /></label>
					<label>Protección novatos: minutos<input type="number" min="0" bind:value={settings.noobprotectiontime} /></label>
					<label>Protección novatos: multiplicador<input type="number" min="1" bind:value={settings.noobprotectionmulti} /></label>
					<label>Factor silo de misiles<input type="number" step="0.1" min="0" bind:value={settings.silo_factor} /></label>
					<label>Máx. misiones DM / día<input type="number" min="0" bind:value={settings.max_dm_missions} /></label>
					<label>Máx. flotas por ACS<input type="number" min="1" bind:value={settings.max_fleets_per_acs} /></label>
				</div>
				<div class="row" style="margin-top: 0.75rem; flex-wrap: wrap;">
					<label class="check"><input type="checkbox" bind:checked={settings.game_disable} /> Servidor cerrado</label>
					<label class="check"><input type="checkbox" bind:checked={settings.adm_attack} /> Administradores atacables</label>
					<label class="check"><input type="checkbox" bind:checked={settings.overview_newsframe} /> Marco de noticias</label>
					<label class="check"><input type="checkbox" bind:checked={settings.debris_moon} /> Formación de lunas por escombros</label>
					<label class="check"><input type="checkbox" bind:checked={settings.noobprotection} /> Protección de novatos</label>
				</div>
			</details>

			<details class="panel config-extra">
				<summary>Colas, producción y economía (config original)</summary>
				<div class="form-grid" style="margin-top: var(--s3);">
					<label>Ingreso base energía<input type="number" min="0" bind:value={settings.energy_basic_income} /></label>
					<label>Metal inicial<input type="number" min="0" bind:value={settings.metal_start} /></label>
					<label>Cristal inicial<input type="number" min="0" bind:value={settings.crystal_start} /></label>
					<label>Deuterio inicial<input type="number" min="0" bind:value={settings.deuterium_start} /></label>
					<label>Materia oscura inicial<input type="number" min="0" bind:value={settings.darkmatter_start} /></label>
					<label>Máx. cola edificios<input type="number" min="1" bind:value={settings.max_elements_build} /></label>
					<label>Máx. cola investigaciones<input type="number" min="1" bind:value={settings.max_elements_tech} /></label>
					<label>Máx. cola astillero<input type="number" min="1" bind:value={settings.max_elements_ships} /></label>
					<label>Máx. unidades por orden<input type="number" min="1" bind:value={settings.max_fleet_per_build} /></label>
					<label>Factor universidad (%)<input type="number" step="0.1" min="0" max="99" bind:value={settings.factor_university} /></label>
					<label>Escombros flotas (%)<input type="number" step="1" min="0" max="100" bind:value={settings.fleet_cdr} /></label>
					<label>Escombros defensas (%)<input type="number" step="1" min="0" max="100" bind:value={settings.defs_cdr} /></label>
				</div>
			</details>

			<details class="panel config-extra">
				<summary>Mensajes, chat, limpieza y requisitos</summary>
				<div class="form-grid" style="margin-top: var(--s3);">
					<label>Borrado mensajes (0=leídos, 1=todos)<input type="number" min="0" max="1" bind:value={settings.message_delete_behavior} /></label>
					<label>Días retención mensajes<input type="number" min="1" bind:value={settings.message_delete_days} /></label>
					<label>Días retención eventos/flotas<input type="number" min="1" bind:value={settings.del_oldstuff} /></label>
					<label>Nombre del bot de chat<input bind:value={settings.chat_botname} /></label>
					<label>Máx. referidos por jugador<input type="number" min="0" bind:value={settings.ref_max_referals} /></label>
					<label>Puntos mínimos para fundar alianza<input type="number" min="0" bind:value={settings.alliance_create_min_points} /></label>
				</div>
				<div class="row" style="margin-top: 0.75rem; flex-wrap: wrap;">
					<label class="check"><input type="checkbox" bind:checked={settings.chat_closed} /> Chat cerrado</label>
					<label class="check"><input type="checkbox" bind:checked={settings.chat_allowchan} /> Permitir canales privados</label>
					<label class="check"><input type="checkbox" bind:checked={settings.chat_allowmes} /> Permitir enviar mensajes</label>
					<label class="check"><input type="checkbox" bind:checked={settings.chat_logmessage} /> Registrar mensajes</label>
				</div>
			</details>
			<details class="panel config-extra">
				<summary>Correo SMTP y recuperación de clave (Mail.class.php)</summary>
				<div class="form-grid" style="margin-top: var(--s3);">
					<label>Remitente<input bind:value={settings.smtp_sendmail} /></label>
					<label>Host SMTP<input bind:value={settings.smtp_host} /></label>
					<label>Puerto SMTP<input type="number" min="0" max="65535" bind:value={settings.smtp_port} /></label>
					<label>Usuario SMTP<input bind:value={settings.smtp_user} /></label>
					<label>Contraseña SMTP<input type="password" bind:value={settings.smtp_pass} /></label>
					<label>Cifrado<select bind:value={settings.smtp_ssl}><option value="">Ninguno</option><option value="tls">STARTTLS</option><option value="ssl">SSL/TLS</option></select></label>
					<label>Ruta sendmail<input bind:value={settings.smail_path} /></label>
					<label>Modo envío (0=sendmail, 1=SMTP)<input type="number" min="0" max="1" bind:value={settings.mail_use} /></label>
					<label>Puntos por unidad (stat_settings)<input type="number" min="1" bind:value={settings.stat_settings} /></label>
					<label>Visibilidad estadísticas (0=todos, 1/2=ocultar staff)<input type="number" min="0" max="2" bind:value={settings.stat} /></label>
					<label>Nivel a ocultar en stats<input type="number" min="0" bind:value={settings.stat_level} /></label>
				</div>
			</details>

			<details class="panel config-extra">
				<summary>Módulos del juego (43 banderas del original)</summary>
				<div class="module-grid">
					{#each moduleNames as name, i (i)}
						<label class="check"><input type="checkbox" bind:checked={modules[i]} /> #{i} {name}</label>
					{/each}
				</div>
			</details>
		</div>
		<div class="row" style="margin-top: 1rem;">
			<button type="button" disabled={busy} onclick={save}>{busy ? 'Aplicando…' : 'Guardar y aplicar en vivo'}</button>
		</div>

	{:else if tab === 'users'}
		<section class="panel">
			<div class="panel-head"><h2>Comandantes registrados</h2><span class="badge">{users.length}</span></div>
			<div style="overflow-x: auto;">
				<table>
					<thead><tr><th>ID</th><th>Usuario</th><th>Email</th><th>Rango</th><th>Planetas</th><th>Estado</th><th>Acción</th></tr></thead>
					<tbody>
						{#each users as u (u.id)}
							<tr>
								<td class="mono muted">{u.id}</td>
								<td>{u.username}</td>
								<td class="muted">{u.email}</td>
								<td class="badge">{u.auth_level >= 2 ? 'ADMIN' : u.auth_level === 1 ? 'MOD' : 'JUGADOR'}</td>
								<td class="mono">{u.planet_count}</td>
								<td>{u.banned ? 'Suspendido' : 'Activo'}</td>
								<td>
									{#if u.username !== 'admin'}
										<button class="secondary" onclick={() => toggleBan(u)}>{u.banned ? 'Reactivar' : 'Suspender'}</button>
									{/if}
								</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
		</section>
	{:else if tab === 'tools'}
		<div class="grid two-col">
			<section class="panel">
				<div class="panel-head"><h2>Entrega de recursos (Giveaway)</h2></div>
				<div class="form-grid">
					<label>IDs de jugadores (separados por coma)<input bind:value={giveUser} placeholder="3, 7, 12" /></label>
					<label>Metal<input type="number" min="0" bind:value={giveMetal} /></label>
					<label>Cristal<input type="number" min="0" bind:value={giveCrystal} /></label>
					<label>Deuterio<input type="number" min="0" bind:value={giveDeuterium} /></label>
					<label>Materia oscura<input type="number" min="0" bind:value={giveDM} /></label>
				</div>
				<button style="margin-top: 0.75rem;" disabled={busy} onclick={giveaway}>Entregar</button>
			</section>
			<section class="panel">
				<div class="panel-head"><h2>Mensaje masivo</h2></div>
				<div class="stack">
					<label>Asunto<input bind:value={massSubject} /></label>
					<label>Mensaje<textarea bind:value={massBody} rows="4"></textarea></label>
					<button disabled={busy} onclick={sendMassMessage}>Enviar a todos</button>
				</div>
			</section>
			<section class="panel">
				<div class="panel-head"><h2>Flotas en vuelo</h2><span class="badge">{toolsFleets.length}</span></div>
				{#if toolsFleets.length === 0}<p class="muted">Sin flotas activas.</p>
				{:else}
					<div style="overflow-x: auto;">
						<table>
							<thead><tr><th>ID</th><th>Comandante</th><th>Misión</th><th>Destino</th><th>Llegada</th><th></th></tr></thead>
							<tbody>
								{#each toolsFleets as f (f.id)}
									<tr>
										<td class="mono">{f.id}</td><td>{f.username}</td><td class="mono">{f.mission}</td>
										<td class="mono">[{f.galaxy}:{f.system}:{f.position}]</td>
										<td class="muted">{new Date(f.arrival_at).toLocaleString('es-ES')}</td>
										<td><button class="danger" disabled={busy} onclick={() => cancelFleet(f.id)}>Cancelar</button></td>
									</tr>
								{/each}
							</tbody>
						</table>
					</div>
				{/if}
			</section>
			<section class="panel">
				<div class="panel-head"><h2>Cronjobs y registro</h2><span class="badge">{toolsLogs.length} eventos</span></div>
				<div class="row" style="margin-bottom: 0.75rem;">
					<button class="secondary" disabled={busy} onclick={() => runCron('daily')}>Ejecutar Daily</button>
					<button class="secondary" disabled={busy} onclick={() => runCron('clean')}>Ejecutar Cleaner</button>
					<button class="secondary" disabled={busy} onclick={() => loadTools().catch((e) => (error = String(e)))}>Actualizar</button>
				</div>
				<div class="stack" style="max-height: 320px; overflow-y: auto;">
					{#each toolsLogs.slice(0, 40) as log (log.id)}
						<p class="muted small mono">#{log.id} · u{log.user_id} · {log.type} · intentos {log.attempts} · {new Date(log.due_at).toLocaleString('es-ES')}</p>
					{/each}
				</div>
			</section>
			<section class="panel">
				<div class="panel-head"><h2>Universos aislados</h2><span class="badge">{universes.length}</span></div>
				<div class="form-grid">
					<label>ID (2-99)<input type="number" min="2" max="99" bind:value={newUniID} /></label>
					<label>Nombre<input bind:value={newUniName} maxlength="32" /></label>
				</div>
				<div class="row" style="margin-top: 0.75rem; flex-wrap: wrap;">
					<button class="secondary" disabled={busy} onclick={createUniverse}>Crear universo (BD propia)</button>
					{#each universes as u (u.id)}<span class="badge">#{u.id} {u.name} {u.prefix || '(principal)'}</span>{/each}
				</div>
			</section>
		</div>
	{/if}
</div>

<style>
	.shell { max-width: 1180px; margin: 0 auto; padding: var(--s4); display: flex; flex-direction: column; gap: var(--s4); }
	.topbar { display: flex; justify-content: space-between; align-items: center; gap: var(--s3); flex-wrap: wrap; }
	.eyebrow { margin: 0; font-size: 0.7rem; letter-spacing: 0.25em; color: var(--amber); }
	.tabs { display: flex; gap: var(--s2); padding: var(--s2); }
	.tabs button { background: transparent; border-color: transparent; color: var(--muted); }
	.tabs button.active { background: var(--amber-dim); border-color: rgba(245, 185, 66, 0.45); color: var(--text); }
	.grid.two-col { display: grid; grid-template-columns: 1fr; gap: var(--s4); }
	@media (min-width: 900px) { .grid.two-col { grid-template-columns: 1fr 1fr; } }
	.config-extra { grid-column: 1 / -1; }
	.config-extra summary { cursor: pointer; font-weight: 600; letter-spacing: 0.08em; text-transform: uppercase; color: var(--accent); }
	.module-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(160px, 1fr)); gap: 0.3rem var(--s3); margin-top: var(--s3); }
	label { display: flex; flex-direction: column; gap: var(--s2); font-size: 0.75rem; text-transform: uppercase; letter-spacing: 0.08em; color: var(--muted); }
	label.check { flex-direction: row; align-items: center; text-transform: none; letter-spacing: 0; }
	.form-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(160px, 1fr)); gap: var(--s3); align-items: end; }
	textarea { padding: 0.5rem 0.65rem; border: 1px solid var(--border); border-radius: var(--radius-sm); background: rgba(6, 12, 24, 0.8); color: var(--text); resize: vertical; }
	table { width: 100%; border-collapse: collapse; font-size: 0.88rem; }
	th, td { text-align: left; padding: var(--s2) var(--s3); border-bottom: 1px solid var(--border); }
	th { font-size: 0.72rem; text-transform: uppercase; letter-spacing: 0.08em; color: var(--muted); }
	.notice { padding: var(--s2) var(--s4); border-radius: var(--radius-sm); border: 1px solid rgba(52, 211, 153, 0.4); background: rgba(52, 211, 153, 0.1); color: #a7f3d0; margin: 0; }
	.kpi-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(220px, 1fr)); gap: var(--s3); }
	.kpi { display: flex; flex-direction: column; gap: 0.2rem; }
	.kpi .k { font-size: 0.72rem; letter-spacing: 0.08em; text-transform: uppercase; color: var(--muted); }
	.kpi strong { font-size: 1.55rem; color: var(--accent); }
	.stat-rows { display: flex; flex-direction: column; gap: var(--s2); font-size: 0.88rem; }
	.stat-rows > div { display: flex; justify-content: space-between; gap: var(--s3); padding-bottom: var(--s2); border-bottom: 1px solid var(--border); }
	.stat-rows > div:last-child { border-bottom: none; padding-bottom: 0; }
	.gal-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(240px, 1fr)); gap: var(--s2) var(--s4); }
	.gal-row { display: grid; grid-template-columns: 32px 1fr 78px; align-items: center; gap: var(--s2); }
	.gal-bar { height: 8px; border-radius: 999px; background: rgba(148, 163, 184, 0.16); overflow: hidden; }
	.gal-bar span { display: block; height: 100%; background: linear-gradient(90deg, #0284c7, #38bdf8); }
</style>
