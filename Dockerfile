# urludum.com: the React app (web/, prerendered to static HTML) served by Caddy
# on :8080, plus the contact form API (contact/, Go, also :8080), as two
# components of one release image (ypm-platform: apps/urludum-website). Both
# run as non-root users with a read-only root filesystem.

# The site: type-checked, tested, built and pre-compressed (Caddy serves the
# .br / .gz siblings).
FROM public.ecr.aws/docker/library/node:24-alpine AS web
RUN apk add --no-cache brotli
WORKDIR /web
COPY web/package.json web/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY web/ ./
RUN npm run typecheck && npm test && npm run build \
 && find build/client -type f \( -name '*.html' -o -name '*.js' -o -name '*.css' -o -name '*.svg' -o -name '*.xml' -o -name '*.txt' \) \
      -exec gzip -9 -k -n {} \; -exec brotli -q 11 -k {} \; \
 && chmod -R a+rX build

# The contact form API: vetted, tested, then built as a static binary.
FROM public.ecr.aws/docker/library/golang:1.26.9-alpine AS contact
ENV CGO_ENABLED=0
WORKDIR /src
COPY contact/ ./
RUN go vet ./... && go test ./... && go build -trimpath -ldflags='-s -w' -o /out/urludum-contact .

# The server-rendered contact page the API service still serves at /contact/
# until the edge sends that path to the React app; it gets the hashed favicon.
FROM public.ecr.aws/docker/library/alpine:3.23 AS legacy
COPY contact/templates/ /templates/
COPY --from=web /web/build/client/assets/ /tmp/assets/
RUN f=$(cd /tmp/assets && ls favicon-*.svg) && sed -i "s#/assets/favicon.svg#/assets/$f#" /templates/contact.html \
 && chmod -R a+rX /templates

FROM public.ecr.aws/docker/library/caddy:2.11.7-alpine@sha256:e70b164da81ef698b3ad19af799ea6086ce6d9e48ed4079eb9fe26f6fbf14ee5
COPY Caddyfile /etc/caddy/Caddyfile
COPY --from=web /web/build/csp.caddy /etc/caddy/csp.caddy
COPY --from=web /web/build/client /srv
COPY --from=legacy /templates /templates
COPY --from=contact /out/urludum-contact /usr/local/bin/urludum-contact
# Caddy's own state goes to /tmp, the only writable path in the cluster.
ENV XDG_DATA_HOME=/tmp/caddy/data XDG_CONFIG_HOME=/tmp/caddy/config
USER 65534:65534
EXPOSE 8080
# The site; the contact component runs /usr/local/bin/urludum-contact.
CMD ["caddy", "run", "--config", "/etc/caddy/Caddyfile", "--adapter", "caddyfile"]
