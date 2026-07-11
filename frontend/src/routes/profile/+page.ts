import { redirect } from '@sveltejs/kit';
import { browser } from '$app/environment';
import { meApi } from '$lib/api/client';

export const load = async () => {
	if (!browser) return { sub: '' };

	// Gate on the session like every protected page: meApi.get() rides the refresh
	// interceptor (an expired access token with a live refresh cookie renews
	// silently), and only a truly gone session → bounce to /login. The cards' data
	// (Aware Profile, app-owned member_since, sessions) all load client-side in the
	// page so an Aware outage degrades gracefully per-card instead of failing the
	// whole load. We only need `sub` here for the read-only identity display.
	const me = await meApi.get();
	if (!me) {
		throw redirect(302, '/login');
	}

	return { sub: me.sub };
};
