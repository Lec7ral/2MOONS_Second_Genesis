<script lang="ts">
	import { onMount } from 'svelte';
	import { api, getToken, type AllianceChatMessage, type AllianceDetail, type AllianceSummary, type Me } from '$lib/api';
	import { bbcodeToHtml } from '$lib/bbcode';

	const permissionList = [
		{ value: 1, name: 'Invitar', icon: 'MANAGEAPPLY' },
		{ value: 2, name: 'Expulsar', icon: 'KICK' },
		{ value: 4, name: 'Rangos', icon: 'RANKS' },
		{ value: 8, name: 'Chat', icon: 'ROUNDMAIL' },
		{ value: 16, name: 'Diplomacia', icon: 'DIPLOMATIC' }
	];

	let me = $state<Me | null>(null);
	let alliances = $state<AllianceSummary[]>([]);
	let detail = $state<AllianceDetail | null>(null);
	let chat = $state<AllianceChatMessage[]>([]);
	type AllianceRequest = { id: number; user_id: number; username: string; text: string; created_at: string };
	let requests = $state<AllianceRequest[]>([]);
	let applyTarget = $state(0);
	let applyText = $state('');
	let settingsRequest = $state('');
	let settingsNotAllow = $state(false);
	let settingsMinPoints = $state(0);
	let settingsMaxMembers = $state(20);
	type DiplomacyPact = {
		id: number; alliance_id: number; alliance_name: string; alliance_tag: string;
		level: number; level_name: string; accept: boolean; outgoing: boolean; text: string;
	};
	let diplomacy = $state<DiplomacyPact[]>([]);
	let dipTarget = $state(0);
	let dipLevel = $state(4);
	let dipText = $state('');
	let error = $state('');
	let notice = $state('');

	let newTag = $state('');
	let newName = $state('');
	let rankName = $state('');
	let selectedPermissions = $state<number[]>([]);
	let chatMessage = $state('');

	async function run(action: () => Promise<void>): Promise<void> {
		error = '';
		notice = '';
		try {
			await action();
		} catch (err) {
			error = err instanceof Error ? err.message : String(err);
		}
	}

	async function load(): Promise<void> {
		me = await api<Me>('/api/me');
		alliances = await api<AllianceSummary[]>('/api/alliances');
		if (me.alliance_id) await loadDetail(me.alliance_id);
		else { detail = null; chat = []; }
	}
	async function loadDetail(id: number): Promise<void> {
		detail = await api<AllianceDetail>(`/api/alliances/${id}`);
		chat = await api<AllianceChatMessage[]>(`/api/alliances/${id}/chat`);
		settingsRequest = detail.ally_request;
		settingsNotAllow = detail.ally_request_notallow;
		settingsMinPoints = detail.ally_request_min_points;
		settingsMaxMembers = detail.ally_max_members;
		await loadDiplomacy(id);
		await loadRequests(id);
	}
	async function loadRequests(id: number): Promise<void> {
		try { requests = await api<AllianceRequest[]>(`/api/alliances/${id}/requests`); }
		catch { requests = []; }
	}
	let canInvite = $derived(
		!!detail && !!me && (me.id === detail.owner_id ||
			((detail.ranks.find((r) => r.id === me?.alliance_rank_id)?.permissions ?? 0) & 1) !== 0)
	);
	async function applyAlliance(): Promise<void> {
		if (!applyTarget) return;
		await run(async () => {
			await api(`/api/alliances/${applyTarget}/apply`, {
				method: 'POST', body: JSON.stringify({ text: applyText })
			});
			applyTarget = 0; applyText = '';
			notice = 'Solicitud de ingreso enviada';
		});
	}
	async function requestAction(id: number, action: 'accept' | 'reject'): Promise<void> {
		if (!detail) return;
		await run(async () => {
			await api(`/api/alliances/${detail!.id}/requests/${id}/${action}`, { method: 'POST' });
			notice = action === 'accept' ? 'Comandante admitido' : 'Solicitud rechazada';
			await load();
		});
	}
	async function saveAllianceSettings(): Promise<void> {
		if (!detail) return;
		await run(async () => {
			await api(`/api/alliances/${detail!.id}/settings`, {
				method: 'PUT',
				body: JSON.stringify({
					ally_request: settingsRequest, ally_request_notallow: settingsNotAllow,
					ally_request_min_points: settingsMinPoints, ally_max_members: settingsMaxMembers
				})
			});
			notice = 'Ajustes de alianza guardados';
			await loadDetail(detail!.id);
		});
	}
	async function loadDiplomacy(id: number): Promise<void> {
		const res = await api<{ pacts: DiplomacyPact[] }>(`/api/alliances/${id}/diplomacy`);
		diplomacy = res.pacts;
	}
	let canDiplomacy = $derived(
		!!detail && !!me && (me.id === detail.owner_id ||
			((detail.ranks.find((r) => r.id === me?.alliance_rank_id)?.permissions ?? 0) & 16) !== 0)
	);
	async function createPact(): Promise<void> {
		if (!detail || !dipTarget) return;
		await run(async () => {
			await api(`/api/alliances/${detail!.id}/diplomacy`, {
				method: 'POST', body: JSON.stringify({ target_alliance_id: dipTarget, level: dipLevel, text: dipText })
			});
			dipTarget = 0; dipText = '';
			notice = 'Pacto diplomático enviado';
			await loadDiplomacy(detail!.id);
		});
	}
	async function pactAction(id: number, action: 'accept' | 'reject' | 'delete'): Promise<void> {
		if (!detail) return;
		await run(async () => {
			if (action === 'delete') await api(`/api/alliances/diplomacy/${id}`, { method: 'DELETE' });
			else await api(`/api/alliances/diplomacy/${id}/${action}`, { method: 'POST' });
			notice = 'Pacto actualizado';
			await loadDiplomacy(detail!.id);
		});
	}
	async function createAlliance(): Promise<void> {
		await api('/api/alliances', { method: 'POST', body: JSON.stringify({ tag: newTag, name: newName }) });
		newTag = ''; newName = ''; notice = 'Alianza fundada';
		await load();
	}
	async function join(id: number): Promise<void> {
		await api(`/api/alliances/${id}/join`, { method: 'POST' });
		notice = 'Te has unido a la alianza';
		await load();
	}
	async function leave(): Promise<void> {
		if (!detail) return;
		await api(`/api/alliances/${detail.id}/leave`, { method: 'POST' });
		notice = 'Has abandonado la alianza';
		await load();
	}
	function permissionsValue(): number {
		return selectedPermissions.reduce((total, value) => total + value, 0);
	}
	function togglePermission(value: number): void {
		selectedPermissions = selectedPermissions.includes(value)
			? selectedPermissions.filter((v) => v !== value)
			: [...selectedPermissions, value];
	}
	async function createRank(): Promise<void> {
		if (!detail) return;
		await api(`/api/alliances/${detail.id}/ranks`, {
			method: 'POST', body: JSON.stringify({ name: rankName, permissions: permissionsValue() })
		});
		rankName = ''; selectedPermissions = []; notice = 'Rango creado';
		await loadDetail(detail.id);
	}
	async function assignRank(memberID: number, rankID: number): Promise<void> {
		if (!detail) return;
		await api(`/api/alliances/${detail.id}/members/${memberID}/rank`, {
			method: 'POST', body: JSON.stringify({ rank_id: rankID })
		});
		await loadDetail(detail.id);
	}
	async function sendChat(): Promise<void> {
		if (!detail || !chatMessage.trim()) return;
		await api(`/api/alliances/${detail.id}/chat`, { method: 'POST', body: JSON.stringify({ message: chatMessage }) });
		chatMessage = '';
		chat = await api<AllianceChatMessage[]>(`/api/alliances/${detail.id}/chat`);
	}

	onMount(() => {
		if (!getToken()) { location.href = '/'; return; }
		run(load);
	});
