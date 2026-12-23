<script lang="ts">
	import { onMount } from 'svelte';
	import { api, setToken, setUniverse, type ServerStatus } from '$lib/api';
	import { flagImage, SUPPORTED_LANGS, type SupportedLang } from '$lib/i18n';
	import { planetImage } from '$lib/format';
	import { SAGA_TIMELINE } from '$lib/lore';

	let mode = $state<'login' | 'register' | 'recover'>('login');
	let username = $state('');
	let email = $state('');
	let password = $state('');
	let recoverEmail = $state('');
	let recoverToken = $state('');
	let recoverPassword = $state('');
	let recoverNotice = $state('');
	let registerLang = $state<SupportedLang>('es');
	let error = $state('');
	let loading = $state(false);
	let status = $state<ServerStatus | null>(null);
	let universes = $state<{ id: number; name: string; prefix: string }[]>([]);
	const baseApi = import.meta.env.VITE_API_URL ?? 'http://localhost:8080';

	onMount(() => {
		api<ServerStatus>('/api/status').then((s) => (status = s)).catch(() => {});
		fetch(`${baseApi}/api/universes`).then((r) => r.json()).then((u) => (universes = u)).catch(() => {});
	});

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		error = '';
		loading = true;
		try {
			if (mode === 'register') {
				await api('/api/auth/register', {
					method: 'POST',
					body: JSON.stringify({ username, email, password, lang: registerLang })
				});
			}
			const response = await api<{ token: string }>('/api/auth/login', {
				method: 'POST',
				body: JSON.stringify({ username, password })
			});
			setToken(response.token);
			location.href = '/game';
		} catch (err) {
			error = err instanceof Error ? err.message : String(err);
		} finally {
			loading = false;
		}
	}
	async function requestRecovery(event: SubmitEvent) {
		event.preventDefault();
		error = ''; recoverNotice = ''; loading = true;
		try {
			const res = await api<{ message: string; dev_token?: string }>('/api/auth/lostpassword', {
				method: 'POST', body: JSON.stringify({ email: recoverEmail })
			});
			recoverNotice = res.message + (res.dev_token ? ` · Token de desarrollo: ${res.dev_token}` : '');
			if (res.dev_token) recoverToken = res.dev_token;
		} catch (err) {
			error = err instanceof Error ? err.message : String(err);
		} finally { loading = false; }
	}
	async function resetPassword(event: SubmitEvent) {
		event.preventDefault();
		error = ''; recoverNotice = ''; loading = true;
		try {
			await api('/api/auth/resetpassword', {
				method: 'POST', body: JSON.stringify({ token: recoverToken, password: recoverPassword })
			});
			mode = 'login'; username = ''; password = recoverPassword;
			recoverNotice = 'Clave restablecida. Ya puedes entrar.';
		} catch (err) {
			error = err instanceof Error ? err.message : String(err);
		} finally { loading = false; }
	}
</script>

<svelte:head><title>2MOONS · Second Genesis — Consola Orbital</title></svelte:head>

