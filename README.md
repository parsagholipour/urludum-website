# urludum.com

The corporate website of Urludum Corp: a React single-page app, prerendered to
static HTML, plus a small Go API for the contact form. Both ship in one container
image that runs in the YPM k3s cluster.

```
web/                          the site: React 19 + React Router 8 (framework mode), Vite, TypeScript
  app/root.tsx                document, header and footer, error page
  app/routes.ts               the routes: /, /about/, /contact/, /terms-and-conditions/, 404
  app/routes/*.tsx            one module per page (content and <meta>)
  app/components/             header, footer, the contact form
  app/lib/                    site constants and page metadata, the contact API client
  app/assets/                 images and favicon (Vite hashes their names)
  app/app.css                 all styles
  public/                     robots.txt, sitemap.xml (served as they are)
  scripts/postbuild.mjs       404 page and the Content-Security-Policy
contact/                      the contact form API (Go, standard library only)
Caddyfile                     serves the build: headers, caching, 404
Dockerfile                    tests and builds both; Caddy on :8080 by default
```

## How it works

Every page is **prerendered** at build time (`react-router.config.ts`), so search
engines, link previews and first loads get complete HTML. React then takes over and
navigates between pages without reloading. There is no server-side rendering at
runtime: Caddy serves `web/build/client` as static files.

- **Caching:** Vite names every file in `/assets/` by its content hash, so those are
  cached for a year (and at CloudFront); pages are revalidated on each visit.
- **Content-Security-Policy:** React Router writes a few inline scripts into each
  page. `scripts/postbuild.mjs` hashes them and writes the policy (`build/csp.caddy`),
  so the site runs without `'unsafe-inline'`.
- **404:** unknown paths get the prerendered not-found page with status 404.

## Develop

```sh
cd web
npm install
npm run dev          # http://localhost:5173; /api goes to the contact API on :8081
npm run typecheck
npm test             # component tests (Vitest)
npm run build        # build/client, as deployed
```

To run the contact API next to `npm run dev` without sending email, point it at a
stub: `LISTEN_ADDR=127.0.0.1:8081 SENDGRID_URL=http://127.0.0.1:9999 SENDGRID_API_KEY=x
MAIL_FROM=a@example.com MAIL_TO=a@example.com go run ./contact`.

Add a page: a module in `app/routes/`, an entry in `app/routes.ts`, its path in
`prerender` (`react-router.config.ts`) and in `public/sitemap.xml`.

## Contact form

The form (`app/components/ContactForm.tsx`) talks to the Go service in `contact/`,
which the cluster's edge serves at `/api/*`:

- `GET /api/contact/question` gives a captcha question ("What is seven plus 4?") and
  a signed token;
- `POST /api/contact` (JSON) checks the submission and emails it to
  support@arcane-fortress.com through SendGrid, with Reply-To set to the sender.

Against spam: the answer is HMAC-signed into the token and each question works once;
answers within 3 seconds of loading the question are refused; a hidden honeypot
field; at most 5 submissions per IP address in 15 minutes. Requests must be JSON, so
other sites can't post to the API.

Settings (environment): `SENDGRID_API_KEY`, `MAIL_FROM` (a verified SendGrid sender),
`MAIL_TO`, optional `MAIL_FROM_NAME`, `CONTACT_EMAIL`, `LISTEN_ADDR` (`:8080`),
`SENDGRID_URL`. In the cluster the key comes from SSM
`/ypm/prod/env/arcane_api/SENDGRID_API_KEY` (the storefront's account).

```sh
cd contact && go test ./...
```

## Deploy

A push to `master` runs **Deploy**: it builds the image (running both test suites) on
the CodeBuild runner `ypm-prod-urludum_website`, pushes `ypm/urludum-website:<sha>` to
ECR, writes the tag and digest to `image.yaml` on the `release` branch, and waits for
Argo CD to report the rollout healthy. If the rollout fails it reverts the release
commit, so the previous version comes back.

- Roll back: revert the latest commit on `release`, or run *Deploy* on an older commit.
- Cluster settings: `apps/urludum-website/values.yaml` in `ypm-platform` (two
  components: `urludum-website`, the site, and `urludum-contact`, the API), and the
  edge route `urludum_website` in `platform/edge/values.yaml`.
- CloudFront, certificate, ECR and the runner: `ypm-export-backend/infra`
  (reserved domain `urludum_website`). DNS for urludum.com is in Route 53.
