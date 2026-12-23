<script lang="ts">
	import { onMount } from 'svelte';
	import '../app.css';
	import favicon from '$lib/assets/favicon.svg';

	let { children } = $props();

	onMount(() => {
		if ('serviceWorker' in navigator) {
			navigator.serviceWorker.register('/service-worker.js').catch(() => {});
		}
	});
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
	<title>2MOONS · Second Genesis</title>
	<meta name="description" content="Consola orbital de 2MOONS: Second Genesis" />
</svelte:head>

<div class="cosmos-bg" aria-hidden="true"></div>
{@render children()}