<main class="hero">
	<div class="starfield" aria-hidden="true"></div>
	<div class="grid-lines" aria-hidden="true"></div>
	<img src={planetImage(false, 2, 3)} alt="" class="hero-planet" aria-hidden="true" />
	<div class="orbit-ring" aria-hidden="true"></div>
	<img src="/images/orbital-dock.svg" alt="" class="dock" aria-hidden="true" />

	<div class="content">
		<section class="story">
			<p class="eyebrow">{status?.era ?? 'ERA I · DESPERTAR'} · CANAL ESTELAR ACTIVO</p>
			<h1>2MOONS</h1>
			<div class="subtitle"><span></span>SECOND GENESIS<span></span></div>
			<p class="tagline">
				Un viejo imperio cayó en el silencio del vacío. Ahora las órbitas se abren de nuevo:
				<strong>excava mundos, forja flotas y decide el destino de la galaxia.</strong>
			</p>

			<div class="telemetry" aria-label="Estado del servidor">
				<div><span class="k">COMANDANTES</span><span class="v mono">{status?.players ?? '—'}</span></div>
				<div><span class="k">MUNDOS</span><span class="v mono">{status?.planets ?? '—'}</span></div>
				<div><span class="k">ALIANZAS</span><span class="v mono">{status?.alliances ?? '—'}</span></div>
			</div>
			{#if status?.news_text}
				<p class="news">«{status.news_text}»</p>
			{/if}
		</section>

		<section class="panel access" aria-label="Acceso al juego">
			<div class="corner tl" aria-hidden="true"></div>
			<div class="corner br" aria-hidden="true"></div>
			<p class="access-label">IDENTIFICACIÓN DE COMANDANTE</p>
			<div class="tabs" role="tablist" aria-label="Modo de acceso">
				<button type="button" role="tab" aria-selected={mode === 'login'} class:active={mode === 'login'} onclick={() => { mode = 'login'; error = ''; }}>Entrar</button>
				<button type="button" role="tab" aria-selected={mode === 'register'} class:active={mode === 'register'} onclick={() => { mode = 'register'; error = ''; }}>Alistarse</button>
				<button type="button" role="tab" aria-selected={mode === 'recover'} class:active={mode === 'recover'} onclick={() => { mode = 'recover'; error = ''; recoverNotice = ''; }}>Recuperar clave</button>
			</div>

			{#if mode === 'recover'}
				<form onsubmit={requestRecovery} class="stack">
					<label><span>Correo de la cuenta</span><input bind:value={recoverEmail} type="email" placeholder="tu@correo.com" required /></label>
					<button type="submit" class="launch" disabled={loading}>Enviar token de recuperación</button>
				</form>
				<form onsubmit={resetPassword} class="stack" style="margin-top: 0.75rem;">
					<label><span>Token recibido</span><input bind:value={recoverToken} placeholder="Token de 64 caracteres" required /></label>
					<label><span>Nueva clave</span><input bind:value={recoverPassword} type="password" placeholder="Mínimo 8 caracteres" minlength="8" required /></label>
					<button type="submit" class="launch" disabled={loading}>Restablecer clave</button>
				</form>
				{#if recoverNotice}<p class="notice" role="status">{recoverNotice}</p>{/if}
				{#if error}<p class="error-box" role="alert">{error}</p>{/if}
			{:else}
			<form onsubmit={submit} class="stack">
				<label><span>Indicativo</span><input bind:value={username} placeholder="Tu nombre de comandante" required autocomplete="username" /></label>
				{#if mode === 'register'}
					<label><span>Canal de comunicación</span><input bind:value={email} type="email" placeholder="tu@correo.com" required autocomplete="email" /></label>
					<div class="lang-row" aria-label="Idioma de la cuenta">
						{#each SUPPORTED_LANGS as l (l)}
							<button type="button" class:active={registerLang === l} title={l.toUpperCase()} onclick={() => (registerLang = l)}>
								<img src={flagImage(l)} alt={l.toUpperCase()} />
							</button>
						{/each}
					</div>
				{/if}
				<label><span>Clave de acceso</span><input bind:value={password} type="password" placeholder="••••••••" required minlength={mode === 'register' ? 8 : undefined} autocomplete={mode === 'register' ? 'new-password' : 'current-password'} /></label>
				{#if error}<p class="error-box" role="alert">{error}</p>{/if}
				{#if recoverNotice}<p class="notice" role="status">{recoverNotice}</p>{/if}
				<button type="submit" class="launch" disabled={loading}>
					{loading ? 'Sincronizando órbita…' : mode === 'login' ? 'Iniciar sesión' : 'Registrar comandante'}
				</button>
			</form>
			{/if}
			<p class="footnote">PROTOCOLO CIFRADO · JWT · CONEXIÓN EN TIEMPO REAL</p>
			{#if universes.length > 1}
				<div class="lang-row" aria-label="Universos" style="justify-content: center; margin-top: 0.5rem;">
					{#each universes as u (u.id)}
						<button type="button" disabled={u.id === (Number(localStorage.getItem('universe') ?? '1'))}
							onclick={() => { setUniverse(u.id); location.reload(); }}>{u.name}</button>
					{/each}
				</div>
			{/if}
		</section>
	</div>

	<section class="saga-strip" aria-label="Crónica de Second Genesis">
		{#each SAGA_TIMELINE as stage (stage.index)}
			<article class="saga-card">
				<p class="saga-meta mono">{stage.index} · {stage.era}</p>
				<h2>{stage.title}</h2>
				<p>{stage.summary}</p>
			</article>
		{/each}
	</section>
</main>

<style>
	.hero {
		position: relative;
		min-height: 100vh;
		overflow: hidden;
		display: flex;
		flex-direction: column;
		justify-content: center;
		gap: var(--s6);
		padding: var(--s5);
		isolation: isolate;
		background:
			linear-gradient(115deg, rgba(4, 9, 20, 0.9), rgba(6, 14, 28, 0.68)),
			url('/images/art/hero_space_command.jpg') center / cover no-repeat;
	}
	.starfield {
		position: absolute;
		inset: 0;
		z-index: -3;
		background:
			radial-gradient(1.5px 1.5px at 12% 22%, #fff, transparent),
			radial-gradient(1px 1px at 32% 68%, #bae6fd, transparent),
			radial-gradient(2px 2px at 76% 18%, #fff, transparent),
			radial-gradient(1px 1px at 88% 64%, #fde68a, transparent),
			radial-gradient(1px 1px at 55% 84%, #fff, transparent);
		background-size: 420px 340px;
		opacity: 0.65;
		animation: twinkle 7s ease-in-out infinite alternate;
	}
	.grid-lines {
		position: absolute;
		inset: 0;
		z-index: -2;
		background-image:
			linear-gradient(rgba(56, 189, 248, 0.055) 1px, transparent 1px),
			linear-gradient(90deg, rgba(56, 189, 248, 0.055) 1px, transparent 1px);
		background-size: 64px 64px;
		mask-image: radial-gradient(ellipse at 50% 45%, #000 35%, transparent 85%);
	}
	.hero-planet {
		position: absolute;
		right: -14vw;
		top: 50%;
		transform: translateY(-50%);
		width: clamp(420px, 68vw, 980px);
		z-index: -1;
		opacity: 0.92;
		filter: drop-shadow(0 0 80px rgba(56, 189, 248, 0.28));
		animation: float 18s ease-in-out infinite alternate;
	}
	.orbit-ring {
		position: absolute;
		right: -10vw;
		top: 50%;
		width: clamp(520px, 82vw, 1200px);
		height: clamp(160px, 24vw, 330px);
		transform: translateY(-50%) rotate(-16deg);
		border: 1px solid rgba(125, 211, 252, 0.22);
		border-radius: 50%;
		box-shadow: 0 0 40px rgba(56, 189, 248, 0.08) inset;
		z-index: -1;
		pointer-events: none;
	}
	.dock {
		position: absolute;
		left: -6vw;
		bottom: -4vh;
		width: min(78vw, 1100px);
		z-index: -1;
		opacity: 0.55;
		mask-image: linear-gradient(90deg, #000, #000 55%, transparent);
		animation: drift 26s ease-in-out infinite alternate;
	}

	.content {
		width: min(1240px, 100%);
		margin: 0 auto;
		display: grid;
		grid-template-columns: 1fr;
		align-items: center;
		gap: var(--s6);
	}
	.eyebrow {
		display: flex;
		align-items: center;
		gap: var(--s2);
		margin: 0 0 var(--s4);
		font-size: 0.74rem;
		letter-spacing: 0.3em;
		color: var(--accent);
	}
	.pulse {
		width: 8px; height: 8px; border-radius: 50%;
		background: var(--ok); box-shadow: 0 0 14px var(--ok);
		animation: pulse 2.2s ease-in-out infinite;
	}
	h1 {
		font-size: clamp(3.4rem, 10vw, 7.2rem);
		line-height: 0.92;
		letter-spacing: 0.04em;
		background: linear-gradient(180deg, #ffffff 20%, #7dd3fc 75%, #0284c7 100%);
		-webkit-background-clip: text;
		background-clip: text;
		color: transparent;
		filter: drop-shadow(0 8px 26px rgba(56, 189, 248, 0.25));
	}
	.subtitle {
		display: flex;
		align-items: center;
		gap: var(--s3);
		margin-top: var(--s2);
		font-size: clamp(0.85rem, 2vw, 1.25rem);
		letter-spacing: 0.45em;
		color: var(--amber);
		text-shadow: 0 0 24px rgba(245, 185, 66, 0.35);
	}
	.subtitle span { height: 1px; width: clamp(20px, 6vw, 70px); background: linear-gradient(90deg, var(--amber), transparent); }
	.subtitle span:last-child { transform: scaleX(-1); }
	.tagline { max-width: 52ch; margin: var(--s5) 0; color: #cbd5e1; font-size: 1.02rem; }
	.tagline strong { color: var(--text); font-weight: 600; }
	.telemetry { display: flex; gap: var(--s3); flex-wrap: wrap; }
	.telemetry div {
		min-width: 118px;
		padding: var(--s3) var(--s4);
		border: 1px solid var(--border);
		border-radius: var(--radius-sm);
		background: rgba(8, 17, 32, 0.7);
		display: flex; flex-direction: column; gap: 0.15rem;
		backdrop-filter: blur(6px);
	}
	.telemetry .k { font-size: 0.64rem; letter-spacing: 0.18em; color: var(--muted); }
	.telemetry .v { font-size: 1.4rem; color: var(--accent); }
	.news { margin-top: var(--s4); font-size: 0.85rem; font-style: italic; color: var(--muted); max-width: 52ch; }

	.access {
		position: relative;
		max-width: 430px;
		width: 100%;
		margin: 0 auto;
		padding: var(--s5);
		background: rgba(9, 17, 32, 0.88);
		border-color: var(--border-strong);
		box-shadow: 0 24px 70px rgba(0, 0, 0, 0.6), 0 0 50px rgba(56, 189, 248, 0.08) inset;
	}
	.corner { position: absolute; width: 22px; height: 22px; border-color: var(--accent); border-style: solid; }
	.corner.tl { top: -1px; left: -1px; border-width: 2px 0 0 2px; border-top-left-radius: var(--radius); }
	.corner.br { bottom: -1px; right: -1px; border-width: 0 2px 2px 0; border-bottom-right-radius: var(--radius); }
	.access-label { margin: 0 0 var(--s3); font-size: 0.68rem; letter-spacing: 0.25em; color: var(--amber); }
	.tabs { display: grid; grid-template-columns: 1fr 1fr; gap: var(--s2); margin-bottom: var(--s4); }
	.tabs button { background: transparent; border-color: var(--border); color: var(--muted); }
	.tabs button.active { background: var(--accent-dim); border-color: var(--accent); color: var(--text); }
	label { display: flex; flex-direction: column; gap: var(--s2); font-size: 0.72rem; letter-spacing: 0.1em; text-transform: uppercase; color: var(--muted); }
	.launch {
		width: 100%;
		margin-top: var(--s2);
		padding: 0.75rem;
		font-weight: 600;
		letter-spacing: 0.06em;
		text-transform: uppercase;
		background: linear-gradient(90deg, #0284c7, #38bdf8);
		border-color: #7dd3fc;
		color: #04121f;
		box-shadow: 0 0 24px rgba(56, 189, 248, 0.25);
	}
	.launch:hover:not(:disabled) { background: linear-gradient(90deg, #0ea5e9, #7dd3fc); box-shadow: 0 0 34px rgba(56, 189, 248, 0.45); }
	.footnote { margin: var(--s4) 0 0; text-align: center; font-size: 0.62rem; letter-spacing: 0.18em; color: var(--muted); }
	.lang-row { display: flex; gap: 0.3rem; flex-wrap: wrap; }
	.lang-row button { padding: 0.15rem 0.25rem; background: transparent; border-color: var(--border); }
	.lang-row button.active { border-color: var(--accent); box-shadow: 0 0 8px rgba(56,189,248,.35); }
	.lang-row img { width: 20px; height: 14px; object-fit: cover; border-radius: 2px; }

	@keyframes twinkle { from { opacity: 0.45; } to { opacity: 0.8; } }
	@keyframes pulse { 0%, 100% { opacity: 1; } 50% { opacity: 0.35; } }
	@keyframes float { from { transform: translateY(-52%); } to { transform: translateY(-48%); } }
	@keyframes drift { from { transform: translateX(0); } to { transform: translateX(30px); } }

	.saga-strip {
		width: min(1240px, 100%);
		margin: 0 auto;
		display: grid;
		grid-template-columns: 1fr;
		gap: var(--s3);
	}
	.saga-card {
		padding: var(--s4);
		border: 1px solid var(--border);
		border-radius: var(--radius-sm);
		background: rgba(8, 17, 32, 0.78);
		backdrop-filter: blur(6px);
	}
	.saga-meta { margin: 0 0 var(--s1); font-size: 0.72rem; letter-spacing: 0.08em; color: var(--amber); }
	.saga-card h2 { margin: 0 0 var(--s2); font-size: 1.05rem; color: var(--text); }
	.saga-card p:last-child { margin: 0; font-size: 0.88rem; color: var(--muted); }

	@media (min-width: 960px) {
		.content { grid-template-columns: 1.15fr 0.85fr; gap: var(--s6); }
		.access { margin: 0 0 0 auto; }
		.saga-strip { grid-template-columns: repeat(3, 1fr); }
	}
</style>
