# syntax=docker/dockerfile:1.7
#
# Production image for the Go API.
# Built from the repository root so the shared protobuf module is available.
# The result is a static binary running as a non-root user on distroless.

FROM golang:1.25-alpine AS build
WORKDIR /workspace
ENV CGO_ENABLED=0 GOWORK=off

COPY packages/proto/go.mod packages/proto/go.sum ./packages/proto/
COPY apps/api/go.mod apps/api/go.sum ./apps/api/
RUN --mount=type=cache,target=/go/pkg/mod cd apps/api && go mod download

COPY packages/proto ./packages/proto
COPY apps/api ./apps/api
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    cd apps/api && go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/server

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/api /api
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/api"]
