<script lang="ts">
	import { compact, num, elementImage } from '$lib/format';
	import { costFor, secondsFor, type ElementSpec } from '$lib/gamedata';
	import type { Availability } from '$lib/availability';

	let {
		title,
		elements,
		levelOf,
		planet,
		actionLabel,
		busy,
		onAction,
		availability
	}: {
		title: string;
		elements: ElementSpec[];
		levelOf: (id: number) => number;
		planet: any;
		actionLabel: string;
		busy: boolean;
		onAction: (elem: ElementSpec) => void;
		availability?: (elem: ElementSpec) => Availability;
	} = $props();

	function levelOfElement(elem: ElementSpec): number {
		return levelOf(elem.id);
	}

	function estimate(elem: ElementSpec) {
		const level = levelOfElement(elem);
		const cost = costFor(elem, elem.kind === 'ship' || elem.kind === 'defense' ? 0 : level);
		return { cost, secs: secondsFor(elem, cost, planet) };
	}
</script>

<section class="panel list-panel">
	<div class="panel-head"><h2>{title}</h2><span class="badge">{elements.length} elementos</span></div>
	<ul>
		{#each elements as elem (elem.id)}
			{@const level = levelOfElement(elem)}
			{@const { cost, secs } = estimate(elem)}
			{@const check = availability ? availability(elem) : { allowed: true, reason: '' }}
			<li class:locked={!check.allowed}>
				<div class="info">
					<div class="name-row">
						<img class="element-icon" src={elementImage(elem.id)} alt="" loading="lazy" />
						<span class="name">{elem.name}</span>
						<span class="badge mono">{elem.kind === 'ship' || elem.kind === 'defense' ? `x${level}` : `Nv. ${level}`}</span>
					</div>
					<div class="cost mono">
						<span>M: {compact(cost.metal)}</span>
						<span>C: {compact(cost.crystal)}</span>
						<span>D: {compact(cost.deuterium)}</span>
						<span class="muted">~{secs}s</span>
					</div>
					{#if !check.allowed}<p class="reason">{check.reason}</p>{/if}
				</div>
				<button
					class="secondary"
					disabled={busy || !check.allowed}
					title={check.allowed ? actionLabel : check.reason}
					aria-label={`${actionLabel} ${elem.name}`}
					onclick={() => onAction(elem)}
				>{actionLabel}</button>
			</li>
		{/each}
	</ul>
</section>

<style>
	.list-panel { padding: 0; overflow: hidden; }
	.panel-head { padding: var(--s4) var(--s4) var(--s3); margin: 0; }
	ul { list-style: none; padding: 0; margin: 0; }
	li {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--s3);
		padding: var(--s3) var(--s4);
		border-top: 1px solid var(--border);
		transition: background 0.15s;
	}
	li:hover { background: rgba(56, 189, 248, 0.05); }
	li.locked .name, li.locked .element-icon { opacity: 0.55; }
	.reason { margin: 0.25rem 0 0; font-size: 0.72rem; color: var(--amber); }
	.info { min-width: 0; }
	.name-row { display: flex; align-items: center; gap: var(--s2); flex-wrap: wrap; }
	.element-icon { width: 42px; height: 42px; object-fit: contain; flex: 0 0 auto; border-radius: 6px; filter: drop-shadow(0 3px 8px rgba(0,0,0,.5)); transition: transform 0.25s ease, filter 0.25s ease; }
	li:not(.locked):hover .element-icon { transform: scale(1.07); filter: drop-shadow(0 0 10px rgba(56, 189, 248, 0.55)); }
	.name { font-weight: 500; }
	.cost { display: flex; gap: var(--s3); flex-wrap: wrap; font-size: 0.75rem; color: var(--muted); margin-top: 0.25rem; }
	.cost span:first-child { color: var(--amber); }
	.cost span:nth-child(2) { color: var(--accent); }
	.cost span:nth-child(3) { color: var(--violet); }
	@media (max-width: 560px) {
		li { flex-direction: column; align-items: stretch; }
		li button { width: 100%; }
	}
</style>
