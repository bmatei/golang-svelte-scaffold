<script lang="ts">
	import { onMount } from 'svelte';
	import Navbar from '$lib/components/Navbar.svelte';
	import {
		accountApi,
		profileApi,
		sessionsApi,
		type AwareAccount,
		type SessionView
	} from '$lib/api/client';

	let { data } = $props();

	// --- Your profile card: Aware full_name + read-only email (live from Aware),
	// and the app-owned read-only `member_since`. Loaded client-side so an Aware
	// outage renders a graceful error state for the Aware half while the app-owned
	// data still loads from us.
	let account = $state<AwareAccount | null>(null);
	let accountError = $state<string | null>(null);
	let fullName = $state('');
	let origFullName = $state('');
	let memberSince = $state<string | null>(null);
	let profileLoaded = $state(false);
	let savingProfile = $state(false);
	let saveMsg = $state<string | null>(null);
	let saveError = $state(false);

	const profileDirty = $derived(account !== null && fullName !== origFullName);

	// --- Password card ---
	let currentPw = $state('');
	let newPw = $state('');
	let confirmPw = $state('');
	let pwError = $state<string | null>(null);
	let pwBusy = $state(false);

	// --- Delete account card ---
	let deleteArmed = $state(false);
	let deletePw = $state('');
	let deleteError = $state<string | null>(null);
	let deleteBusy = $state(false);

	// --- Active sessions card (unchanged from issue 021) ---
	let sessions = $state<SessionView[] | null>(null);
	let sessionsError = $state<string | null>(null);
	let sessionsBusy = $state(false);

	onMount(() => {
		loadProfile();
		loadSessions();
	});

	async function loadProfile() {
		// The app-owned member_since always loads (our DB). The Aware Profile is a live
		// proxy, so its failure is isolated to accountError without blanking our data.
		try {
			const p = await profileApi.get();
			memberSince = p.member_since;
		} catch (e) {
			saveError = true;
			saveMsg = e instanceof Error ? e.message : 'Failed to load your profile';
		}
		try {
			const a = await accountApi.get();
			account = a;
			fullName = a.full_name;
			origFullName = a.full_name;
		} catch (e) {
			accountError = e instanceof Error ? e.message : 'Couldn’t reach Aware, try again';
		}
		profileLoaded = true;
	}

	// Save persists only the Aware full_name — it is the sole editable field now that
	// the app-owned data (member_since) is read-only (issue 029).
	async function saveProfile() {
		if (savingProfile || !profileDirty) return;
		savingProfile = true;
		saveMsg = null;
		saveError = false;
		try {
			const a = await accountApi.setName(fullName);
			account = a;
			fullName = a.full_name;
			origFullName = a.full_name;
			saveMsg = 'Name saved';
		} catch {
			saveError = true;
			saveMsg = 'Couldn’t save name — try again';
		}
		savingProfile = false;
	}

	// Changing the password signs the user out everywhere (Aware revokes every
	// family, and the backend clears our session on 204), so on success we
	// full-page-navigate to the signed-out landing.
	async function changePassword() {
		if (pwBusy) return;
		pwError = null;
		if (!currentPw || !newPw || !confirmPw) {
			pwError = 'Fill in all three fields';
			return;
		}
		if (newPw !== confirmPw) {
			pwError = 'New password and confirmation don’t match';
			return;
		}
		pwBusy = true;
		try {
			await accountApi.changePassword(currentPw, newPw);
			window.location.href = '/';
		} catch (e) {
			pwError = e instanceof Error ? e.message : 'Password change failed';
			pwBusy = false;
		}
	}

	// Deleting the account is irreversible: Aware erases the Identity and cascades
	// every session, and the backend purges our Profile and clears the session on
	// 204. On success we full-page-navigate to the signed-out landing. Two-step
	// (arm, then confirm with the password) so it can't fire on a single stray click.
	async function deleteAccount() {
		if (deleteBusy) return;
		deleteError = null;
		if (!deletePw) {
			deleteError = 'Enter your current password to confirm';
			return;
		}
		deleteBusy = true;
		try {
			await accountApi.deleteAccount(deletePw);
			window.location.href = '/';
		} catch (e) {
			deleteError = e instanceof Error ? e.message : 'Failed to delete your account';
			deleteBusy = false;
		}
	}

	async function loadSessions() {
		sessionsError = null;
		try {
			const res = await sessionsApi.list();
			sessions = res.sessions;
		} catch (e) {
			sessionsError = e instanceof Error ? e.message : 'Failed to load your sessions';
		}
	}

	async function revoke(s: SessionView) {
		if (sessionsBusy) return;
		sessionsBusy = true;
		sessionsError = null;
		try {
			await sessionsApi.revoke(s.family_id);
			if (s.current) {
				window.location.href = '/';
				return;
			}
			sessions = (sessions ?? []).filter((x) => x.family_id !== s.family_id);
		} catch (e) {
			sessionsError = e instanceof Error ? e.message : 'Failed to revoke that session';
		} finally {
			sessionsBusy = false;
		}
	}

	async function revokeOthers() {
		if (sessionsBusy) return;
		sessionsBusy = true;
		sessionsError = null;
		try {
			await sessionsApi.revokeOthers();
			// The current session is preserved, so we stay signed in here and just
			// reload the list — it should collapse to this device alone.
			await loadSessions();
		} catch (e) {
			sessionsError = e instanceof Error ? e.message : 'Failed to log out other devices';
		} finally {
			sessionsBusy = false;
		}
	}

	function deviceLabel(s: SessionView): string {
		return s.user_agent?.trim() || 'Unknown device';
	}

	function formatDate(iso: string): string {
		const d = new Date(iso);
		return isNaN(d.getTime()) ? iso : d.toLocaleString();
	}
