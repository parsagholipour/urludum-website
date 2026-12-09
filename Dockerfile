# urludum.com: the static site, served by Caddy on :8080, plus the contact form
# service (Go, also :8080), as two components of one release image
# (ypm-platform: apps/urludum-website). Both run as non-root users with a
# read-only root filesystem.

# The contact form service: vetted, tested, then built as a static binary.
FROM public.ecr.aws/docker/library/golang:1.26.9-alpine AS contact
ENV CGO_ENABLED=0
WORKDIR /src
COPY contact/ ./
RUN go vet ./... && go test ./... && go build -trimpath -ldflags='-s -w' -o /out/urludum-contact .

# Content-hash the asset names (so they can be cached for a year), rewrite the
# references in the pages and the contact template, and pre-compress the text
# files (Caddy serves the .br / .gz siblings).
FROM public.ecr.aws/docker/library/alpine:3.23 AS build
RUN apk add --no-cache brotli
COPY site/ /srv/
COPY contact/templates/ /templates/
WORKDIR /srv
RUN set -eu; \
    for f in assets/*; do \
      hash=$(sha256sum "$f" | cut -c1-10); \
      name=${f%.*}; ext=${f##*.}; \
      hashed="$name.$hash.$ext"; \
      mv "$f" "$hashed"; \
      find /srv /templates -type f \( -name '*.html' -o -name '*.xml' \) -exec sed -i "s#/$f\"#/$hashed\"#g; s#/$f #/$hashed #g" {} +; \
    done; \
    if grep -rhoE '/assets/[a-z0-9-]+\.(webp|jpg|svg)[" ]' --include='*.html' /srv /templates; then \
      echo "unhashed asset reference left" >&2; exit 1; \
    fi; \
    find . -type f \( -name '*.html' -o -name '*.svg' -o -name '*.xml' -o -name '*.txt' \) \
      -exec gzip -9 -k -n {} \; -exec brotli -q 11 -k {} \;; \
    chmod -R a+rX /srv /templates

FROM public.ecr.aws/docker/library/caddy:2.11.7-alpine@sha256:e70b164da81ef698b3ad19af799ea6086ce6d9e48ed4079eb9fe26f6fbf14ee5
COPY Caddyfile /etc/caddy/Caddyfile
COPY --from=build /srv /srv
COPY --from=build /templates /templates
COPY --from=contact /out/urludum-contact /usr/local/bin/urludum-contact
# Caddy's own state goes to /tmp, the only writable path in the cluster.
ENV XDG_DATA_HOME=/tmp/caddy/data XDG_CONFIG_HOME=/tmp/caddy/config
USER 65534:65534
EXPOSE 8080
# The static site; the contact component runs /usr/local/bin/urludum-contact.
CMD ["caddy", "run", "--config", "/etc/caddy/Caddyfile", "--adapter", "caddyfile"]
