# --- build stage -----------------------------------------------------------
# Matches the Go version this module was built with (see go.mod).
FROM golang:1.25-alpine AS build

WORKDIR /src

# Cache dependency downloads separately from source changes.
COPY go.mod go.sum* ./
RUN go mod download

COPY . .

# CGO_ENABLED=0: pgx is pure Go, so a static binary is possible — no libc
# dependency to drag into the final image.
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/terrarobot ./cmd/server

# --- final stage -------------------------------------------------------------
# Alpine (not distroless/scratch) so there's still a shell for `docker exec`
# while learning/debugging. ca-certificates is needed for TLS to Azure
# Database for PostgreSQL later (local Postgres uses sslmode=disable, so it
# isn't exercised yet, but it will be).
FROM alpine:3.20

RUN apk add --no-cache ca-certificates \
    && addgroup -S terrarobot && adduser -S terrarobot -G terrarobot

COPY --from=build /out/terrarobot /usr/local/bin/terrarobot

USER terrarobot
EXPOSE 8080

ENTRYPOINT ["/usr/local/bin/terrarobot"]
