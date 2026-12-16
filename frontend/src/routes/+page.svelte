<script lang="ts">
	import { api, setToken } from '$lib/api';

	let mode = $state<'login' | 'register'>('login');
	let username = $state('');
	let email = $state('');
	let password = $state('');
	let error = $state('');
	let loading = $state(false);

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		error = '';
		loading = true;
		try {
			if (mode === 'register') {
				await api('/api/auth/register', {
					method: 'POST',
					body: JSON.stringify({ username, email, password })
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
</script>

<main style="font-family: sans-serif; max-width: 420px; margin: 4rem auto; padding: 2rem;">
	<h1>2MOONS: Second Genesis</h1>

	<div style="display: flex; gap: 0.5rem; margin-bottom: 1rem;">
		<button onclick={() => (mode = 'login')} disabled={mode === 'login'}>Entrar</button>
		<button onclick={() => (mode = 'register')} disabled={mode === 'register'}>Registrarse</button>
	</div>

	<form onsubmit={submit} style="display: flex; flex-direction: column; gap: 0.75rem;">
		<input bind:value={username} placeholder="Usuario" required autocomplete="username" />
		{#if mode === 'register'}
			<input bind:value={email} type="email" placeholder="Email" required autocomplete="email" />
		{/if}
		<input
			bind:value={password}
			type="password"
			placeholder="Contraseña"
			required
			minlength={mode === 'register' ? 8 : undefined}
			autocomplete={mode === 'register' ? 'new-password' : 'current-password'}
		/>
		<button type="submit" disabled={loading}>
			{loading ? 'Enviando…' : mode === 'login' ? 'Entrar' : 'Crear cuenta'}
		</button>
	</form>

	{#if error}
		<p style="color: #b00020;">{error}</p>
	{/if}
</main>
