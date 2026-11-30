# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

3RDHub Vietnam website (3rdhubvietnam.tech) and its CMS (cms.3rdhubvietnam.tech). Text and comments in the repo are Vietnamese.

## Layout and the one rule that bites
- `web/` Vue 3 + Vite + TS source: `web/src` = public site, `web/admin` = CMS UI. `server/` Go + PostgreSQL (only extra dep `pgx`, vendored).
- **Built output is committed**: `site/` and `admin/`. The VPS has no Node; a cron auto-deploys `main` via `deploy.sh`. After any UI change run `make web` (or `cd web && npm run build`) and commit `site/` + `admin/` too.

## Commands
```bash
make web                                   # npm ci, vue-tsc typecheck, build site/ + admin/ (includes prerender)
cd web && npm run dev                      # site :5173;  npm run dev:admin -> CMS :5174 (both proxy /api to :8787)
cd web && npm run check:strings            # every UI string has an EN translation and is editable in the CMS
make dev-server DATABASE_URL='postgres://postgres@127.0.0.1:5432/dev?sslmode=disable'   # CMS login host: cms.localhost:8787
cd server && TEST_DATABASE_URL='postgres://postgres@127.0.0.1:5432/cmstest?sslmode=disable' go test -mod=vendor -count=1 ./...
cd server && ... go test -mod=vendor -run TestSEOEnglish ./...     # single test
bash tools/test-deploy.sh                  # dry-runs deploy.sh nginx/systemd generation (needs PGHOST/PGPORT)
NODE_PATH=$(npm root -g) node tools/e2e/<seo|lang|admin|i18n|guard|dash|look|register|policies>.js   # Playwright against :8787
```
`e2e/register.js` needs `HUB_MOCK=1 HUB_SITE_KEY=khoa-thu`. Playwright APIRequest cannot resolve `cms.localhost`; use `page.evaluate(fetch)`.

