# IG Automation

Automates replying to Instagram comments on specific posts: a rotating public
reply plus a templated DM, using Meta's Instagram API (Instagram Login,
Standard Access). Built as a foundation for growing into more (multi-account,
keyword automations, analytics) without a rewrite — see [Out of scope](#out-of-scope-phase-1).

## Architecture

```
cmd/server/main.go     env, migrations, DB pool, wires everything, serves HTTP
internal/
  config/              env var loading + validation
  logging/              slog setup
  db/                   migrations (embedded), sqlc queries + generated code (gen/)
  repo/                 thin wrapper over db/gen (tx helper)
  igclient/             Instagram Graph API client (media, comment reply, DM)
  webhook/               GET verify, POST receive, X-Hub-Signature-256 check
  automation/            matcher, rotation, engine (claim → match → reply → log)
  service/               automation CRUD + validation, media proxy, comment log
  api/                   REST API (chi), JSON envelope — depends only on service/
  web/                   responsive HTML UI (html/template + vanilla JS) — depends only on service/
```

Boundary rule: `api/` and `web/` depend only on `service/`; `service/` depends
on `repo/` and `igclient/`; nothing outside `repo/` imports `db/gen` directly.

## Environment variables

| Variable | Required | Description |
|---|---|---|
| `META_APP_ID` | yes | Meta App ID (currently only validated as present, not otherwise used) |
| `META_APP_SECRET` | yes | Meta App secret — used to verify `X-Hub-Signature-256` on incoming webhooks |
| `IG_ACCESS_TOKEN` | yes | Instagram access token (Instagram Login, Standard Access) |
| `IG_ACCOUNT_ID` | yes | The Instagram account's ID as it appears in webhook payloads (`entry[].id`) — **not necessarily the same ID `GET /me` returns for this token; see [Risks](#risks--re-verify-if-something-breaks)** |
| `WEBHOOK_VERIFY_TOKEN` | yes | Any string you choose yourself; entered on both sides (here and in Meta's webhook config) for the GET verification handshake |
| `DATABASE_URL` | yes | Postgres connection string. In docker-compose, host is the `postgres` service name, not `localhost` |
| `POSTGRES_USER` / `POSTGRES_PASSWORD` / `POSTGRES_DB` | yes | Must stay consistent with the credentials embedded in `DATABASE_URL` |
| `PORT` | no (default `8080`) | HTTP port the app listens on |
| `LOG_LEVEL` | no (default `info`) | `debug`, `info`, `warn`, `error` |

Copy `.env.example` to `.env` and fill in real values. `.env` is gitignored —
never commit it.

## Local development

```
docker compose up -d --build   # or: make docker-up
curl http://localhost:8080/healthz
open http://localhost:8080/automations
```

This runs migrations automatically on startup and seeds `ig_accounts` from
`IG_ACCOUNT_ID` / `IG_ACCESS_TOKEN` on every boot (so rotating the token in
`.env` and restarting keeps the DB row current).

Without Docker: `make run` (needs a reachable Postgres — point `DATABASE_URL`
at it) and Go 1.27+.

### sqlc / migrations workflow

- Schema changes go in a new `internal/db/migrations/000X_*.up.sql` /
  `.down.sql` pair (golang-migrate, applied automatically on startup).
- Query changes go in `internal/db/queries/*.sql`, then regenerate:
  `make sqlc-gen` (requires `sqlc` installed — `brew install sqlc-dev/sqlc/sqlc`).
- Generated code in `internal/db/gen` is **committed to git** — `go build`
  works right after clone, no sqlc needed in the Docker build.

## Exposing the webhook locally (dev tunnel)

Meta needs to reach `POST /webhook` over the public internet. For local dev,
run a tunnel pointed at `localhost:8080` (not part of docker-compose —
intentionally a temporary, ad hoc process):

```
brew install cloudflared
cloudflared tunnel --url http://localhost:8080
```

This prints a `https://<random>.trycloudflare.com` URL. It changes every time
you restart the tunnel, so the Meta-side webhook config needs updating each
time.

## Configuring the Meta webhook subscription

This tripped us up during development — the steps below reflect what actually
worked, not just what the dashboard implies.

1. In the Meta App dashboard's **Instagram API setup with Instagram Login**
   page, enter your tunnel's Callback URL (`https://<tunnel>/webhook`) and
   your `WEBHOOK_VERIFY_TOKEN`, then Verify and Save. This confirms Meta can
   reach and verify your callback — it does **not** by itself subscribe you to
   any event fields.
2. **The account must be explicitly subscribed to the `comments` field.** The
   dashboard's "Webhook Subscription: On" toggle was not sufficient in our
   testing — the account ended up subscribed only to `messages`. Subscribe
   explicitly via the Graph API:
   ```
   curl -X POST "https://graph.instagram.com/v21.0/me/subscribed_apps" \
     -d "subscribed_fields=comments,messages" \
     -d "access_token=$IG_ACCESS_TOKEN"
   ```
   Verify with `GET https://graph.instagram.com/v21.0/me/subscribed_apps`.
3. Add every Instagram account that needs to trigger real webhook events
   during development (including the account leaving test comments, not just
   the business account) as an **Instagram Tester** — App Dashboard → Roles →
   Instagram Testers. Each invited account must separately accept the invite
   from Instagram's own app settings (Settings → Apps and Websites → Tester
   Invites).
4. **The app must be in Live mode, not Development mode, for real webhook
   deliveries to arrive at all** — in our testing, Development mode only ever
   delivered one dashboard-triggered test event, never a real comment event,
   even after steps 1–3 were correctly configured. Live mode requires basic
   App Settings (privacy policy URL, data deletion instructions URL, icon,
   category) but not App Review for testers' own interactions.
5. App Review / **Advanced Access** for `instagram_business_manage_comments`
   and `instagram_business_manage_messages` is a separate, later step —
   required before the automation can react to comments from people who
   aren't registered testers (i.e. real followers, in production).

## Deploying (NAS or any Docker host)

Same `docker-compose.yml` locally and in production — only `.env` differs.
The deployment host needs a stable public HTTPS URL for `/webhook` (a
`trycloudflare.com` quick tunnel is not stable enough — it changes on every
restart). A named Cloudflare Tunnel or Tailscale Funnel both give a fixed
HTTPS endpoint without opening router ports.

**Before exposing this publicly:** `/automations`, `/comments`, and `/api/*`
have no authentication (by design, for local-network-only use in Phase 1).
Only `/webhook` (and, once added, `/privacy` / `/data-deletion` for Meta's
Live-mode requirements) should be reachable from the public endpoint — the
management UI should stay on a private network or gain auth before wider
exposure.

## Risks / re-verify if something breaks

These were flagged as unverified-from-memory when this project started;
status reflects what's been confirmed against Meta's live API so far.

1. **Public comment-reply and private-reply (DM) endpoint shapes** —
   confirmed working end-to-end against the real API (`POST
   /{ig-comment-id}/replies`, `POST /{ig-user-id}/messages` with
   `recipient.comment_id`).
2. **7-day DM window / one-private-reply rule enforcement** — not yet
   observed in practice; `skipped_window_expired` exists but its trigger
   conditions are only as good as our own clock check, not confirmed against
   a real Meta-side rejection.
3. **Webhook payload field names for `comments` changes** — not yet
   confirmed against a real captured payload (every real delivery we saw
   during development was empty/test-shaped; see the webhook subscription
   section above). Re-verify `internal/webhook/payload.go`'s `Payload` struct
   against an actual delivery once Live mode is reachable.
4. **ID format inconsistency**: `GET /me` and other Graph API self-reference
   endpoints can return a *different* ID for the same Instagram account than
   the ID shown in the App dashboard's account list, which is what appears in
   webhook payloads (`entry[].id`). `igclient.Client.SelfID` resolves the
   Graph-API-facing ID independently and caches it — `ig_accounts.ig_user_id`
   in the DB is the dashboard/webhook-facing ID and should **not** be reused
   for outbound API calls.
5. **Access token refresh** — not built; `token_expires_at` column exists for
   a later job. Manual rotation via `.env` + restart for now.
6. **Graph API version pinning** — pinned to `v21.0` in `igclient`; note
   Meta's deprecation cadence when bumping.

## Out of scope (Phase 1)

Content publishing, multi-step DM flows/quick replies, "any post"/keyword UI
beyond the current media-bound automations, multi-account UI, analytics
beyond the comment log, auth on the management UI, automated token refresh —
package boundaries above are deliberately left open to all of these.
