# The web app: the Vite bundle served by caddy, which also proxies /api/* to the core API.
# Build context: the repo root (pnpm workspace).
FROM node:24.17.0-alpine@sha256:156b55f92e98ccd5ef49578a8cea0df4679826564bad1c9d4ef04462b9f0ded6 AS build
WORKDIR /src
RUN npm install -g pnpm@12.14.0
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
COPY apps/web/package.json apps/web/
RUN pnpm install --frozen-lockfile
COPY apps/web apps/web
# Public by design: the bundle shows this address to an applicant.
ARG VITE_OPERATOR_CONTACT_EMAIL
RUN VITE_OPERATOR_CONTACT_EMAIL="$VITE_OPERATOR_CONTACT_EMAIL" pnpm --filter @spilno/web build

FROM caddy:2.11.4-alpine@sha256:6aeddd44c3078b0f9a35206472a11420648a79c184603ef95957d0a20044cb2b
COPY infra/vps/Caddyfile /etc/caddy/Caddyfile
COPY --from=build /src/apps/web/dist /srv
# caddy keeps certificates in /data; the named volume inherits this ownership.
RUN chown -R 10001:10001 /data /config
USER 10001:10001
EXPOSE 80 443
