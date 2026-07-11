<script lang="ts">
	import Navbar from '$lib/components/Navbar.svelte';

	let { data } = $props();
</script>

<div class="page">
	<Navbar authenticated />

	<main>
		<div class="card">
			<p class="message">{data.message}</p>
		</div>
	</main>
</div>

<style>
	.page {
		min-height: 100vh;
		display: flex;
		flex-direction: column;
		background: var(--color-bg);
	}

	main {
		flex: 1;
		display: flex;
		align-items: center;
		justify-content: center;
		padding: 48px 24px;
	}

	.card {
		background: var(--color-surface);
		border: 1px solid var(--color-border);
		border-radius: var(--radius);
		padding: 48px 64px;
		box-shadow: 0 1px 4px rgba(0, 0, 0, 0.06);
		text-align: center;
	}

	.message {
		font-size: 20px;
		font-weight: 600;
		color: var(--color-text);
	}
</style>
