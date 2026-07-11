<!--
	The signed-out landing. Authentication is outsourced to Aware (ADR 005): there
	is no in-memory token to inspect, so this page holds no auth state. The Login /
	Get started links are one-hop, full-page navigations (data-sveltekit-reload) to
	the backend's /login, which mints state and redirects to Aware's Hosted Login —
	a client-side route would never hit the backend.
-->

<div class="page">
	<nav>
		<span class="logo">My App</span>
		<a href="/login" class="login-btn" data-sveltekit-reload>Login</a>
	</nav>

	<section class="hero">
		<h1>Hello World</h1>
		<p class="tagline">A minimal Go + SvelteKit scaffold, with authentication delegated to Aware.</p>
		<a href="/login" class="cta-btn" data-sveltekit-reload>Get started</a>
	</section>
</div>

<style>
	.page {
		min-height: 100vh;
		display: flex;
		flex-direction: column;
	}

	nav {
		display: flex;
		align-items: center;
		justify-content: space-between;
		padding: 16px 48px;
		background: var(--color-surface);
		border-bottom: 1px solid var(--color-border);
		position: sticky;
		top: 0;
		z-index: 10;
	}

	.logo {
		font-weight: 700;
		font-size: 16px;
		color: var(--color-text);
	}

	.login-btn {
		padding: 8px 18px;
		background: var(--color-primary);
		color: white;
		border-radius: var(--radius);
		font-size: 13px;
		font-weight: 600;
		text-decoration: none;
		transition: background 0.15s;
	}

	.login-btn:hover {
		background: var(--color-primary-hover);
		text-decoration: none;
	}

	.hero {
		flex: 1;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		text-align: center;
		padding: 96px 24px;
		background: var(--color-surface);
	}

	h1 {
		font-size: 48px;
		font-weight: 800;
		letter-spacing: -1px;
		color: var(--color-text);
		margin-bottom: 20px;
	}

	.tagline {
		font-size: 18px;
		color: var(--color-muted);
		line-height: 1.6;
		margin-bottom: 36px;
	}

	.cta-btn {
		padding: 14px 32px;
		background: var(--color-primary);
		color: white;
		border-radius: var(--radius);
		font-size: 15px;
		font-weight: 600;
		text-decoration: none;
		transition: background 0.15s;
	}

	.cta-btn:hover {
		background: var(--color-primary-hover);
		text-decoration: none;
	}

	@media (max-width: 640px) {
		nav {
			padding: 16px 24px;
		}

		h1 {
			font-size: 36px;
		}
	}
</style>