</script>

<svelte:head><title>Alianzas · 2MOONS Second Genesis</title></svelte:head>

<div class="shell">
	<header class="panel topbar">
		<div class="row">
			<a href="/game" class="btn secondary">← Consola</a>
			<div>
				<p class="eyebrow">DIPLOMACIA INTERSTELAR</p>
				<h1>Alianzas</h1>
			</div>
		</div>
		<span class="badge">{me?.username ?? ''}</span>
	</header>

	{#if error}<p class="error-box" role="alert">{error}</p>{/if}
	{#if notice}<p class="notice" role="status">{notice}</p>{/if}

	{#if !me}
		<p class="panel">Cargando…</p>
	{:else if !detail}
		<div class="grid two-col">
			<section class="panel">
				<div class="panel-head"><h2>Fundar alianza</h2></div>
				<form class="stack" onsubmit={(e) => { e.preventDefault(); run(createAlliance); }}>
					<label>Etiqueta (2-8 caracteres)<input bind:value={newTag} placeholder="Ej. NOVA" maxlength="8" required /></label>
					<label>Nombre<input bind:value={newName} placeholder="Nombre de la alianza" maxlength="32" required /></label>
					<button type="submit">Fundar</button>
				</form>
			</section>
			<section class="panel">
				<div class="panel-head"><h2>Alianzas existentes</h2><span class="badge">{alliances.length}</span></div>
				{#if alliances.length === 0}<p class="muted">Aún no se ha fundado ninguna alianza.</p>
				{:else}
					<ul class="list">
						{#each alliances as a (a.id)}
							<li>
								<div><span class="tag">[{a.tag}]</span> {a.name}
									<div class="muted small">{a.member_count}/{a.ally_max_members} miembros · fundador {a.owner_name}</div>
									{#if a.ally_request}<div class="muted small">«{a.ally_request}»</div>{/if}
								</div>
								<div class="row">
									<button class="secondary" onclick={() => run(() => join(a.id))}>Unirse</button>
									{#if !a.ally_request_notallow}
										<button class="secondary" onclick={() => { applyTarget = a.id; applyText = ''; }}>Solicitar ingreso</button>
									{/if}
								</div>
							</li>
						{/each}
					</ul>
					{#if applyTarget}
						<form class="stack" style="margin-top: 1rem;" onsubmit={(e) => { e.preventDefault(); applyAlliance(); }}>
							<label>Tu motivación<input bind:value={applyText} maxlength="1000" placeholder="Mensaje al fundador" /></label>
							<button type="submit" class="secondary">Enviar solicitud</button>
						</form>
					{/if}
				{/if}
			</section>
		</div>
	{:else}
		<div class="module-banner">
			<div>
				<p class="eyebrow">ALIANZA REGISTRADA</p>
				<h1>[{detail.tag}] {detail.name}</h1>
				<p class="muted">Fundada por {detail.owner_name}</p>
			</div>
		</div>

		{#if me.id !== detail.owner_id}
			<button class="danger" onclick={() => run(leave)}>Abandonar alianza</button>
		{/if}

		<div class="grid two-col">
			<div class="stack">
				<section class="panel">
					<div class="panel-head"><h2>Miembros</h2><span class="badge">{detail.members.length}</span></div>
					<ul class="list">
						{#each detail.members as member (member.user_id)}
							<li>
								<div>{member.username}<div class="muted small">{member.rank_name || 'Sin rango'}</div></div>
								{#if member.user_id !== detail.owner_id}
									<select
										value={member.rank_id}
										aria-label={`Rango de ${member.username}`}
										onchange={(event) => run(() => assignRank(member.user_id, Number((event.currentTarget as HTMLSelectElement).value)))}
									>
										{#each detail.ranks as rank (rank.id)}<option value={rank.id}>{rank.name}</option>{/each}
									</select>
								{/if}
							</li>
						{/each}
					</ul>
				</section>

				<section class="panel">
					<div class="panel-head"><h2>Rangos</h2><span class="badge">{detail.ranks.length}</span></div>
					<ul class="list compact-list">
						{#each detail.ranks as rank (rank.id)}<li><span>{rank.name}</span><span class="badge mono">{rank.permissions}</span></li>{/each}
					</ul>
					<form class="stack" style="margin-top: 1rem;" onsubmit={(e) => { e.preventDefault(); run(createRank); }}>
						<label>Nuevo rango<input bind:value={rankName} placeholder="Nombre" maxlength="32" /></label>
						<div class="row perms">
							{#each permissionList as p (p.value)}
								<label class="check"><img class="perm-icon" src={`/images/alliance/${p.icon}.png`} alt="" /><input type="checkbox" checked={selectedPermissions.includes(p.value)} onchange={() => togglePermission(p.value)} /> {p.name}</label>
							{/each}
						</div>
						<button type="submit" class="secondary">Crear rango</button>
					</form>
				</section>
			</div>

			<section class="panel chat-panel">
				<div class="panel-head"><h2>Canal seguro</h2><span class="badge live">Cifrado</span></div>
				<div class="messages" role="log" aria-label="Mensajes de alianza">
					{#if chat.length === 0}<p class="muted">Sin mensajes todavía.</p>
					{:else}
						{#each [...chat].reverse() as msg (msg.id)}
							<div class="msg"><b>{msg.username}</b><span>{@html bbcodeToHtml(msg.message)}</span></div>
						{/each}
					{/if}
				</div>
				<form class="row" onsubmit={(e) => { e.preventDefault(); run(sendChat); }}>
					<input bind:value={chatMessage} placeholder="Escribe un mensaje…" maxlength="500" aria-label="Mensaje" style="flex: 1;" />
					<button type="submit">Enviar</button>
				</form>
			</section>

			{#if canInvite}
				<section class="panel" style="grid-column: 1 / -1;">
					<div class="panel-head"><h2>Solicitudes de ingreso</h2><span class="badge">{requests.length}</span></div>
					{#if requests.length === 0}<p class="muted">Sin solicitudes pendientes.</p>
					{:else}
						<ul class="list">
							{#each requests as req (req.id)}
								<li>
									<div>{req.username}<div class="muted small">{req.text || 'Sin mensaje'}</div></div>
									<div class="row">
										<button class="secondary" onclick={() => requestAction(req.id, 'accept')}>Aceptar</button>
										<button class="danger" onclick={() => requestAction(req.id, 'reject')}>Rechazar</button>
									</div>
								</li>
							{/each}
						</ul>
					{/if}
				</section>
			{/if}
			{#if me.id === detail.owner_id}
				<section class="panel" style="grid-column: 1 / -1;">
					<div class="panel-head"><h2>Ajustes de solicitudes</h2></div>
					<form class="stack" onsubmit={(e) => { e.preventDefault(); saveAllianceSettings(); }}>
						<label>Texto visible para solicitantes<input bind:value={settingsRequest} maxlength="1000" /></label>
						<div class="form-grid">
							<label>Puntos mínimos<input type="number" min="0" bind:value={settingsMinPoints} /></label>
							<label>Máximo de miembros<input type="number" min="1" max="500" bind:value={settingsMaxMembers} /></label>
						</div>
						<label class="check"><input type="checkbox" bind:checked={settingsNotAllow} /> No aceptar solicitudes</label>
						<button type="submit" class="secondary">Guardar ajustes</button>
					</form>
				</section>
			{/if}

			<section class="panel" style="grid-column: 1 / -1;">
				<div class="panel-head"><h2>Pactos diplomáticos</h2><span class="badge">{diplomacy.length}</span></div>
				{#if diplomacy.length === 0}<p class="muted">Sin pactos registrados.</p>
				{:else}
					<ul class="list">
						{#each diplomacy as pact (pact.id)}
							<li>
								<div>
									<span class="tag">[{pact.alliance_tag}]</span> {pact.alliance_name} · {pact.level_name}
									<div class="muted small">{pact.accept ? 'En vigor' : pact.outgoing ? 'Propuesta enviada' : 'Propuesta recibida'}{pact.text ? ' · ' + pact.text : ''}</div>
								</div>
								<div class="row">
									{#if canDiplomacy && !pact.accept && !pact.outgoing}
										<button class="secondary" onclick={() => pactAction(pact.id, 'accept')}>Aceptar</button>
										<button class="danger" onclick={() => pactAction(pact.id, 'reject')}>Rechazar</button>
									{:else if canDiplomacy}
										<button class="danger" onclick={() => pactAction(pact.id, 'delete')}>Romper</button>
									{/if}
								</div>
							</li>
						{/each}
					</ul>
				{/if}
				{#if canDiplomacy}
					<form class="stack" style="margin-top: 1rem;" onsubmit={(e) => { e.preventDefault(); createPact(); }}>
						<div class="form-grid">
							<label>Alianza destino
								<select bind:value={dipTarget} required>
									<option value={0}>Selecciona…</option>
									{#each alliances.filter((a) => a.id !== detail?.id) as a (a.id)}
										<option value={a.id}>[{a.tag}] {a.name}</option>
									{/each}
								</select>
							</label>
							<label>Tipo de pacto
								<select bind:value={dipLevel}>
									<option value={1}>Ala</option>
									<option value={2}>Alianza</option>
									<option value={3}>Pacto comercial</option>
									<option value={4}>Pacto de no agresión</option>
									<option value={5}>Guerra</option>
									<option value={6}>Alianza secreta</option>
								</select>
							</label>
						</div>
						<label>Texto / propuesta<input bind:value={dipText} maxlength="500" placeholder="Mensaje a la otra alianza" /></label>
						<button type="submit" class="secondary" disabled={dipTarget === 0}>Proponer pacto</button>
					</form>
				{/if}
			</section>
		</div>
	{/if}
</div>

<style>
	.shell { max-width: 1180px; margin: 0 auto; padding: var(--s4); display: flex; flex-direction: column; gap: var(--s4); }
	.topbar { display: flex; justify-content: space-between; align-items: center; gap: var(--s3); flex-wrap: wrap; }
	.eyebrow { margin: 0; font-size: 0.7rem; letter-spacing: 0.25em; color: var(--amber); }
	.grid.two-col { display: grid; grid-template-columns: 1fr; gap: var(--s4); }
	@media (min-width: 900px) { .grid.two-col { grid-template-columns: 1fr 1fr; } }
	.list { list-style: none; padding: 0; margin: 0; }
	.list li { display: flex; align-items: center; justify-content: space-between; gap: var(--s3); padding: var(--s3) 0; border-top: 1px solid var(--border); }
	.list li:first-child { border-top: 0; }
	.tag { color: var(--amber); font-weight: 600; }
	.small { font-size: 0.78rem; }
	.perms { gap: var(--s3); }
	.check { flex-direction: row; align-items: center; text-transform: none; letter-spacing: 0; font-size: 0.82rem; }
	.perm-icon { width: 18px; height: 18px; object-fit: contain; }
	.chat-panel { display: flex; flex-direction: column; min-height: 420px; }
	.messages { flex: 1; overflow-y: auto; max-height: 420px; background: rgba(2, 6, 23, 0.6); border-radius: var(--radius-sm); padding: var(--s3); margin-bottom: var(--s3); display: flex; flex-direction: column; gap: var(--s2); }
	.msg { display: flex; flex-direction: column; gap: 0.1rem; padding: var(--s2); border-radius: var(--radius-sm); background: var(--surface-2); }
	.msg b { font-size: 0.75rem; color: var(--accent); }
	.notice { padding: var(--s2) var(--s4); border-radius: var(--radius-sm); border: 1px solid rgba(52, 211, 153, 0.4); background: rgba(52, 211, 153, 0.1); color: #a7f3d0; margin: 0; }
</style>
