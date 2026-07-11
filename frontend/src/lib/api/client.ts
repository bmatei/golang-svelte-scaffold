// The session lives in two HttpOnly cookies the browser sends automatically (the
// short-lived access JWT and, scoped to /refresh, the refresh token), so requests
// carry no Authorization header and no token ever touches JS (refresh-session
// model). When the access JWT lapses a protected route returns 401; the
// interceptor below transparently exchanges the refresh cookie at POST /refresh
// and retries once. Only if the refresh itself fails is the session truly gone.

// A single in-flight refresh shared across all callers: N concurrent 401s trigger
// exactly one POST /refresh (avoiding a rotation race where parallel refreshes
// invalidate each other). Resolves true if the session was renewed.
let inflightRefresh: Promise<boolean> | null = null;

function refreshSession(): Promise<boolean> {
	if (!inflightRefresh) {
		inflightRefresh = fetch('/refresh', { method: 'POST', credentials: 'same-origin' })
			.then((r) => r.ok)
			.catch(() => false)
			.finally(() => {
				inflightRefresh = null;
			});
	}
	return inflightRefresh;
}

// fetchWithRefresh performs a request and, on a 401, drives a single shared
// refresh and retries the request once. It returns the final Response (still a 401
// if the refresh failed) so each caller decides what a hard failure means —
// request() redirects to login, meApi.get() returns null. POST /refresh itself is
// never routed through here (it is the recovery path, so it must not recurse).
async function fetchWithRefresh(path: string, options: RequestInit): Promise<Response> {
	const init: RequestInit = { ...options, credentials: 'same-origin' };
	let res = await fetch(path, init);
	if (res.status === 401 && (await refreshSession())) {
		res = await fetch(path, init);
	}
	return res;
}

// On a 401 that survives a refresh attempt the session is gone — bounce to /login,
// which re-hops through Aware's Hosted Login. Full-page navigation (not goto) so
// the browser actually hits the backend redirect, not a client-side route.
function unauthorized(message: string): never {
	window.location.href = '/login';
	throw new Error(message);
}

export async function request<T>(path: string, options: RequestInit = {}): Promise<T> {
	const res = await fetchWithRefresh(path, {
		...options,
		headers: {
			'Content-Type': 'application/json',
			...(options.headers ?? {})
		}
	});

	if (res.status === 401) unauthorized('Unauthorized');

	if (!res.ok) {
		let message = `HTTP ${res.status}`;
		try {
			const body = await res.json();
			if (body.error) message = body.error;
		} catch {
			/* ignore */
		}
		throw new Error(message);
	}

	if (res.status === 204) {
		return undefined as T;
	}

	return res.json() as Promise<T>;
}

export const helloApi = {
	get(): Promise<{ message: string }> {
		return request<{ message: string }>('/api/v1/hello');
	}
};

// The app-owned Profile, read-only: `sub` and `member_since` — the first-login
// timestamp this app stamps (issue 029). Aware's Profile carries no account-creation
// date, so `member_since` is genuinely app-owned data with no Aware equivalent.
export interface AppProfile {
	sub: string;
	member_since: string;
}

export const profileApi = {
	get(): Promise<AppProfile> {
		return request<AppProfile>('/api/v1/profile');
	}
};

// The End User's Aware Profile: editable `full_name`, read-only `email` /
// `email_verified` (ADR 008). Our backend live-proxies Aware's app-backend Profile
// API with the App's API Key — we store no copy, so a failed load means Aware is
// unreachable (the page renders a graceful error state, like the sessions card).
export interface AwareAccount {
	full_name: string;
	email: string;
	email_verified: boolean;
}

// accountApi drives the Aware-owned half of /profile: read/edit the full name and
// change the password. changePassword resolves on 204 — the backend has already
// cleared the First-Party Session (Aware revoked every family), so the caller
// full-page-navigates away afterwards. Errors carry the backend's friendly message.
export const accountApi = {
	get(): Promise<AwareAccount> {
		return request<AwareAccount>('/api/account');
	},
	setName(fullName: string): Promise<AwareAccount> {
		return request<AwareAccount>('/api/account', {
			method: 'PUT',
			body: JSON.stringify({ full_name: fullName })
		});
	},
	changePassword(currentPassword: string, newPassword: string): Promise<void> {
		return request<void>('/api/account/password', {
			method: 'PUT',
			body: JSON.stringify({ current_password: currentPassword, new_password: newPassword })
		});
	},
	// Irreversibly erases the Aware Identity (re-authed by the current password) and
	// purges this app's state for it. Resolves on 204 — the backend has already
	// cleared the First-Party Session (Aware cascaded every family), so the caller
	// full-page-navigates away afterwards.
	deleteAccount(currentPassword: string): Promise<void> {
		return request<void>('/api/account', {
			method: 'DELETE',
			body: JSON.stringify({ current_password: currentPassword })
		});
	}
};

// One Aware Token Family as our backend returns it from the identity-scoped
// sessions endpoint (issue 024). `current` is set by Aware against the family
// backing this browser's Access Token, so it flags the session on this device.
export interface SessionView {
	family_id: string;
	user_agent: string | null;
	ip: string | null;
	created_at: string;
	current: boolean;
}

// sessionsApi drives the in-app security page: list the End User's Aware sessions
// and revoke them. Revoking the current session clears this browser's session
// server-side (so the caller full-page-navigates away); revokeOthers keeps the
// current session, so the caller stays signed in and just reloads the list.
export const sessionsApi = {
	list(): Promise<{ sessions: SessionView[] }> {
		return request<{ sessions: SessionView[] }>('/api/sessions');
	},
	revoke(familyId: string): Promise<void> {
		return request<void>(`/api/sessions/${encodeURIComponent(familyId)}`, { method: 'DELETE' });
	},
	revokeOthers(): Promise<void> {
		return request<void>('/api/sessions', { method: 'DELETE' });
	}
};

// meApi gates protected pages: load functions call get() to learn whether the
// caller is signed in. It rides the same refresh interceptor as request() (so an
// expired access JWT with a live refresh token silently renews instead of bouncing
// the user), but unlike request() it returns null on a surviving 401 rather than
// redirecting, leaving the load function to decide where to send the visitor.
export const meApi = {
	async get(): Promise<{ sub: string } | null> {
		const res = await fetchWithRefresh('/api/me', {});
		if (!res.ok) return null;
		return res.json() as Promise<{ sub: string }>;
	}
};