</script>

<div class="page">
	<Navbar authenticated />

	<main>
		<!-- Your profile: Aware full_name (editable) + email (read-only), the
		     app-owned read-only member_since, plus the read-only sub. -->
		<div class="card">
			<h1>Your profile</h1>

			{#if !profileLoaded}
				<p class="muted">Loading your profile…</p>
			{:else}
				<label class="field">
					<span class="field-label">Full name</span>
					{#if account}
						<input type="text" bind:value={fullName} placeholder="Your name" />
					{:else}
						<p class="error">
							{accountError}
							<button class="link" onclick={loadProfile}>Try again</button>
						</p>
					{/if}
				</label>

				{#if account}
					<div class="field">
						<span class="field-label">Email</span>
						<p class="readonly">
							{account.email}
							{#if account.email_verified}<span class="badge">verified</span>{/if}
						</p>
					</div>
				{/if}

				<div class="field">
					<span class="field-label">Member since</span>
					<p class="readonly">{memberSince ? formatDate(memberSince) : '—'}</p>
				</div>

				<div class="field">
					<span class="field-label">Identity (sub)</span>
					<p class="sub">{data.sub}</p>
				</div>

				<div class="row">
					<button class="primary" onclick={saveProfile} disabled={!profileDirty || savingProfile}>
						{savingProfile ? 'Saving…' : 'Save'}
					</button>
					{#if saveMsg}
						<span class={saveError ? 'error inline' : 'ok inline'}>{saveMsg}</span>
					{/if}
				</div>
			{/if}
		</div>

		<!-- Password: a pure proxy to Aware's Password Change that ends in a full
		     logout everywhere. Confirm is frontend-only and never sent. -->
		<div class="card">
			<h2>Password</h2>
			<p class="warn">
				Changing your password signs you out of all devices, including this one.
				You’ll need to sign in again.
			</p>

			<label class="field">
				<span class="field-label">Current password</span>
				<input type="password" bind:value={currentPw} autocomplete="current-password" />
			</label>
			<label class="field">
				<span class="field-label">New password</span>
				<input type="password" bind:value={newPw} autocomplete="new-password" />
			</label>
			<label class="field">
				<span class="field-label">Confirm new password</span>
				<input type="password" bind:value={confirmPw} autocomplete="new-password" />
			</label>

			<div class="row">
				<button class="primary" onclick={changePassword} disabled={pwBusy}>
					{pwBusy ? 'Changing…' : 'Change password'}
				</button>
				{#if pwError}<span class="error inline">{pwError}</span>{/if}
			</div>
		</div>

		<!-- Active sessions (issue 021), with the Aware out-link narrowed to email. -->
		<div class="card">
			<div class="sessions-head">
				<h2>Active sessions</h2>
				{#if sessions && sessions.length > 1}
					<button class="danger" onclick={revokeOthers} disabled={sessionsBusy}>
						Log out other devices
					</button>
				{/if}
			</div>

			{#if sessionsError}
				<p class="error">
					{sessionsError}
					<button class="link" onclick={loadSessions} disabled={sessionsBusy}>Try again</button>
				</p>
			{:else if sessions === null}
				<p class="muted">Loading your sessions…</p>
			{:else if sessions.length === 0}
				<p class="muted">No active sessions.</p>
			{:else}
				<ul class="session-list">
					{#each sessions as s (s.family_id)}
						<li>
							<div class="session-info">
								<span class="device">
									{deviceLabel(s)}
									{#if s.current}<span class="badge">this device</span>{/if}
								</span>
								<span class="meta">
									{#if s.ip}{s.ip} · {/if}since {formatDate(s.created_at)}
								</span>
							</div>
							<button class="danger ghost" onclick={() => revoke(s)} disabled={sessionsBusy}>
								{s.current ? 'Revoke (log out)' : 'Revoke'}
							</button>
						</li>
					{/each}
				</ul>
			{/if}
		</div>

		<!-- Danger zone: irreversibly erase the account. Two-step (arm, then confirm
		     with the current password) so it never fires on a single stray click. -->
		<div class="card danger-zone">
			<h2>Delete account</h2>
			<p class="warn danger-warn">
				This permanently deletes your account and signs you out everywhere. It
				can’t be undone.
			</p>

			{#if !deleteArmed}
				<button class="danger" onclick={() => (deleteArmed = true)}>Delete account…</button>
			{:else}
				<label class="field">
					<span class="field-label">Current password</span>
					<input type="password" bind:value={deletePw} autocomplete="current-password" />
				</label>
				<div class="row">
					<button class="danger" onclick={deleteAccount} disabled={deleteBusy}>
						{deleteBusy ? 'Deleting…' : 'Permanently delete my account'}
					</button>
					<button
						class="link"
						onclick={() => {
							deleteArmed = false;
							deletePw = '';
							deleteError = null;
						}}
						disabled={deleteBusy}
					>
						Cancel
					</button>
					{#if deleteError}<span class="error inline">{deleteError}</span>{/if}
				</div>
			{/if}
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
		flex-direction: column;
		align-items: center;
		gap: 24px;
		padding: 48px 24px;
	}

	.card {
		width: 100%;
		max-width: 520px;
		background: var(--color-surface);
		border: 1px solid var(--color-border);
		border-radius: var(--radius);
		padding: 32px 40px;
		box-shadow: 0 1px 4px rgba(0, 0, 0, 0.06);
	}

	h1 {
		font-size: 22px;
		font-weight: 700;
		color: var(--color-text);
		margin: 0 0 20px;
	}

	h2 {
		font-size: 16px;
		font-weight: 700;
		color: var(--color-text);
		margin: 0;
	}

	.field {
		display: block;
		margin-bottom: 16px;
	}

	.field-label {
		display: block;
		font-size: 13px;
		font-weight: 600;
		color: var(--color-text-muted, #666);
		margin-bottom: 6px;
	}

	input {
		width: 100%;
		box-sizing: border-box;
		padding: 9px 12px;
		border: 1px solid var(--color-border);
		border-radius: var(--radius);
		font-size: 14px;
		font-family: inherit;
		color: var(--color-text);
		background: var(--color-bg);
	}

	.readonly {
		font-size: 14px;
		color: var(--color-text);
		margin: 0;
		display: flex;
		align-items: center;
		gap: 8px;
	}

	.sub {
		font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
		font-size: 13px;
		font-weight: 600;
		color: var(--color-text);
		margin: 0;
		word-break: break-all;
	}

	.row {
		display: flex;
		align-items: center;
		gap: 12px;
		flex-wrap: wrap;
		margin-top: 4px;
	}

	.warn {
		font-size: 13px;
		color: #b45309;
		background: color-mix(in srgb, #f59e0b 12%, transparent);
		border-radius: var(--radius);
		padding: 10px 12px;
		margin: 0 0 16px;
	}

	button.primary {
		padding: 9px 18px;
		background: var(--color-primary);
		color: white;
		border: none;
		border-radius: var(--radius);
		font-size: 13px;
		font-weight: 600;
		cursor: pointer;
	}

	.sessions-head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 12px;
		margin-bottom: 16px;
	}

	.session-list {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 10px;
	}

	.session-list li {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 12px;
		padding: 12px 14px;
		border: 1px solid var(--color-border);
		border-radius: var(--radius);
	}

	.session-info {
		display: flex;
		flex-direction: column;
		gap: 3px;
		min-width: 0;
	}

	.device {
		font-size: 13px;
		font-weight: 600;
		color: var(--color-text);
		display: flex;
		align-items: center;
		gap: 8px;
	}

	.badge {
		font-size: 11px;
		font-weight: 600;
		color: var(--color-primary);
		background: color-mix(in srgb, var(--color-primary) 12%, transparent);
		padding: 2px 8px;
		border-radius: 999px;
	}

	.meta {
		font-size: 12px;
		color: var(--color-text-muted, #666);
	}

	.danger-zone {
		border-color: color-mix(in srgb, #d64545 40%, var(--color-border));
	}

	.danger-zone h2 {
		color: #d64545;
		margin-bottom: 16px;
	}

	.danger-warn {
		color: #b91c1c;
		background: color-mix(in srgb, #d64545 12%, transparent);
	}

	button.danger {
		padding: 7px 14px;
		background: #d64545;
		color: white;
		border: none;
		border-radius: var(--radius);
		font-size: 12px;
		font-weight: 600;
		cursor: pointer;
	}

	button.danger.ghost {
		background: transparent;
		color: #d64545;
		border: 1px solid currentColor;
	}

	button:disabled {
		opacity: 0.5;
		cursor: not-allowed;
	}

	.muted {
		font-size: 13px;
		color: var(--color-text-muted, #666);
		margin: 0;
	}

	.error {
		font-size: 13px;
		color: #d64545;
		margin: 0;
	}

	.ok {
		font-size: 13px;
		color: #15803d;
		margin: 0;
	}

	.inline {
		margin: 0;
	}

	button.link {
		background: none;
		border: none;
		color: var(--color-primary);
		font-size: 13px;
		font-weight: 600;
		cursor: pointer;
		padding: 0 0 0 6px;
	}
</style>
