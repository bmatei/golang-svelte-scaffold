import { redirect } from '@sveltejs/kit';
import { browser } from '$app/environment';
import { meApi, helloApi } from '$lib/api/client';

export const load = async () => {
	if (!browser) return {};

	// Gate on the session: meApi.get() rides the refresh interceptor, so an expired
	// access token with a live refresh cookie renews silently; only a truly gone
	// session returns null → bounce to /login (which re-hops through Aware).
	const me = await meApi.get();
	if (!me) {
		throw redirect(302, '/login');
	}

	const data = await helloApi.get();
	return { message: data.message };
};
