# urludum.com

The corporate website of Urludum Corp: four static pages (home, About, Contact,
Terms & Conditions), served by Caddy from a small container in the YPM k3s cluster.

```
site/                      web root
  index.html               the homepage (brands, approach, about, contact)
  about/, contact/         About Us, Contact Us
  terms-and-conditions/    Terms & Conditions
  404.html, robots.txt, sitemap.xml
  assets/                  images and favicon
Caddyfile                  static server: headers, caching, redirects, 404
Dockerfile                 hashes asset names, pre-compresses, serves on :8080
.github/workflows/deploy.yml
```

Each page carries its own inline CSS, so a page needs one request plus its images.
Contact links lead to the Contact page, which links support@arcane-fortress.com.

## Preview

```sh
python3 -m http.server 8000 -d site        # http://localhost:8000/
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
