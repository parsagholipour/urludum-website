# urludum.com

The corporate website of Urludum Corp: static pages (home, About, Terms &
Conditions) served by Caddy, and a contact form served by a small Go service, both
from one container image in the YPM k3s cluster.

```
site/                      web root
  index.html               the homepage (brands, approach, about, contact)
  about/                   About Us
  terms-and-conditions/    Terms & Conditions
  404.html, robots.txt, sitemap.xml
  assets/                  images and favicon
contact/                   the contact form service (Go, standard library only)
  templates/contact.html   the Contact Us page, rendered with the form
Caddyfile                  static server: headers, caching, redirects, 404
Dockerfile                 tests and builds the service, hashes asset names,
                           pre-compresses; Caddy on :8080 by default
.github/workflows/deploy.yml
```

Each page carries its own inline CSS, so a page needs one request plus its images.

## Contact form

`/contact/` is the Go service (`/usr/local/bin/urludum-contact` in the image; the
cluster's edge sends `/contact/*` to it). It renders the form with a captcha
question ("What is seven plus 4?") and emails valid submissions to
support@arcane-fortress.com through SendGrid, with Reply-To set to the sender. No
JavaScript, no database. Against spam:

- the question's answer is signed into the form (HMAC), each question works once,
  and an answer sent within 3 seconds of loading the page is refused;
- a hidden honeypot field: submissions that fill it look successful but go nowhere;
- at most 5 submissions per IP address in 15 minutes.

Settings (environment): `SENDGRID_API_KEY`, `MAIL_FROM` (a verified SendGrid
sender), `MAIL_TO`, optional `MAIL_FROM_NAME`, `CONTACT_EMAIL`, `LISTEN_ADDR`
(`:8080`), `TEMPLATE`, `SENDGRID_URL`. In the cluster the key comes from SSM
`/ypm/prod/env/arcane_api/SENDGRID_API_KEY` (the storefront's account).

```sh
cd contact && go test ./...
```

## Preview

```sh
python3 -m http.server 8000 -d site        # static pages: http://localhost:8000/
# or the real server, as it runs in the cluster:
docker build -t urludum-website . && docker run --rm -p 8080:8080 urludum-website
```

## Images

Reference assets as `/assets/<name>.<ext>`. The image build renames every asset to
`<name>.<hash>.<ext>` and rewrites the references, so assets are cached for a year
and a changed file always gets a new URL. Large images come in two widths for
`srcset` (for example `hero-tabletop-800.webp` and `hero-tabletop-1400.webp`).

## Deploy

A push to `master` runs **Deploy**: it builds the image on the CodeBuild runner
`ypm-prod-urludum_website`, pushes `ypm/urludum-website:<sha>` to ECR, writes the tag
and digest to `image.yaml` on the `release` branch, and waits for Argo CD to report
the rollout healthy. If the rollout fails it reverts the release commit, so the
previous version comes back.

- Roll back: revert the latest commit on `release`, or run *Deploy* on an older commit.
- Cluster settings: `apps/urludum-website/values.yaml` in `ypm-platform`.
- CloudFront, certificate, ECR and the runner: `ypm-export-backend/infra`
  (reserved domain `urludum_website`). DNS for urludum.com is in Route 53.
