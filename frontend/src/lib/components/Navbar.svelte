<script lang="ts">
	// The single navbar for the app. Authentication is outsourced to Aware
	// (ADR 005): both controls are one-hop links to backend routes, so
	// data-sveltekit-reload forces a full-page navigation that actually hits the
	// backend (not a client-side route). "Login" (/login) mints state and
	// redirects to Aware's Hosted Login; "Logout" (/logout) clears the First-Party
	// Session and returns to the signed-out landing. The caller passes
	// `authenticated` (pages are gated on GET /api/me) to pick which one shows.
	let { authenticated = false }: { authenticated?: boolean } = $props();
</script>

<nav>
	<a class="logo" href="/dashboard">My App</a>
	<div class="nav-actions">
		{#if authenticated}
			<a class="nav-link" href="/profile">Profile</a>
			<a class="auth-btn" href="/logout" data-sveltekit-reload>Logout</a>
		{:else}
			<a class="auth-btn" href="/login" data-sveltekit-reload>Login</a>
		{/if}
	</div>
</nav>

<style>
	nav {
		display: flex;
		align-items: center;
		justify-content: space-between;
		padding: 16px 48px;
		background: var(--color-surface);
		border-bottom: 1px solid var(--color-border);
	}

	.logo {
		font-weight: 700;
		font-size: 16px;
		color: var(--color-text);
		text-decoration: none;
	}

	.nav-actions {
		display: flex;
		align-items: center;
		gap: 16px;
	}

	.nav-link {
		font-size: 13px;
		font-weight: 600;
		color: var(--color-text);
		text-decoration: none;
	}

	.nav-link:hover {
		text-decoration: underline;
	}

	.auth-btn {
		padding: 8px 18px;
		background: var(--color-primary);
		color: white;
		border-radius: var(--radius);
		font-size: 13px;
		font-weight: 600;
		text-decoration: none;
		transition: background 0.15s;
	}

	.auth-btn:hover {
		background: var(--color-primary-hover);
		text-decoration: none;
	}
</style>
