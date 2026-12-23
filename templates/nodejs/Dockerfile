# syntax=docker/dockerfile:1
# -----------------------------------------------------------------------------
# Golden-path Dockerfile. The policy in
# the platform contracts repository (dockerfile-chainguard.rego) rejects any FROM
# instruction that doesn't use cgr.dev/. Chainguard images are minimal, run as
# non-root by default, and ship signed with an SBOM. In production, pin each
# image by digest; Renovate keeps the digests current.
# -----------------------------------------------------------------------------

# Build stage: includes npm and a shell. Installs production dependencies,
# including the OpenTelemetry SDK.
FROM cgr.dev/chainguard/node:latest-dev AS build
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci --omit=dev --ignore-scripts
COPY src ./src

# Runtime stage: distroless, with no shell or package manager.
FROM cgr.dev/chainguard/node:latest
WORKDIR /app
ENV NODE_ENV=production PORT=8080
COPY --from=build --chown=node:node /app /app
USER node
EXPOSE 8080
# --require loads OpenTelemetry before the app, so auto-instrumentation works.
ENTRYPOINT ["/usr/bin/node", "--require", "./src/telemetry.js", "src/index.js"]
