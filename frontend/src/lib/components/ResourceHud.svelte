<script lang="ts">
	import { compact, num, resourceImage } from '$lib/format';

	let { planet, connected }: { planet: any; connected: boolean } = $props();

	const items = [
		{ key: 'metal', label: 'Metal', icon: 'metal' },
		{ key: 'crystal', label: 'Cristal', icon: 'crystal' },
		{ key: 'deuterium', label: 'Deuterio', icon: 'deuterium' }
	] as const;
</script>

<section class="hud panel" aria-label="Recursos del planeta">
	<div class="hud-main">
		{#each items as item (item.key)}
			<span class="res" title={`${item.label}: ${num(planet[item.key])} / ${compact(planet[`${item.key}_max`])}`}>
				<img src={resourceImage(item.icon)} alt="" />
				<strong class="mono">{compact(planet[item.key])}</strong>
				<small class="mono">+{compact(planet[`${item.key}_perhour`])}/h</small>
			</span>
		{/each}
		<span class="res" title={`Energía: ${num(planet.energy - planet.energy_used)} / ${num(planet.energy)}`}>
			<img src={resourceImage('energy')} alt="" />
			<strong class="mono" class:low={planet.energy_used > planet.energy}>{num(planet.energy - planet.energy_used)}</strong>
		</span>
	</div>
	<span class="badge" class:live={connected}>{connected ? 'EN VIVO' : 'OFFLINE'}</span>
</section>

<style>
	.hud {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--s2);
		padding: 0.25rem var(--s3);
		overflow-x: auto;
		flex-wrap: nowrap;
	}
	.hud-main { display: flex; align-items: center; gap: var(--s3); flex-wrap: nowrap; }
	.res { display: inline-flex; align-items: center; gap: 0.28rem; font-size: 0.8rem; white-space: nowrap; }
	.res img { width: 18px; height: 18px; object-fit: contain; }
	.res strong { font-weight: 600; color: var(--text); }
	.res strong.low { color: var(--danger); }
	.res small { color: var(--ok); font-size: 0.7rem; }
	.badge { font-size: 0.62rem; padding: 0.06rem 0.35rem; white-space: nowrap; }
	@media (max-width: 720px) { .res small { display: none; } .hud-main { gap: var(--s2); } }
</style>
