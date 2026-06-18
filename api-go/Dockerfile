# ---- Build stage ----
FROM golang:1.22-alpine AS build
WORKDIR /app

# Permite a `go build` actualizar go.mod/go.sum durante la build (no se versiona go.sum).
ENV GOFLAGS=-mod=mod

COPY go.mod ./
RUN go mod download || true

COPY . .
RUN go mod tidy
RUN CGO_ENABLED=0 GOOS=linux go build -o /matrix-api .

# ---- Runtime stage ----
FROM alpine:3.20
RUN apk add --no-cache wget ca-certificates
WORKDIR /app
COPY --from=build /matrix-api .

EXPOSE 3000
HEALTHCHECK --interval=10s --timeout=3s --retries=5 \
  CMD wget -qO- http://localhost:3000/health || exit 1

ENTRYPOINT ["/app/matrix-api"]
