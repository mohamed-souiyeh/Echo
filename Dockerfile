# Stage 1: Build stage
FROM docker.io/library/golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum* ./
RUN go mod download

COPY . .

# Build static binary for distroless
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s" \
    -a \
    -installsuffix cgo \
    -o main .

# Stage 2: Distroless runtime
FROM gcr.io/distroless/static:nonroot

WORKDIR /

# Copy the binary
COPY --from=builder /app/main /main

# Copy the migration files
COPY --from=builder /app/db/migrations /db/migrations

# Use the nonroot user (UID 65532)
USER nonroot:nonroot

VOLUME /.ssh

EXPOSE 4242
ENTRYPOINT ["/main"]