# syntax=docker/dockerfile:1

# --- build stage ---
FROM golang:1.25 AS build
WORKDIR /src

# Cache deps first.
COPY go.mod go.sum ./
RUN go mod download

# Build a static binary (pgx + go-redis are pure Go, so CGO is off).
COPY . .
ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath \
    -ldflags "-s -w -X main.version=${VERSION}" \
    -o /out/server ./cmd/server

# --- runtime stage ---
# distroless static ships CA certs (needed for future GitHub HTTPS calls) and
# runs as a non-root user with no shell/package manager.
FROM gcr.io/distroless/static:nonroot
WORKDIR /
COPY --from=build /out/server /server
EXPOSE 8080
USER nonroot:nonroot
# Requires DATABASE_URL and REDIS_URL at runtime (see backend/.env.example).
ENTRYPOINT ["/server"]
