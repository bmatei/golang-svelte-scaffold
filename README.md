# golang-svelte-scaffold

A Go + SvelteKit starting point. Authentication is **outsourced to Aware** — this
app owns no passwords, credentials, or auth tokens; it is a confidential-client
BFF that delegates login to a running, bootstrapped [Aware](https://auth.aware.ro)
and holds only its own thin session cookie. See
[`docs/adr/005-outsourced-auth-aware-oauth.md`](docs/adr/005-outsourced-auth-aware-oauth.md)
for the decision and [`CONTEXT.md`](CONTEXT.md) for the domain language.

## Prerequisites

- Go (see `go.mod`)
- PostgreSQL
- Node (for the SvelteKit frontend)
- [`tern`](https://github.com/jackc/tern) for migrations
- A running, bootstrapped **Aware** you can provision an App against (below)

## Run

```bash
cp sample.env .env          # then fill APP_ID / API_KEY (see provisioning below)
export DATABASE_URL=postgresql://postgres:postgres@localhost:5432/myapp
make migrate-up             # apply db/migrations
make frontend-build         # build the SPA → frontend/build (served by the backend)
make serve                  # go run ./cmd/server — listens on :8080
```

Open **http://localhost:8080**, click **Login**, sign in on Aware's hosted page,
and you land back signed in on the dashboard.

## Provision this project as an App in Aware

This app **hard-depends on a running, bootstrapped Aware** — the Console Realm and
an admin Account must already be seeded (see Aware's own README,
"Bootstrap the Console Realm + admin Account"). There is no public
realm-creation endpoint; you log in as a Console Account and create the App, whose
private Realm is created for you.

A local Aware defaults to **`:8082`** here so it doesn't collide with the scaffold
on `:8080`. Log in, create the App, note its ids, and allow-list the callback:

```bash
BASE=http://localhost:8082/api/v1

# 1. Log in as the bootstrapped admin Account (values from Aware's bootstrap).
CONSOLE_REALM_ID=11111111-1111-1111-1111-111111111111
TOKEN=$(curl -s $BASE/login \
  -d "{\"realm_id\":\"$CONSOLE_REALM_ID\",\"email\":\"admin@aware.local\",\"password\":\"change-me-please\"}" \
  | jq -r .token)
AUTH="Authorization: Bearer $TOKEN"

# 2. Create the App. api_key is shown once — capture it now.
APP=$(curl -s $BASE/apps -H "$AUTH" -d '{"name":"My Scaffold App"}')
APP_ID=$(echo "$APP"    | jq -r .id)
API_KEY=$(echo "$APP"   | jq -r .api_key)
APP_REALM=$(echo "$APP" | jq -r .realm_id)

# 3. Allow-list this app's callback as a redirect_uri.
curl -s -X PATCH $BASE/apps/$APP_ID -H "$AUTH" \
  -d '{"redirect_uris":["http://localhost:8080/callback"]}'

echo "APP_ID=$APP_ID  API_KEY=$API_KEY  APP_REALM=$APP_REALM"
```

Put `APP_ID` and `API_KEY` in `.env`. `APP_REALM` is **not** a scaffold `.env`
value — keep it only if you want to create a test Identity directly:

```bash
curl -s http://localhost:8082/api/v1/register \
  -d "{\"realm_id\":\"$APP_REALM\",\"email\":\"user@example.com\",\"password\":\"hunter2 hunter2\"}"
```

### `.env` values

| Var | Default | Meaning |
| --- | --- | --- |
| `DATABASE_URL` | `postgresql://…/myapp` | Postgres connection string. |
| `AWARE_ORIGIN` | `http://localhost:8082` | Aware's public origin (local Aware → `:8082`). |
| `AWARE_ISSUER` | `auth.aware.ro` | Expected `iss` on Access Tokens (JWKS trust root). |
| `APP_ID` | _(required)_ | This App's id — also the Access Token `aud`. |
| `API_KEY` | _(required)_ | This App's API Key (the OAuth2 `client_secret`); never in the frontend. |
| `CALLBACK_URL` | `http://localhost:8080/callback` | Must be on the App's `redirect_uri` allow-list. |
| `LOG_LEVEL` | `trace` | Log verbosity. |
| `SERVICE_PORT` | `8080` | Backend listen port. |
| `SERVICE_LISTEN_ADDRESS` | `localhost` | Listen interface (empty = all). |
| `SERVICE_HOSTNAME` | `localhost` | Advertised hostname. |

## Managing your login

Credentials themselves live **on Aware**: you sign in on Aware's hosted login page,
and this app never sees a password. But account management is **app-owned** and lives
on the in-app `/profile` page — change your password, edit your profile, review and
revoke active sessions/devices, and delete your account, all without leaving the app.
Under the hood these are identity-scoped calls to Aware carrying your own Access Token
(the API Key is only a sender-constraint), so the app holds no long-lived credential —
see the refresh-token session model (ADR 005 as amended by the refresh-session PRD).
