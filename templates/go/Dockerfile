# syntax=docker/dockerfile:1
# -----------------------------------------------------------------------------
# Golden-path Dockerfile for Go. Chainguard images only, pinned by digest, and a
# non-root runtime. Renovate keeps the digests, go.mod, and go.sum current.
# -----------------------------------------------------------------------------

# Build stage: the exact toolchain that go.mod names, whichever version the
# image ships. If they differ, Go downloads that release and checks it against
# the public checksum database. go.sum pins every module the same way.
FROM cgr.dev/chainguard/go:latest-dev@sha256:2c32cf4edc1a6c4888501693c6e88e5e979c6137715368331d1a59a7b3a15733 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go env -w GOTOOLCHAIN="go$(sed -n 's/^go //p' go.mod)" && go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /service .

# Runtime stage: one static binary, with no shell or package manager.
FROM cgr.dev/chainguard/static:latest@sha256:8658e9eaeb2294fa0e49b0667f7d66b4e21fa7690b8d2a4c30cd1d013ceb9eb7
ENV PORT=8080
COPY --from=build /service /service
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/service"]
