# Static site for urludum.com, served by Caddy on :8080 as a non-root user with
# a read-only root filesystem (ypm-platform: apps/urludum-website).

# Build: content-hash the asset names (so they can be cached for a year) and
# pre-compress the text files (Caddy serves the .br / .gz siblings).
FROM public.ecr.aws/docker/library/alpine:3.23 AS build
RUN apk add --no-cache brotli
COPY site/ /srv/
WORKDIR /srv
RUN set -eu; \
    for f in assets/*; do \
      hash=$(sha256sum "$f" | cut -c1-10); \
      name=${f%.*}; ext=${f##*.}; \
      hashed="$name.$hash.$ext"; \
      mv "$f" "$hashed"; \
      find . -type f \( -name '*.html' -o -name '*.xml' \) -exec sed -i "s#/$f\"#/$hashed\"#g; s#/$f #/$hashed #g" {} +; \
    done; \
    if grep -rhoE '/assets/[a-z0-9-]+\.(webp|jpg|svg)[" ]' --include='*.html' .; then \
      echo "unhashed asset reference left" >&2; exit 1; \
    fi; \
    find . -type f \( -name '*.html' -o -name '*.svg' -o -name '*.xml' -o -name '*.txt' \) \
      -exec gzip -9 -k -n {} \; -exec brotli -q 11 -k {} \;; \
    chmod -R a+rX /srv

FROM public.ecr.aws/docker/library/caddy:2.11.7-alpine@sha256:e70b164da81ef698b3ad19af799ea6086ce6d9e48ed4079eb9fe26f6fbf14ee5
COPY Caddyfile /etc/caddy/Caddyfile
COPY --from=build /srv /srv
# Caddy's own state goes to /tmp, the only writable path in the cluster.
ENV XDG_DATA_HOME=/tmp/caddy/data XDG_CONFIG_HOME=/tmp/caddy/config
USER 65534:65534
EXPOSE 8080
CMD ["caddy", "run", "--config", "/etc/caddy/Caddyfile", "--adapter", "caddyfile"]
