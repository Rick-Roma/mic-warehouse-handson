# Warehouse BC service — multi-stage Go build.
# (Replaces the PHP monolith image; the php-app/ copy is kept only as the
#  extraction reference and is excluded from this build via .dockerignore.)

FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
# Copy only the Go module sources (not the legacy php-app/ or database/), so
# this build is independent of Dockerfile.php's context.
COPY main.go ./
COPY entities/ ./entities/
COPY events/ ./events/
COPY interfaces/ ./interfaces/
RUN CGO_ENABLED=0 go build -o /out/warehouse .

FROM alpine:3.20
RUN apk add --no-cache curl
COPY --from=build /out/warehouse /usr/local/bin/warehouse
EXPOSE 8081
HEALTHCHECK --interval=10s --timeout=3s --retries=10 \
  CMD curl -fsS http://127.0.0.1:8081/health >/dev/null || exit 1
CMD ["warehouse"]