## Architecture (needs several files to see)
- **i18n is compile-time**: write Vietnamese in Vue templates; `web/build/i18nTransform.ts` turns static text into `$t()`. English lives one-entry-per-line in `web/src/lib/en.json`; CMS-editable catalog in `web/admin/src/strings.json`. CMS saves auto-translate VI→EN (`server/translate.go`: `autoTranslate`, SEO fields via `translateSEO`); a hand-edited EN is kept, but an EN that still equals the seed default while its VI differs is re-translated (`seedEN`), and `repairTranslations` does that once at startup. `POST /api/admin/translate` backs the CMS "Dịch từ tiếng Việt" buttons. Static English-only text in templates needs `data-nl` or it is treated as untranslated by `check:strings`.
- **URLs are `/vi/...` and `/en/...`** (router prefix `/:lang(vi|en)?`, guard in `web/src/router.ts`). nginx serves both from the same prerendered `<slug>.html`; the Go dev server strips the prefix (`langPrefixRe`).
- **SEO**: `web/scripts/prerender.mjs` writes per-route HTML with nginx SSI blocks (`/api/seo/<t|d|c|v|l>?p=<page>&l=$rh_lg`); `server/seo.go` returns CMS overrides (`seot_/seod_` VI, `seot_en_/seod_en_` EN) or EN defaults. `$rh_lg` comes from an nginx `map` in `deploy.sh`; `applySSI` imitates SSI when Go serves the site. **`web/scripts/seo.json` must equal `server/seed/seo.json`** (a test enforces it; `cp` after editing). Client side counterpart: `web/src/composables/useSeo.ts`.
- **Content model**: one JSON `Content` document (`server/content.go`; settings keys whitelisted in `settingKeys`/`settingMax`) saved with history; CMS tabs in `web/admin/src/views`. The saved document overrides `server/seed/defaults.json`, so adding a default (e.g. a new product project) does not reach production by itself: `content_migrate.go` `ensureNewProjects` appends it once at startup (marker in `kv`). Product `Project` can carry `Logo` (path under `/img|/uploads|/hub`) and `Link` (https), validated by `cleanAssetPath`/`cleanHTTPS`.
- **3D**: `web/src/three/styles/{kit,skin,host}.ts`; night-native skins get a daytime variant in light mode (`dayVariant`); scene rebuilt on theme change.
- **Guard (anti-DDoS)** `server/guard.go`: layers Cloudflare → nginx rate limits → backend bans. Backend writes `*.conf` into `GUARD_DIR` (`/etc/nginx/3rdhub-guard`) and touches `reload`; systemd path unit runs `nginx -t && reload`. nginx 429s are proxied to `/api/guard/strike` (127.0.0.1 only). Real IP is trusted only from Cloudflare ranges. Never banned: private/loopback, Cloudflare, allowlist, admin's own IP.
- **Analytics** `server/stats.go`: cookieless, IP-less beacon `/api/hit` into `stats_hits` (the dashboard numbers stay anonymous). The same beacon also calls `guardVisit` (`guard.go`): live visitors (IP, country, browser, Android model, `rh_dv` device hash) in memory for 2 h, plus per-(day, IP, device) history in `guard_visits` (migration 007, flushed every ~30 s, pruned by `visit_days`, default 30). It feeds the "Khách truy cập" panel of the Guard tab and the visitor table on the dashboard; the privacy policy text mentions this retention, keep them in sync. Only real browsers appear there; bots show up in the 429 "recent" list.
- **Zalo OA** `server/zalo_own.go` (own OAuth v4, secrets sealed with AES-GCM) + `zalooa.go` (customer code `3R-xxxxx`, webhook, outbox). OA can only message users who messaged it; the public forms no longer show the `3R-xxxxx` code card (customers get thanks + email/phone follow-up), the webhook/code machinery remains. Webhook returns 200 even on bad signature (Zalo's test button) but ignores the event. ZNS (paid) was removed on purpose; don't add without asking.
- **Email**: `mailTpl` in `server/notify.go`; preview via `mailpreview_test.go` with `MAIL_PREVIEW_DIR`. The staff email-signature helper is the static page `web/public/email/chu-ky.html` (banner image of the real footer).
- **First-visit intro**: inline script in `web/index.html` (particles → logo → greeting in the visitor's language, then circular reveal). Skipped for bots, iframes (CMS live edit), `?intro=0|edit`, reduced motion and when `sessionStorage.rh_intro` is set; `?intro=1&hi=xx` forces it. Country comes from `<meta name="rh-cc">` filled by nginx SSI (`$http_cf_ipcountry`); `applySSI` blanks it in the Go dev server. It exposes `window.__rhIntro` (promise) and `Page3D.vue`/`HeroStory.vue` wait for it before building 3D scenes. The logo SVG (`BrandIcon.vue`, `viewBox="0 1 64 34"`) is duplicated there and in the intro canvas sampler, change all together.
- Tuyển dụng: each job has its own page `/tuyen-dung/<slug>` (+ `/ung-tuyen` form page). nginx serves the prerendered template `tuyen-dung-ct.html`; its SSI includes pass `$rh_job` (map in `deploy.sh`) so `jobSeoFragment` (`server/seo.go`) emits per-job title/description/canonical/og:image (kind `m`)/JobPosting. Social crawlers don't run JS, so SEO must be server-side. nginx regexes in `deploy.sh` must avoid `{n,m}` unquoted (nginx -t fails and the whole vhost update is rejected).
- `deploy.sh` generates the whole nginx vhost (heredoc, so `\$` escapes) and systemd units; `tools/test-deploy.sh` asserts its output, so update it when changing nginx blocks.

## Gotchas
- Anything sensitive (SMTP password, VPS credentials, UAT login) is entered in the CMS or passed via env, never committed.
- Auto-deploy means a push to `main` is production; keep nginx changes validated by `tools/test-deploy.sh`.
- The e2e scripts share the dev DB: manual browsing against `:8787` adds `stats_hits`/`guard_visits` rows and breaks `dash.js` counts; clear them (`DELETE FROM stats_hits; DELETE FROM guard_visits`) before running it. A silently stalled `go test` usually means the local Postgres died (restart it, then rerun).
- Footer brand lockup: logo (`ftlock` in `SiteFooter.vue`) with a right-aligned "Powered by" + 3RDVN logo (`web/public/img/3rdvn-logo.png`, white on the dark footer). Brand logos must come from the owners' sites (3rdvn.io.vn, 3credit.asia), not be redrawn.
